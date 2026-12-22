package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "strings"

 "cosmossdk.io/collections"
 sdkmath "cosmossdk.io/math"
 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/cometbft/cometbft/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 txtypes "github.com/cosmos/cosmos-sdk/types/tx"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rangestore"
)

type governanceBurnEvidence struct {
 Headers evidence
 Tx []byte
 LedgerBefore,LedgerAfter,SupplyBefore,SupplyAfter,Passport,Sequence json.RawMessage
}

// Narrow existing V1 native fixture: first external burn, one successful
// cancellation in the block, exactly 1 INPI burned. Success under the
// signed result commitment supplies execution admission. This is not a
// general cancellation policy or an independently trusted chain root.
func runGovernanceBurn(in io.Reader,out io.Writer,expected string)error{
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("governance burn evidence size")}
 var e governanceBurnEvidence
 if err=json.Unmarshal(raw,&e);err!=nil{return err}
 v,err:=verify(e.Headers);if err!=nil{return err}
 if !strings.HasPrefix(v.Network,"inpinity-native-")||v.Height<=109||v.FollowingBlock!=expected||
  len(v.Rows)!=1||len(v.Rows[0].Codes)!=1||v.Rows[0].Codes[0]!=0||
  len(e.Tx)==0||len(e.Tx)>1024*1024||hx(types.Txs{types.Tx(e.Tx)}.Hash())!=v.Rows[0].DataHash{
  return fmt.Errorf("fixture successful cancellation anchor")
 }
 var tx txtypes.TxRaw
 if err=tx.Unmarshal(e.Tx);err!=nil{return err}
 var body txtypes.TxBody
 if err=body.Unmarshal(tx.BodyBytes);err!=nil{return err}
 if len(body.Messages)!=1||body.Messages[0]==nil||body.Messages[0].TypeUrl!="/cosmos.gov.v1.MsgCancelProposal"||
  body.Unordered||len(body.ExtensionOptions)!=0||len(body.NonCriticalExtensionOptions)!=0{
  return fmt.Errorf("unsupported cancellation message")
 }
 var msg govv1.MsgCancelProposal
 if err=msg.Unmarshal(body.Messages[0].Value);err!=nil{return err}
 if _,err=bankAddress(msg.Proposer);err!=nil||msg.ProposalId==0{return fmt.Errorf("invalid cancellation identity")}
 prior,err:=hex.DecodeString(v.Rows[0].PriorApp);if err!=nil{return err}
 after,err:=hex.DecodeString(v.AppHash);if err!=nil{return err}
 read:=func(root []byte,store string,key []byte,proof json.RawMessage,max int)([]byte,error){
  var value rangestore.StateValue
  if err:=cmtjson.Unmarshal(proof,&value);err!=nil{return nil,err}
  if err:=verifyKV(root,store,key,value,max);err!=nil{return nil,err}
  return value.Value,nil
 }
 readLedger:=func(root []byte,proof json.RawMessage)(keeper.State,error){
  var state keeper.State
  raw,err:=read(root,"p0_native_network_fixture",[]byte("state/v1"),proof,4096)
  if err!=nil{return state,err}
  err=json.Unmarshal(raw,&state);return state,err
 }
 before,err:=readLedger(prior,e.LedgerBefore);if err!=nil{return err}
 next,err:=readLedger(after,e.LedgerAfter);if err!=nil{return err}
 key,err:=collections.EncodeKeyWithPrefix(banktypes.SupplyKey.Bytes(),collections.StringKey,nativeDenom)
 if err!=nil{return err}
 readSupply:=func(root []byte,proof json.RawMessage)(sdkmath.Int,error){
  raw,err:=read(root,banktypes.StoreKey,key,proof,1024)
  if err!=nil{return sdkmath.Int{},err}
  return sdk.IntValue.Decode(raw)
 }
 sb,err:=readSupply(prior,e.SupplyBefore);if err!=nil{return err}
 sa,err:=readSupply(after,e.SupplyAfter);if err!=nil{return err}
 sequence,err:=read(after,"p0_native_network_fixture",[]byte("bank-burn-sequence/v1"),e.Sequence,32)
 if err!=nil{return err}
 if !bytes.Equal(sequence,[]byte("1")){return fmt.Errorf("fixture burn sequence")}
 unit:=sdkmath.NewInt(1000000000000000000)
 identity,err:=json.Marshal(struct{
  Domain,Chain,Root,Module,Denom,Amount string
  Height int64
  Ordinal,Sequence uint64
 }{"inpinity.native-bank-burn.v1",v.Network,keeper.GenesisRoot,"gov",nativeDenom,unit.String(),v.Height,uint64(v.Height-1),1})
 if err!=nil{return err}
 hash:=sha256.Sum256(identity);id:=hx(hash[:])
 raw,err=read(after,"p0_native_network_fixture",[]byte("external-burn/v1/"+id),e.Passport,4096)
 if err!=nil{return err}
 var pass keeper.BurnPassport
 if err=json.Unmarshal(raw,&pass);err!=nil{return err}
 if err=checkGovernanceBurn(v.Network,v.Height,id,before,next,sb,sa,pass);err!=nil{return err}
 txHash:=sha256.Sum256(e.Tx)
 return json.NewEncoder(out).Encode(map[string]any{
  "schema":"inpinity.governance-burn-proof.study.v1","network":v.Network,
  "height":v.Height,"following_block":expected,"tx_hash":hx(txHash[:]),
  "proposal_id":msg.ProposalId,"proposer":msg.Proposer,"operation_id":id,
  "burn_units":unit.String(),"supply_before":sb.String(),"supply_after":sa.String(),
  "passport":pass,"sequence":1,"prior_app_hash":v.Rows[0].PriorApp,"after_app_hash":v.AppHash,
  "six_state_memberships_verified":true,"inclusion_and_code_verified_relative_to_anchor":true,
  "independent_chain_trust":false,"general_burn_coverage":false,"production_authorized":false,
 })
}

