package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"

 "cosmossdk.io/collections"
 sdkmath "cosmossdk.io/math"
 cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/cometbft/cometbft/types"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 "github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 txtypes "github.com/cosmos/cosmos-sdk/types/tx"
 signing "github.com/cosmos/cosmos-sdk/types/tx/signing"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rangestore"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)

const nativeDenom="uinpi"

func bankAddress(address string)(sdk.AccAddress,error){
 raw,err:=sdk.GetFromBech32(address,"inpi")
 if err!=nil||len(raw)!=20{return nil,fmt.Errorf("invalid inpi account")}
 return sdk.AccAddress(raw),nil
}
func bankKey(address sdk.AccAddress)([]byte,error){
 if len(address)!=20{return nil,fmt.Errorf("invalid address length")}
 return collections.EncodeKeyWithPrefix(banktypes.BalancesPrefix.Bytes(),
  collections.PairKeyCodec(sdk.AccAddressKey,collections.StringKey),collections.Join(address,nativeDenom))
}
func printBankKey(out io.Writer,address string)error{
 a,err:=bankAddress(address);if err!=nil{return err}
 k,err:=bankKey(a);if err!=nil{return err}
 _,err=fmt.Fprintln(out,hex.EncodeToString(k));return err
}

// Only canonical native bank sends with one direct secp256k1 signer and
// one fee coin are supported. Signed consensus success is the source of
// ante-handler authentication; this does not independently replay signatures.
type bankTransfer struct{
 From,To sdk.AccAddress
 Amount,Fee sdkmath.Int
}
func decodeNativeSend(raw []byte)(bankTransfer,error){
 fail:=func()(bankTransfer,error){return bankTransfer{},fmt.Errorf("unsupported native bank transaction")}
 if len(raw)==0||len(raw)>1024*1024{return fail()}
 var tx txtypes.TxRaw
 if err:=tx.Unmarshal(raw);err!=nil||len(tx.Signatures)!=1||len(tx.Signatures[0])!=64{return fail()}
 var body txtypes.TxBody
 var auth txtypes.AuthInfo
 if err:=body.Unmarshal(tx.BodyBytes);err!=nil{return fail()}
 if err:=auth.Unmarshal(tx.AuthInfoBytes);err!=nil{return fail()}
 if len(body.Messages)!=1||body.Messages[0]==nil||body.Messages[0].TypeUrl!="/cosmos.bank.v1beta1.MsgSend"||
  body.Unordered||len(body.ExtensionOptions)!=0||len(body.NonCriticalExtensionOptions)!=0||
  len(auth.SignerInfos)!=1||auth.SignerInfos[0]==nil||auth.Fee==nil||auth.Tip!=nil{return fail()}
 signer:=auth.SignerInfos[0]
 if signer.ModeInfo==nil||signer.ModeInfo.GetSingle()==nil||signer.ModeInfo.GetSingle().Mode!=signing.SignMode_SIGN_MODE_DIRECT||
  signer.PublicKey==nil||signer.PublicKey.TypeUrl!="/cosmos.crypto.secp256k1.PubKey"{return fail()}
 var pub secp256k1.PubKey
 if err:=pub.Unmarshal(signer.PublicKey.Value);err!=nil||len(pub.Key)!=33||(pub.Key[0]!=2&&pub.Key[0]!=3){return fail()}
 var msg banktypes.MsgSend
 if err:=msg.Unmarshal(body.Messages[0].Value);err!=nil{return fail()}
 from,err:=bankAddress(msg.FromAddress);if err!=nil||!bytes.Equal(from,pub.Address()){return fail()}
 to,err:=bankAddress(msg.ToAddress);if err!=nil||bytes.Equal(from,to){return fail()}
 fee:=auth.Fee
 if fee.Granter!=""||(fee.Payer!=""&&fee.Payer!=msg.FromAddress)||len(fee.Amount)!=1||
  fee.Amount[0].Denom!=nativeDenom||fee.Amount[0].Amount.IsNil()||!fee.Amount[0].Amount.IsPositive()||
  len(msg.Amount)!=1||msg.Amount[0].Denom!=nativeDenom||msg.Amount[0].Amount.IsNil()||!msg.Amount[0].Amount.IsPositive(){return fail()}
 return bankTransfer{from,to,msg.Amount[0].Amount,fee.Amount[0].Amount},nil
}

