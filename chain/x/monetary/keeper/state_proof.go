package keeper

import (
 "bytes"
 "encoding/json"
 "fmt"
 "cosmossdk.io/collections"
 sdkmath "cosmossdk.io/math"
 cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
 cmtcrypto "github.com/cometbft/cometbft/proto/tendermint/crypto"
 "github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)
type MonetaryStateValue struct{ Key,Value []byte; Proof *cmtcrypto.ProofOps }
type MonetaryStateProof struct{ Ledger,Supply,Rarity MonetaryStateValue }
func NativeMonetaryProofKeys()(ledger,supply,rarity []byte,err error){
 return NativeMonetaryProofKeysVersion(1)
}
// The caller chooses the schema explicitly; a proof cannot select its
// own expected version. Existing V1 interfaces retain their semantics.
func NativeMonetaryProofKeysVersion(version uint64)(ledger,supply,rarity []byte,err error){
 switch version{
 case 1:ledger=[]byte("state/v1")
 case 2:ledger=[]byte("state/v2")
 default:err=fmt.Errorf("unsupported monetary proof version");return
 }
 supply,err=collections.EncodeKeyWithPrefix(banktypes.SupplyKey.Bytes(),collections.StringKey,"uinpi");if err!=nil{return}
 rarity,err=collections.EncodeKeyWithPrefix(banktypes.BalancesPrefix.Bytes(),collections.PairKeyCodec(sdk.AccAddressKey,collections.StringKey),collections.Join(authtypes.NewModuleAddress(ModuleName+"_rarity"),"uinpi"))
 return
}
func monetaryMembership(root []byte,store string,key []byte,v MonetaryStateValue,max int)error{
 if len(root)!=32||!bytes.Equal(key,v.Key)||len(v.Value)==0||len(v.Value)>max||v.Proof==nil||len(v.Proof.Ops)!=2{return fmt.Errorf("invalid monetary membership")}
 if v.Proof.Ops[0].Type!=storetypes.ProofOpIAVLCommitment||v.Proof.Ops[1].Type!=storetypes.ProofOpSimpleMerkleCommitment{return fmt.Errorf("monetary proof type")}
 for _,op:=range v.Proof.Ops{if len(op.Data)>4*1024*1024{return fmt.Errorf("monetary proof budget")}}
 path:=cmtmerkle.KeyPath{}.AppendKey([]byte(store),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
 return rootmulti.DefaultProofRuntime().VerifyValue(v.Proof,root,path.String(),v.Value)
}
// VerifyNativeMonetaryMemberships authenticates three V1 values against
// a separately authenticated AppHash; not V2 absence, held claims,
// zero central balance or universal coverage of bank paths.
func VerifyNativeMonetaryMemberships(root []byte,c Config,height int64,p MonetaryStateProof)(BlockSettlement,error){
 return VerifyNativeMonetaryMembershipsVersion(root,c,height,1,p)
}

func VerifyNativeMonetaryMembershipsVersion(root []byte,c Config,height int64,version uint64,p MonetaryStateProof)(BlockSettlement,error){
 return verifyNativeMonetaryMembershipsAtStore(root,ModuleName,c,height,version,p)
}

// The host selects an exact mounted monetary store. Ordinary native
// verification above remains fixed to ModuleName; isolated SDK fixtures
// may have a different mounted key. No proof chooses its own store.
func verifyNativeMonetaryMembershipsAtStore(root []byte,store string,c Config,height int64,version uint64,p MonetaryStateProof)(BlockSettlement,error){
 if len(store)==0||len(store)>128{return BlockSettlement{},fmt.Errorf("monetary proof store")}
 var out BlockSettlement
 if c.ChainID==""||c.Denom!="uinpi"||c.Root!=GenesisRoot||c.StartHeight!=2||height<2{return out,fmt.Errorf("native proof identity")}
 lk,sk,rk,err:=NativeMonetaryProofKeysVersion(version);if err!=nil{return out,err}
 if err=monetaryMembership(root,store,lk,p.Ledger,4096);err!=nil{return out,err}
 if err=monetaryMembership(root,banktypes.StoreKey,sk,p.Supply,1024);err!=nil{return out,err}
 if err=monetaryMembership(root,banktypes.StoreKey,rk,p.Rarity,1024);err!=nil{return out,err}
 var s State
 if version==1{
  if err=json.Unmarshal(p.Ledger.Value,&s);err!=nil{return out,err}
 }else{
  var env stateEnvelope
  if err=json.Unmarshal(p.Ledger.Value,&env);err!=nil{return out,err}
  if env.Schema!=StateSchemaV2{return out,fmt.Errorf("unexpected monetary envelope")}
  s=env.State
 }
 if s.Config!=c||s.Ordinal!=uint64(height-1){return out,fmt.Errorf("native proof height or chain mismatch")}
 cap:=capAmount()
 for _,v:=range []sdkmath.Int{s.Genesis,s.Gross,s.Burned,s.ExternalBurned}{
  if v.IsNil()||v.IsNegative()||v.GT(cap){return out,fmt.Errorf("native proof amount")}
 }
 if s.Gross.LT(s.Genesis)||s.Burned.GT(s.Gross)||s.ExternalBurned.GT(s.Burned){return out,fmt.Errorf("native proof accounting")}
 supply,err:=sdk.IntValue.Decode(p.Supply.Value);if err!=nil{return out,err}
 reserve,err:=banktypes.BalanceValueCodec.Decode(p.Rarity.Value);if err!=nil{return out,err}
 expected:=monetary.Project(s.Ordinal,s.Genesis.BigInt());regular:=amount(expected.Burned)
 if supply.IsNil()||reserve.IsNil()||supply.IsNegative()||!reserve.IsPositive()||reserve.GT(supply)||
  !s.Gross.Equal(amount(expected.Gross))||!s.Burned.Equal(regular.Add(s.ExternalBurned))||!supply.Equal(s.Gross.Sub(s.Burned)){return out,fmt.Errorf("native proof supply mismatch")}
 return BlockSettlement{Height:height,Ordinal:s.Ordinal,Gross:s.Gross,RegularBurned:regular,ExternalBurned:s.ExternalBurned,Net:supply,ActualSupply:supply,RarityReserve:reserve},nil
}
