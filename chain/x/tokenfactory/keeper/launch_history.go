package keeper

import (
 "encoding/hex"
 "fmt"
 "strings"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

// A successful factory registration consumes a launch opportunity even
// before minting. Drafts and unregistered charters do not. This is a
// bounded diagnostic over existing records and receipts, not another
// state owner, a historical execution proof or a production query.
const LaunchAuditLimit = 65536

type RegisteredLaunch struct {
 State State
 Registration Receipt
}
type LaunchHistory struct {
 ChainID, Owner string
 Registrations []RegisteredLaunch
}

// ReviewLaunchHistory checks the complete local factory namespace before
// filtering by original creator. Missing/duplicate registration receipts,
// orphan receipts and corrupted records fail closed. No mutable controller
// or current project status can erase a successful factory registration.
// A consistently replaced database still requires independent state trust.
func(k Keeper) ReviewLaunchHistory(ctx sdk.Context,owner sdk.AccAddress)(LaunchHistory,error){
 var empty LaunchHistory
 if e:=k.checkContext(ctx);e!=nil{return empty,e}
 if len(owner)!=20{return empty,fmt.Errorf("invalid launch owner")}
 kv:=ctx.KVStore(k.key)
 it:=kv.Iterator(nil,nil)
 defer it.Close()
 records:=map[string]State{}
 registrations:=map[string]Receipt{}
 projects:=map[string]bool{}
 order:=[]string{}
 count:=0
 for ;it.Valid();it.Next(){
  count++;if count>LaunchAuditLimit{return empty,fmt.Errorf("incomplete launch audit")}
  key:=string(it.Key())
  switch{
  case strings.HasPrefix(key,"record/"):
   denom:=strings.TrimPrefix(key,"record/")
   s,e:=k.State(ctx,denom);if e!=nil{return empty,e}
   if projects[s.Project]{return empty,fmt.Errorf("duplicate factory project")}
   projects[s.Project]=true
   records[denom]=s;order=append(order,denom)
  case strings.HasPrefix(key,"receipt/"):
   id:=strings.TrimPrefix(key,"receipt/")
   row,e:=k.Operation(ctx,id);if e!=nil{return empty,e}
   if row.Action=="register"{
    if _,ok:=registrations[row.Denom];ok{return empty,fmt.Errorf("duplicate launch registration")}
    registrations[row.Denom]=row
   }
  default:return empty,fmt.Errorf("unknown factory state key")
  }
 }
 // Pinned SDK store/v2.0.0 cacheMergeIterator.Error reports this
 // exact error on normal exhaustion, including empty outer caches.
 // All other iterator errors remain fatal; this is a fixture scan,
 // not an independently proven complete production index.
 if e:=it.Error();e!=nil&&(it.Valid()||e.Error()!="invalid cacheMergeIterator"){return empty,e}
 if len(records)!=len(registrations){return empty,fmt.Errorf("launch history incomplete")}
 out:=LaunchHistory{ChainID:k.chainID,Owner:hex.EncodeToString(owner),Registrations:[]RegisteredLaunch{}}
 for _,denom:=range order{
  s:=records[denom];row,ok:=registrations[denom]
  if !ok||row.Actor!=s.Record.Creator{return empty,fmt.Errorf("launch registration mismatch")}
  if s.Record.Creator==out.Owner{out.Registrations=append(out.Registrations,RegisteredLaunch{s,row})}
 }
 return out,nil
}

// ReviewNextLaunch derives count from committed factory records, and for
// additional registrations rechecks the native Citizen custody fixture.
// Funding/approval must be independently authenticated by the host; these
// flags are NOT transaction parameters. No reservation or authorization
// is persisted. Actual Register still uses existing claim-linked authority.
func(k Keeper) ReviewNextLaunch(ctx sdk.Context,owner sdk.AccAddress,ownFundingVerified,projectApproved bool)error{
 h,e:=k.ReviewLaunchHistory(ctx,owner);if e!=nil{return e}
 v:=access.LaunchAccessView{PriorLaunches:uint64(len(h.Registrations)),OwnFundingVerified:ownFundingVerified,ProjectApproved:projectApproved}
 if v.PriorLaunches>0{
  if k.deposits.Key==nil||k.deposits.Key.Name()!=escrow.NativeFixtureStore||k.deposits.Bank==nil{return fmt.Errorf("additional launch requires native citizen custody")}
  if _,e=k.deposits.Eligible(ctx,owner);e!=nil{return e}
  v.CitizenQualified=true
 }
 return access.ReviewLaunchAccess(v)
}