// A zero balance needs a distinct non-membership proof. This initial
// verifier deliberately supports positive balances only.
func verifyKV(root []byte,store string,key []byte,v rangestore.StateValue,max int)error{
 if len(root)!=32||!bytes.Equal(v.Key,key)||len(v.Value)==0||len(v.Value)>max||v.Proof==nil||len(v.Proof.Ops)!=2{return fmt.Errorf("invalid KV membership")}
 if v.Proof.Ops[0].Type!=storetypes.ProofOpIAVLCommitment||v.Proof.Ops[1].Type!=storetypes.ProofOpSimpleMerkleCommitment{return fmt.Errorf("proof types")}
 for _,op:=range v.Proof.Ops{if len(op.Data)>4*1024*1024{return fmt.Errorf("proof budget")}}
 path:=cmtmerkle.KeyPath{}.AppendKey([]byte(store),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
 return rootmulti.DefaultProofRuntime().VerifyValue(v.Proof,root,path.String(),v.Value)
}
func verifyBankBalance(root []byte,owner sdk.AccAddress,v rangestore.StateValue)(sdkmath.Int,error){
 fail:=func()(sdkmath.Int,error){return sdkmath.ZeroInt(),fmt.Errorf("invalid bank balance proof")}
 key,err:=bankKey(owner)
 if err!=nil||verifyKV(root,banktypes.StoreKey,key,v,1024)!=nil{return fail()}
 amount,err:=banktypes.BalanceValueCodec.Decode(v.Value)
 if err!=nil||amount.IsNil()||!amount.IsPositive(){return fail()}
 return amount,nil
}

type paidBankEvidence struct{
 Headers evidence
 Tx []byte
 SenderBefore,SenderAfter,RecipientBefore,RecipientAfter json.RawMessage
 ExecutionReceipt json.RawMessage
}
func runPaidBank(in io.Reader,out io.Writer,expected string)error{
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("paid bank evidence size")}
 var e paidBankEvidence
 if err=json.Unmarshal(raw,&e);err!=nil{return err}
 transfer,err:=decodeNativeSend(e.Tx);if err!=nil{return err}
 v,err:=verify(e.Headers);if err!=nil{return err}
 if v.FollowingBlock!=expected||len(v.Rows)!=1||len(v.Rows[0].Codes)!=1||v.Rows[0].Codes[0]!=0||
  hx(types.Txs{types.Tx(e.Tx)}.Hash())!=v.Rows[0].DataHash{return fmt.Errorf("successful single transaction inclusion required")}
 prior,err:=hex.DecodeString(v.Rows[0].PriorApp);if err!=nil{return err}
 after,err:=hex.DecodeString(v.AppHash);if err!=nil{return err}
 read:=func(root []byte,owner sdk.AccAddress,raw json.RawMessage)(sdkmath.Int,error){
  var value rangestore.StateValue
  if err:=cmtjson.Unmarshal(raw,&value);err!=nil{return sdkmath.ZeroInt(),err}
  return verifyBankBalance(root,owner,value)
 }
 sb,err:=read(prior,transfer.From,e.SenderBefore);if err!=nil{return err}
 sa,err:=read(after,transfer.From,e.SenderAfter);if err!=nil{return err}
 rb,err:=read(prior,transfer.To,e.RecipientBefore);if err!=nil{return err}
 ra,err:=read(after,transfer.To,e.RecipientAfter);if err!=nil{return err}
 if !sb.Sub(sa).Equal(transfer.Amount.Add(transfer.Fee))||!ra.Sub(rb).Equal(transfer.Amount){return fmt.Errorf("native balance delta mismatch")}
 h:=sha256.Sum256(e.Tx)
 receiptVerified:=false
 if len(e.ExecutionReceipt)>0{
  // This optional receipt uses the exact guarded native fixture store,
  // not a user-selected production store or an asserted event attribute.
  var value rangestore.StateValue
  if err:=cmtjson.Unmarshal(e.ExecutionReceipt,&value);err!=nil{return err}
  if err:=verifyKV(after,"p0_native_network_fixture",eligibility.ObservationKey(uint64(v.Height),0),value,4096);err!=nil{return err}
  var o eligibility.Observed
  if err:=json.Unmarshal(value.Value,&o);err!=nil{return err}
  f:=eligibility.Fund{Chain:v.Network,Root:keeper.GenesisRoot,BlockHash:v.Block,Policy:rarity.PolicyV1,Height:uint64(v.Height),Ordinal:uint64(v.Height)-1,Slot:uint64(v.Height)-1}
  want:=eligibility.Receipt{Fund:f,Owner:hx(transfer.From),TxHash:hx(h[:]),TxIndex:0}
  if o.Receipt!=want||o.Code!=0||!o.SingleAuthenticatedSigner||o.FeeDenom!=nativeDenom||o.PaidFee.IsNil()||!o.PaidFee.Equal(transfer.Fee){return fmt.Errorf("committed execution receipt mismatch")}
  receiptVerified=true
 }
 return json.NewEncoder(out).Encode(map[string]any{"schema":"inpinity.paid-bank-proof.study.v1",
  "network":v.Network,"height":v.Height,"block_hash":v.Block,"following_block":v.FollowingBlock,
  "tx_hash":hx(h[:]),"owner_hex":hx(transfer.From),"recipient_hex":hx(transfer.To),
  "denom":nativeDenom,"amount_units":transfer.Amount.String(),"fee_units":transfer.Fee.String(),
  "prior_app_hash":v.Rows[0].PriorApp,"after_app_hash":v.AppHash,
  "inclusion_and_code_verified_relative_to_anchor":true,"four_bank_memberships_verified":true,
  "paid_fee_verified_relative_to_anchor":true,"execution_receipt_verified":receiptVerified,
  "independent_chain_trust":false,"rarity_admission_authorized":false})
}
