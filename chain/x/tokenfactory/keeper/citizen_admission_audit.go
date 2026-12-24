package keeper

import (
 "encoding/hex"
 "fmt"
 "reflect"
 "sort"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// validateCitizenPrefix reconciles a receipt's historically eligible
// journal prefix against the independently loaded native custody journal.
// Subsequent release/relock events do not invalidate a historical launch.
// Equal-second events may have occurred later in execution order; the
// legacy escrow encoding has no block/transaction/message positions.
// This is not a historical bank balance proof or current authorization.
func validateCitizenPrefix(p CitizenAdmission,current lock.History)error{
 if e:=validateCitizenObservation(p);e!=nil{return e}
 n:=len(p.History.Events)
 if current.Owner!=p.History.Owner||current.Budget!=p.History.Budget||
  len(current.Events)<n||!reflect.DeepEqual(current.Events[:n],p.History.Events){
  return fmt.Errorf("citizen admission history prefix mismatch")
 }
 if len(current.Events)>n&&current.Events[n].At<p.At{
  return fmt.Errorf("citizen admission omitted earlier custody event")
 }
 return nil
}

func registrationPosition(row RegisteredLaunch)*SignedRegistrationPosition{
 if row.Registration.Funding==nil{return nil}
 return row.Registration.Funding.Registration
}

func citizenObservation(row RegisteredLaunch)*CitizenAdmission{
 if row.Registration.Funding==nil{return nil}
 return row.Registration.Funding.Citizen
}

// auditCitizenRanks uses the complete reconciled registration set, not
// a receipt-supplied count. Different heights give exact order. Within
// a height, signed registrations have exact relative order; historical
// host-only or legacy registrations lack positions. In mixed groups
// validate the possible rank interval and consistency of all known ranks;
// never manufacture a precise position for an old receipt.
func auditCitizenRanks(rows []RegisteredLaunch)error{
 ordered:=append([]RegisteredLaunch(nil),rows...)
 sort.Slice(ordered,func(i,j int)bool{
  a,b:=ordered[i],ordered[j]
  if a.State.Record.Creator!=b.State.Record.Creator{return a.State.Record.Creator<b.State.Record.Creator}
  if a.Registration.Height!=b.Registration.Height{return a.Registration.Height<b.Registration.Height}
  x,y:=registrationPosition(a),registrationPosition(b)
  if (x==nil)!=(y==nil){return x!=nil}
  if x!=nil&&y!=nil{
   if x.TxIndex!=y.TxIndex{return x.TxIndex<y.TxIndex}
   if x.MsgIndex!=y.MsgIndex{return x.MsgIndex<y.MsgIndex}
  }
  return a.State.Record.Denom<b.State.Record.Denom
 })
 var prior uint64
 for i:=0;i<len(ordered);{
  owner,height:=ordered[i].State.Record.Creator,ordered[i].Registration.Height
  if i==0||ordered[i-1].State.Record.Creator!=owner{prior=0}
  j:=i
  for j<len(ordered)&&ordered[j].State.Record.Creator==owner&&ordered[j].Registration.Height==height{j++}
  signed:=i
  for signed<j&&registrationPosition(ordered[signed])!=nil{signed++}
  unknown:=uint64(j-signed)
  seen:=map[uint64]bool{}
  var previousOffset uint64
  for k:=i;k<j;k++{
   p:=citizenObservation(ordered[k]);if p==nil{continue}
   min,max:=prior,prior+uint64(j-i)-1
   if k<signed{min=prior+uint64(k-i);max=min+unknown}
   if p.Owner!=owner||p.PriorLaunches==0||p.PriorLaunches<min||p.PriorLaunches>max||seen[p.PriorLaunches]{
    return fmt.Errorf("citizen admission lifetime rank mismatch")
   }
   seen[p.PriorLaunches]=true
   if k<signed{
    offset:=p.PriorLaunches-min
    if offset<previousOffset{return fmt.Errorf("citizen admission signed order mismatch")}
    previousOffset=offset
   }
  }
  prior+=uint64(j-i)
  i=j
 }
 return nil
}

// Full cross-store audit only; neither a point-read count nor the
// historical snapshot itself authorizes subsequent launches. Load the
// validated custody journal once per owner, even with multiple projects.
func(k Keeper) auditCitizenAdmissions(ctx sdk.Context,rows []RegisteredLaunch)error{
 if e:=auditCitizenRanks(rows);e!=nil{return e}
 histories:=map[string]lock.History{}
 for _,row:=range rows{
  p:=citizenObservation(row);if p==nil{continue}
  h,ok:=histories[p.Owner]
  if !ok{
   raw,e:=hex.DecodeString(p.Owner);if e!=nil||len(raw)!=20{return fmt.Errorf("invalid citizen history owner")}
   h,e=k.deposits.ReviewNativeHistory(ctx,sdk.AccAddress(raw));if e!=nil{return e}
   histories[p.Owner]=h
  }
  if e:=validateCitizenPrefix(*p,h);e!=nil{return e}
 }
 return nil
}