func checkGovernanceBurn(network string,height int64,id string,before,next keeper.State,sb,sa sdkmath.Int,p keeper.BurnPassport)error{
 fail:=func()error{return fmt.Errorf("governance burn accounting mismatch")}
 if height<=109||before.Config!=(keeper.Config{ChainID:network,Denom:nativeDenom,Root:keeper.GenesisRoot,StartHeight:2})||
  next.Config!=before.Config||before.Ordinal!=uint64(height-2)||next.Ordinal!=uint64(height-1){
  return fail()
 }
 cap,_:=monetary.Parse("100000000000")
 max:=sdkmath.NewIntFromBigInt(cap)
 for _,n:=range []sdkmath.Int{before.Genesis,before.Gross,before.Burned,before.ExternalBurned,
  next.Genesis,next.Gross,next.Burned,next.ExternalBurned,sb,sa,p.Amount,p.SupplyBefore,p.SupplyAfter,
  p.Gross,p.ExternalBefore,p.ExternalAfter}{
  if n.IsNil()||n.IsNegative()||n.GT(max){return fail()}
 }
 unit:=sdkmath.NewInt(1000000000000000000)
 if !before.Genesis.Equal(next.Genesis)||!before.ExternalBurned.IsZero()||!next.ExternalBurned.Equal(unit){return fail()}
 for _,s:=range []keeper.State{before,next}{
  projected:=monetary.Project(s.Ordinal,s.Genesis.BigInt())
  if !s.Gross.Equal(sdkmath.NewIntFromBigInt(projected.Gross))||
   !s.Burned.Equal(sdkmath.NewIntFromBigInt(projected.Burned).Add(s.ExternalBurned)){return fail()}
 }
 if !sb.Equal(before.Gross.Sub(before.Burned))||!sa.Equal(next.Gross.Sub(next.Burned))||
  !next.Gross.Sub(before.Gross).Equal(unit.MulRaw(100))||
  !sa.Sub(sb).Equal(unit.MulRaw(89)){return fail()}
 if p.Schema!=keeper.BurnPassportSchema||p.OperationID!=id||p.Chain!=network||p.Root!=keeper.GenesisRoot||
  p.Denom!=nativeDenom||p.Kind!="gov"||p.Height!=height||p.Ordinal!=next.Ordinal||
  !p.Amount.Equal(unit)||!p.Gross.Equal(next.Gross)||!p.ExternalBefore.IsZero()||
  !p.ExternalAfter.Equal(unit)||!p.SupplyBefore.Equal(sa.Add(unit))||!p.SupplyAfter.Equal(sa){return fail()}
 return nil
}
