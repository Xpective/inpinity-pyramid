package monetary

import (
 "fmt"
 "math/big"
 "sort"
)

const TimeWeightedSchema = "inpinity.time-weighted-staking.review.v1"
const timeStakeMaxAccounts = 4096

// One controller for all funded programs. A stake snapshot is a candidate
// for the NEXT ordinal, not a retroactive claim on the current reward.
// The host must authenticate positions, actual escrow, eligibility and
// custody throughout each interval. No transfer or claim is executed here.
type TimeStakeBinding struct { Program, Denom, Custody string }
type TimeStakePolicy struct { Schema, RewardHash string; Bindings []TimeStakeBinding }
type TimeStakePosition struct { Owner, Units string }
type TimeStakeSnapshot struct {
 Binding TimeStakeBinding
 Held, Supply, ProtocolLocked string
 Positions []TimeStakePosition
}
type TimeStakeAccount struct { Owner, Stake, Accrued string }
type TimeStakeProgram struct {
 Binding TimeStakeBinding
 Funded, Unassigned string
 Accounts []TimeStakeAccount
}
type TimeStakeState struct { PolicyHash string; Ordinal uint64; Programs []TimeStakeProgram }

func TimeStakePolicyPin(p TimeStakePolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest)(string,error){
 gp,e:=GlobalRewardPolicyPin(g,v,base,routes)
 if e!=nil||p.Schema!=TimeWeightedSchema||p.RewardHash!=gp||len(p.Bindings)!=len(routes)+1{return "",fmt.Errorf("time stake policy identity")}
 denied:=map[string]bool{};for _,r:=range routes{denied[r.Identity.LPCustody]=true};denied[base.Identity.LPCustody]=true
 denoms:=map[string]bool{}
 for i,b:=range p.Bindings{
  program,denom:="native",base.Identity.BaseDenom
  if i>0{program=g.Programs[i-1].PoolPolicyHash;denom=routes[i-1].Identity.LPDenom}
  if b.Program!=program||b.Denom!=denom||denoms[denom]||!liquidityCustodyPattern.MatchString(b.Custody)||denied[b.Custody]{return "",fmt.Errorf("time stake binding")}
  denied[b.Custody]=true;denoms[denom]=true
 }
 return revenuePin(TimeWeightedSchema,p)
}
func NewTimeStakeState(p TimeStakePolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,expected string)(TimeStakeState,error){
 pin,e:=TimeStakePolicyPin(p,g,v,base,routes);if e!=nil||pin!=expected{return TimeStakeState{},fmt.Errorf("time stake pin")}
 s:=TimeStakeState{PolicyHash:pin,Programs:[]TimeStakeProgram{}}
 for _,b:=range p.Bindings{s.Programs=append(s.Programs,TimeStakeProgram{b,"0","0",[]TimeStakeAccount{}})}
 return s,nil
}

func timeStakeSnapshot(b TimeStakeBinding,s TimeStakeSnapshot,nativeSupply string)(map[string]string,error){
 if s.Binding!=b||len(s.Positions)>timeStakeMaxAccounts{return nil,fmt.Errorf("stake snapshot identity or size")}
 held,e:=budgetInt(s.Held);if e!=nil{return nil,e};supply,e:=budgetInt(s.Supply);if e!=nil{return nil,e};locked,e:=budgetInt(s.ProtocolLocked);if e!=nil{return nil,e}
 if (b.Program=="native"&&(s.Supply!=nativeSupply||locked.Sign()!=0))||budgetAdd(held,locked).Cmp(supply)>0{return nil,fmt.Errorf("stake custody coverage")}
 total:=new(big.Int);out:=map[string]string{}
 for i,r:=range s.Positions{
  n,e:=budgetInt(r.Units)
  if e!=nil||n.Sign()==0||!liquidityCustodyPattern.MatchString(r.Owner)||r.Owner==b.Custody||(i>0&&s.Positions[i-1].Owner>=r.Owner){return nil,fmt.Errorf("stake position")}
  total.Add(total,n);out[r.Owner]=r.Units
 }
 if total.Cmp(held)!=0{return nil,fmt.Errorf("stake escrow mismatch")};return out,nil
}
func timeStakeTotal(g GlobalRewardState,i int)string{if i==0{return g.NativeFunded};return g.Programs[i-1].Funded}

