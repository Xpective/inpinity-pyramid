package study

import (
 "fmt"
 "math/big"
 "regexp"
 "sort"
)

var profileID=regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,49}$")

// Power is supplied observation, not derived from stake, geography or reputation.
// ControlGroup is an asserted common-control cluster, not verified independence.
type OperatorProfile struct {
 ID, Region, ControlGroup string
 Power uint64
}
type Concentration struct {
 TotalPower string
 Operators, Regions, ControlGroups int
 ByRegion, ByGroup map[string]string
 GroupsAtLeastThird []string
 UnknownGroupPower string
 IndependenceAuthenticated, ConsensusChanged bool
}

func AnalyzeOperators(profiles []OperatorProfile)(Concentration,error){
 out:=Concentration{ByRegion:map[string]string{},ByGroup:map[string]string{},GroupsAtLeastThird:[]string{}}
 if len(profiles)==0||len(profiles)>10000{return out,fmt.Errorf("invalid profile count")}
 total:=new(big.Int);unknown:=new(big.Int)
 regions,groups:=map[string]*big.Int{},map[string]*big.Int{}
 seen:=map[string]bool{}
 add:=func(m map[string]*big.Int,k string,v *big.Int){if m[k]==nil{m[k]=new(big.Int)};m[k].Add(m[k],v)}
 for _,p:=range profiles{
  if !profileID.MatchString(p.ID)||seen[p.ID]||!profileID.MatchString(p.Region)||
   (p.ControlGroup!=""&&!profileID.MatchString(p.ControlGroup))||p.Power==0{return Concentration{},fmt.Errorf("invalid or duplicate operator")}
  seen[p.ID]=true
  power:=new(big.Int).SetUint64(p.Power)
  total.Add(total,power);add(regions,p.Region,power)
  if p.ControlGroup==""{unknown.Add(unknown,power)}else{add(groups,p.ControlGroup,power)}
 }
 out.TotalPower=total.String();out.UnknownGroupPower=unknown.String()
 out.Operators=len(profiles);out.Regions=len(regions);out.ControlGroups=len(groups)
 for k,v:=range regions{out.ByRegion[k]=new(big.Rat).SetFrac(v,total).RatString()}
 for k,v:=range groups{
  share:=new(big.Rat).SetFrac(v,total);out.ByGroup[k]=share.RatString()
  if share.Cmp(big.NewRat(1,3))>=0{out.GroupsAtLeastThird=append(out.GroupsAtLeastThird,k)}
 }
 sort.Strings(out.GroupsAtLeastThird)
 return out,nil
}
