package policy

import "fmt"

const PublicLifecycleVersion = "inpinity.tokenfactory.public-lifecycle.study.v1"

// PublicLifecyclePlan is a detached candidate, not an installed state
// transition. The existing Record and Mint/Burn/CloseMint are the only
// supply arithmetic. Project status is separate from irreversible closure.
type PublicLifecyclePlan struct {
 Version, Action, Actor, StatusBefore, StatusAfter string
 Units, SupplyBefore, SupplyAfter string
 Next Record
}

// PreviewPublicLifecycle models proposed public-project rules. The
// caller must reconstruct record, controller, status and bank balances
// from authoritative sources. No method in this package grants rights.
// Citizen qualification governs additional registrations, not this
// candidate's operation on an already approved public project.
func PreviewPublicLifecycle(r Record, controller, status, actor, action, units, supply, ownSpendable string)(PublicLifecyclePlan,error){
 var empty PublicLifecyclePlan
 if e:=ValidateRecord(r,supply);e!=nil{return empty,e}
 if controller!=r.Creator||!accountPattern.MatchString(actor){return empty,fmt.Errorf("public lifecycle identity mismatch")}
 switch status{case "active","paused","disputed","archived":default:return empty,fmt.Errorf("invalid public lifecycle status")}
 if status=="archived"&&!r.MintClosed{return empty,fmt.Errorf("archived public mint must be closed")}
 p:=PublicLifecyclePlan{Version:PublicLifecycleVersion,Action:action,Actor:actor,StatusBefore:status,
  StatusAfter:status,Units:"0",SupplyBefore:supply,SupplyAfter:supply,Next:r}
 switch action{
 case "mint":
  if status!="active"||actor!=controller{return empty,fmt.Errorf("public mint requires active original owner")}
  v,e:=Mint(r,actor,units,supply);if e!=nil{return empty,e}
  p.Next,p.Units,p.SupplyAfter=v.Next,v.Amount,v.ExpectedSupplyAfter
 case "burn":
  // Holder retains control of their own spendable tokens, even if the
  // project is paused, disputed, archived or mint permanently closed.
  v,e:=Burn(r,actor,units,supply,ownSpendable);if e!=nil{return empty,e}
  p.Next,p.Units,p.SupplyAfter=v.Next,v.Amount,v.ExpectedSupplyAfter
 case "close","pause","resume","archive":
  if actor!=controller||units!=""{return empty,fmt.Errorf("invalid public lifecycle management request")}
  switch action{
  case "close":
   next,e:=CloseMint(r,actor,supply);if e!=nil{return empty,e}
   p.Next=next
  case "pause":
   if status!="active"{return empty,fmt.Errorf("public pause requires active project")}
   p.StatusAfter="paused"
  case "resume":
   if status!="paused"{return empty,fmt.Errorf("public resume requires paused project")}
   // Resuming project functions never reopens a closed mint.
   p.StatusAfter="active"
  case "archive":
   // Conservative candidate: pause and permanently close issuance first.
   // Remaining holder balances are not seized, burned or frozen.
   if status!="paused"||!r.MintClosed{return empty,fmt.Errorf("public archive requires paused and closed mint")}
   p.StatusAfter="archived"
  }
 default:return empty,fmt.Errorf("unknown public lifecycle action")
 }
 return p,nil
}