// A single prospective step advances every program and recomputes the
// original global funding transition exactly once. Prior positions earn
// this ordinal's funded increment; the next snapshot earns only later
// increments. Empty-stake funding and integer dust remain unassigned.
// No unassigned amount can be claimed, recycled or withdrawn by this API.
func ReviewTimeWeightedFunding(p TimeStakePolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,expected string,s TimeStakeState,priorReward GlobalRewardState,priorFunding LiquidityFundingState,ordinal uint64,gross,validator string,before,after LiquidityFundingBalances,priorStake,nextStake []TimeStakeSnapshot)(TimeStakeState,GlobalRewardState,LiquidityFundingState,error){
 deny:=func(e error)(TimeStakeState,GlobalRewardState,LiquidityFundingState,error){return s,priorReward,priorFunding,e}
 pin,e:=TimeStakePolicyPin(p,g,v,base,routes)
 if e!=nil||pin!=expected||s.PolicyHash!=pin||s.Ordinal!=priorReward.Ordinal||len(s.Programs)!=len(p.Bindings)||len(priorStake)!=len(p.Bindings)||len(nextStake)!=len(p.Bindings){return deny(fmt.Errorf("time stake state identity"))}
 nextReward,nextFunding,e:=ReviewGlobalRewardFunding(g,v,base,routes,p.RewardHash,priorReward,priorFunding,ordinal,gross,validator,before,after);if e!=nil{return deny(e)}
 out:=TimeStakeState{PolicyHash:pin,Ordinal:ordinal,Programs:[]TimeStakeProgram{}}
 for i,b:=range p.Bindings{
  prev:=s.Programs[i]
  if prev.Binding!=b||prev.Funded!=timeStakeTotal(priorReward,i)||len(prev.Accounts)>timeStakeMaxAccounts{return deny(fmt.Errorf("time stake program state"))}
  old,e:=timeStakeSnapshot(b,priorStake[i],before.Supply);if e!=nil{return deny(e)}
  fresh,e:=timeStakeSnapshot(b,nextStake[i],after.Supply);if e!=nil{return deny(e)}
  funded,e:=budgetInt(prev.Funded);if e!=nil{return deny(e)};unassigned,e:=budgetInt(prev.Unassigned);if e!=nil{return deny(e)}
  sum:=new(big.Int).Set(unassigned);positions:=map[string]TimeStakeAccount{}
  for j,a:=range prev.Accounts{
   n,e:=budgetInt(a.Stake);if e!=nil{return deny(e)};earned,e:=budgetInt(a.Accrued);if e!=nil{return deny(e)}
   if !liquidityCustodyPattern.MatchString(a.Owner)||a.Owner==b.Custody||(j>0&&prev.Accounts[j-1].Owner>=a.Owner)||(n.Sign()==0&&earned.Sign()==0){return deny(fmt.Errorf("invalid stake account state"))}
   if n.Sign()>0{if old[a.Owner]!=a.Stake{return deny(fmt.Errorf("previous stake substituted"))};delete(old,a.Owner)}
   sum.Add(sum,earned);positions[a.Owner]=a
  }
  if len(old)!=0||sum.Cmp(funded)!=0{return deny(fmt.Errorf("stake state conservation"))}
  total,e:=budgetInt(timeStakeTotal(nextReward,i));if e!=nil||total.Cmp(funded)<0{return deny(fmt.Errorf("stake funding regression"))}
  delta:=budgetSub(total,funded);held,_:=budgetInt(priorStake[i].Held);used:=new(big.Int)
  for _,a:=range prev.Accounts{
   n,_:=budgetInt(a.Stake);earned,_:=budgetInt(a.Accrued);share:=new(big.Int)
   if held.Sign()>0{share.Quo(new(big.Int).Mul(delta,n),held)}
   used.Add(used,share);a.Accrued=budgetAdd(earned,share).String();a.Stake="0";positions[a.Owner]=a
  }
  for owner,n:=range fresh{a,ok:=positions[owner];if !ok{a=TimeStakeAccount{Owner:owner,Accrued:"0"}};a.Stake=n;positions[owner]=a}
  if used.Cmp(delta)>0{return deny(fmt.Errorf("stake reward overflow"))}
  row:=TimeStakeProgram{Binding:b,Funded:total.String(),Unassigned:budgetAdd(unassigned,budgetSub(delta,used)).String(),Accounts:[]TimeStakeAccount{}}
  check,_:=budgetInt(row.Unassigned)
  for _,a:=range positions{if a.Stake!="0"||a.Accrued!="0"{row.Accounts=append(row.Accounts,a);n,_:=budgetInt(a.Accrued);check.Add(check,n)}}
  if len(row.Accounts)>timeStakeMaxAccounts||check.Cmp(total)!=0{return deny(fmt.Errorf("stake reward conservation or size"))}
  sort.Slice(row.Accounts,func(i,j int)bool{return row.Accounts[i].Owner<row.Accounts[j].Owner});out.Programs=append(out.Programs,row)
 }
 return out,nextReward,nextFunding,nil
}
