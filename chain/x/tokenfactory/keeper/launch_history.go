package keeper

import (
 "encoding/hex"
 "fmt"
 "strings"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

// A successful factory registration consumes a launch opportunity even
// before minting. Drafts and unregistered charters do not. This bounded
// fixture audit is not a historical execution proof or production query.
const LaunchAuditLimit = 65536

type RegisteredLaunch struct {
 State State
 Registration Receipt
}
type LaunchHistory struct {
 ChainID, Owner string
 Registrations []RegisteredLaunch
}

// scanLaunchNamespace is retained for legacy migration and independent
// fixture reconciliation. The indexed read does not need this iterator.
func(k Keeper) scanLaunchNamespace(ctx sdk.Context, allowIndex bool)([]RegisteredLaunch,error){
 if e:=k.checkContext(ctx);e!=nil{return nil,e}
 kv:=ctx.KVStore(k.key)
 it:=kv.Iterator(nil,nil)
 defer it.Close()
 records:=map[string]State{}
 registrations:=map[string]Receipt{}
 lifecycle:=map[string][]Receipt{}
 projects:=map[string]bool{}
 order:=[]string{}
 positions:=newGlobalExecutionPositions()
 count:=0
 executionRows:=map[string]string{}
 for ;it.Valid();it.Next(){
  if allowIndex&&strings.HasPrefix(string(it.Key()),executionPointPrefix){
   if len(executionRows)>=executionPointLimit{return nil,fmt.Errorf("execution index fixture bound")}
   executionRows[strings.TrimPrefix(string(it.Key()),executionPointPrefix)]=string(it.Value())
   continue
  }
  count++;if count>LaunchAuditLimit{return nil,fmt.Errorf("incomplete launch audit")}
  key:=string(it.Key())
  switch{
  case allowIndex&&(key==launchIndexKey||key==launchIndexMarker||key==pointIndexMarker||strings.HasPrefix(key,pointIndexPrefix)):
   // The caller independently checks both version marker and index bytes.
  case strings.HasPrefix(key,"record/"):
   denom:=strings.TrimPrefix(key,"record/")
   s,e:=k.State(ctx,denom);if e!=nil{return nil,e}
   if projects[s.Project]{return nil,fmt.Errorf("duplicate factory project")}
   projects[s.Project]=true
   records[denom]=s;order=append(order,denom)
  case strings.HasPrefix(key,"receipt/"):
   id:=strings.TrimPrefix(key,"receipt/")
   row,e:=k.Operation(ctx,id);if e!=nil{return nil,e}
   if e=positions.observe(row);e!=nil{return nil,e}
   if row.Funding!=nil&&!allowIndex{return nil,fmt.Errorf("funded receipt requires launch index")}
   if row.Action=="register"{
    if _,ok:=registrations[row.Denom];ok{return nil,fmt.Errorf("duplicate launch registration")}
    registrations[row.Denom]=row
   }else if row.Lifecycle!=nil{
    lifecycle[row.Denom]=append(lifecycle[row.Denom],row)
   }
  default:return nil,fmt.Errorf("unknown factory state key")
  }
 }
 // Pinned SDK store/v2.0.0 cacheMergeIterator.Error reports this
 // exact error on normal exhaustion, including empty outer caches.
 // All other iterator errors remain fatal; fixture audit only.
 if e:=it.Error();e!=nil&&(it.Valid()||e.Error()!="invalid cacheMergeIterator"){return nil,e}
 if len(executionRows)!=0{if e:=verifyExecutionPointRows(executionPointSnapshot(positions.entries),executionRows);e!=nil{return nil,e}}
 if len(records)!=len(registrations){return nil,fmt.Errorf("launch history incomplete")}
 out:=[]RegisteredLaunch{}
 for _,denom:=range order{
  s:=records[denom];row,ok:=registrations[denom]
  if !ok||row.Actor!=s.Record.Creator{return nil,fmt.Errorf("launch registration mismatch")}
  if s.Schema==PublicSchema{if e:=replayPublicLifecycle(s,row,lifecycle[denom]);e!=nil{return nil,e}}
  out=append(out,RegisteredLaunch{s,row})
 }
 return out,nil
}

// ReviewLaunchHistory resolves all registration entries and filters by
// immutable creator. In indexed mode it uses the existing record/receipt
// authority through a derived index installed by an explicit fixture
// migration. A trusted committed state and independent full reconciliation
// are still needed to detect arbitrary database replacement or omission.
func(k Keeper) ReviewLaunchHistory(ctx sdk.Context,owner sdk.AccAddress)(LaunchHistory,error){
 var empty LaunchHistory
 if e:=k.checkContext(ctx);e!=nil{return empty,e}
 if len(owner)!=20{return empty,fmt.Errorf("invalid launch owner")}
 idx,installed,e:=k.readLaunchIndex(ctx);if e!=nil{return empty,e}
 var rows []RegisteredLaunch
 if installed{rows,e=k.indexedLaunches(ctx,idx)}else{rows,e=k.scanLaunchNamespace(ctx,false)}
 if e!=nil{return empty,e}
 out:=LaunchHistory{ChainID:k.chainID,Owner:hex.EncodeToString(owner),Registrations:[]RegisteredLaunch{}}
 for _,row:=range rows{if row.State.Record.Creator==out.Owner{out.Registrations=append(out.Registrations,row)}}
 return out,nil
}

// ReviewNextLaunch derives count from committed factory records, and for
// additional registrations rechecks the native Citizen custody fixture.
// Funding/approval must be independently authenticated by the host; these
// flags are NOT transaction parameters. No reservation or authorization
// is persisted. Actual Register still uses existing claim-linked authority.
func(k Keeper) ReviewNextLaunch(ctx sdk.Context,owner sdk.AccAddress,ownFundingVerified,projectApproved bool)error{
 h,e:=k.ReviewLaunchHistory(ctx,owner);if e!=nil{return e}
 _,e=k.reviewLaunchCount(ctx,owner,uint64(len(h.Registrations)),ownFundingVerified,projectApproved)
 return e
}

// Only callers holding validated registration rows may supply prior.
// Never a message parameter or independently cached authorization.
func(k Keeper) reviewLaunchCount(ctx sdk.Context,owner sdk.AccAddress,prior uint64,ownFundingVerified,projectApproved bool)(lock.History,error){
 var history lock.History
 v:=access.LaunchAccessView{PriorLaunches:prior,OwnFundingVerified:ownFundingVerified,ProjectApproved:projectApproved}
 if prior>0{
  if k.deposits.Key==nil||k.deposits.Key.Name()!=escrow.NativeFixtureStore||k.deposits.Bank==nil{return history,fmt.Errorf("additional launch requires native citizen custody")}
  var e error
  history,e=k.deposits.Eligible(ctx,owner);if e!=nil{return lock.History{},e}
  v.CitizenQualified=true
 }
 return history,access.ReviewLaunchAccess(v)
}
