package main

import(
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"

 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rangestore"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)
type fundEvidence struct{
 Network string
 StateHeight int64
 Slot uint64
 FollowingCommit json.RawMessage
 FollowingValidators []json.RawMessage
 FundProof json.RawMessage
}
// Verify a historical singleton settlement in the guarded native fixture.
// The proof authenticates the stored record, not general payout policy or
// independently trusted chain identity.
func runRarityFund(in io.Reader,out io.Writer,expected string)error{
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("fund evidence size")}
 var e fundEvidence
 if err=json.Unmarshal(raw,&e);err!=nil{return err}
 h,_,_,err:=verifySigned(e.Network,e.FollowingCommit,e.FollowingValidators)
 if err!=nil{return err}
 if e.StateHeight<110||h.Height-1!=e.StateHeight||hx(h.Hash())!=expected||e.Slot!=108{return fmt.Errorf("fixture fund anchor mismatch")}
 var value rangestore.StateValue
 if err=cmtjson.Unmarshal(e.FundProof,&value);err!=nil{return err}
 if err=verifyKV(h.AppHash,"p0_native_network_fixture",[]byte(fmt.Sprintf("rarity-fund/v1/%020d",e.Slot)),value,200000);err!=nil{return err}
 var f keeper.RarityFund
 if err=json.Unmarshal(value.Value,&f);err!=nil{return err}
 if f.Fund.Chain!=e.Network||f.Fund.Root!=keeper.GenesisRoot||f.Fund.Policy!=rarity.PolicyV1||
 f.Fund.Slot!=108||f.Fund.Ordinal!=108||f.Fund.Height!=109||!f.Closed||f.Remaining.IsNil()||!f.Remaining.IsZero()||
 (len(f.Claims)!=1&&len(f.Claims)!=2){return fmt.Errorf("fixture settlement mismatch")}
 if _,err=keeper.ValidateRarityEntitlements(f,uint64(e.StateHeight-1));err!=nil{return err}
 seen:=map[string]bool{}
 amount:="2000000000000000000";if len(f.Claims)==2{amount="1000000000000000000"}
 for _,c:=range f.Claims{
  owner,err:=hex.DecodeString(c.Owner)
  if err!=nil||len(owner)!=20||hx(owner)!=c.Owner||seen[c.Owner]||!c.Claimed||c.Amount.IsNil()||c.Amount.String()!=amount{return fmt.Errorf("fixture entitlement mismatch")}
  seen[c.Owner]=true
 }
 return json.NewEncoder(out).Encode(map[string]any{"schema":"inpinity.rarity-fund-proof.study.v1",
 "network":e.Network,"state_height":e.StateHeight,"following_block":expected,"app_hash":hx(h.AppHash),
 "fund":f,"settlement_record_verified_relative_to_anchor":true,"independent_chain_trust":false,"production_authorized":false})
}
