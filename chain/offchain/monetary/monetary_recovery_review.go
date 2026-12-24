package monetary

import (
 "fmt"
 "math/big"
)

const MonetaryRecoverySchema = "inpinity.monetary-recovery.review.v1"

// Detached checkpoint review of the no-withdrawal Growth Vault model.
// The host must authenticate every bank account and snapshot independently.
// These address bindings are not a proof of custody or complete bank state.
type MonetaryRecoveryPolicy struct {
 Schema, RewardHash, StakeHash, ExchangeHash string
 FundingAccounts [4]string // validators, long-term, hybrid, matching
}
type RecoverySupply struct {
 Genesis, Gross, RegularBurned, ExternalBurned, Actual string
 Ordinal uint64
}
type RecoveryLP struct {
 PoolPolicyHash string
 Pool LiquidityPoolSnapshot
 Supply, Locked string
}
type MonetaryRecoverySnapshot struct {
 Supply RecoverySupply
 Funding LiquidityFundingState
 Bank LiquidityFundingBalances
 Reward GlobalRewardState
 Stake TimeStakeState
 StakeBank []TimeStakeSnapshot
 LP []RecoveryLP
 Exchange ExchangeReservationState
}
type MonetaryRecoveryReport struct {
 CheckpointHash, FundedVault, NativeBankAccounted, NativeBankUnaccounted string
 Protected, ExchangeReserved, ProtectedUnreserved, RewardsAccrued, RewardsUnassigned string
 AccountingMatched, HistoricalExecutionVerified, ProductionAuthorized bool
}

func MonetaryRecoveryPolicyPin(p MonetaryRecoveryPolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,stake TimeStakePolicy,exchange ExchangeMandatePolicy)(string,error){
 gp,e:=GlobalRewardPolicyPin(g,v,base,routes);if e!=nil{return "",e}
 sp,e:=TimeStakePolicyPin(stake,g,v,base,routes);if e!=nil{return "",e}
 ep,e:=ExchangeMandatePolicyPin(exchange,g,v,base,routes);if e!=nil{return "",e}
 if p.Schema!=MonetaryRecoverySchema||p.RewardHash!=gp||p.StakeHash!=sp||p.ExchangeHash!=ep{return "",fmt.Errorf("recovery policy identity")}
 seen:=map[string]bool{}
 add:=func(addr string)error{
  if !liquidityCustodyPattern.MatchString(addr)||addr=="0000000000000000000000000000000000000000"||seen[addr]{return fmt.Errorf("recovery custody alias or invalid account")}
  seen[addr]=true;return nil
 }
 for _,a:=range p.FundingAccounts{if e=add(a);e!=nil{return "",e}}
 // Base route may be one of the approved reward routes; count it once.
 for _,r:=range routes{if e=add(r.Identity.LPCustody);e!=nil{return "",e}}
 found:=false
 bp,_:=LiquidityPolicyManifestPin(base)
 for _,r:=range routes{h,_:=LiquidityPolicyManifestPin(r);if h==bp{found=true}}
 if !found{if e=add(base.Identity.LPCustody);e!=nil{return "",e}}
 for _,b:=range stake.Bindings{if e=add(b.Custody);e!=nil{return "",e}}
 for _,x:=range exchange.Venues{if e=add(x.Destination);e!=nil{return "",e}}
 return revenuePin(MonetaryRecoverySchema+"/policy",p)
}

// Reconcile one current checkpoint. This does not reconstruct historical
// allocation decisions or verify that the supplied external burns occurred.
// The canonical digest is for later independent pinning, not a signature.
func ReviewMonetaryRecovery(p MonetaryRecoveryPolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,stake TimeStakePolicy,exchange ExchangeMandatePolicy,expected string,roster LiquidityObservationRoster,s MonetaryRecoverySnapshot)(MonetaryRecoveryReport,error){
 var empty MonetaryRecoveryReport
 pin,e:=MonetaryRecoveryPolicyPin(p,g,v,base,routes,stake,exchange)
 if e!=nil||pin!=expected{return empty,fmt.Errorf("recovery policy pin")}
 q:=s.Supply
 if e=ValidatePlannedGenesisSupply(q.Genesis);e!=nil{return empty,e}
 genesis,_:=budgetInt(q.Genesis)
 projected:=Project(q.Ordinal,genesis)
 ext,e:=budgetInt(q.ExternalBurned)
 if e!=nil||ext.Cmp(projected.Net)>0||q.Gross!=projected.Gross.String()||q.RegularBurned!=projected.Burned.String()||q.Actual!=budgetSub(projected.Net,ext).String()||s.Bank.Supply!=q.Actual{return empty,fmt.Errorf("recovery native supply")}
 if q.Ordinal!=s.Reward.Ordinal||q.Ordinal!=s.Stake.Ordinal||s.Stake.PolicyHash!=p.StakeHash||len(s.Stake.Programs)!=len(stake.Bindings)||len(s.StakeBank)!=len(stake.Bindings)||len(s.LP)!=len(routes){return empty,fmt.Errorf("recovery ordinal or program mismatch")}
 ex,e:=ReviewExchangeReservations(exchange,g,v,base,routes,p.ExchangeHash,roster,s.Exchange,s.Reward,s.Funding,s.Bank);if e!=nil{return empty,e}
 cap,_:=budgetInt(base.InitialCapacity);remaining,_:=budgetInt(s.Funding.RemainingCapacity)
 funded:=budgetSub(cap,remaining)
 // Upper bound from cumulative validator emissions; actual funding may be
 // smaller due to per-block rounding, cap or inactive funding policy.
 if funded.Cmp(rewardFraction(projected.Buckets["validators"],500))>0{return empty,fmt.Errorf("recovery funding exceeds issuance envelope")}
 accounted:=new(big.Int)
 for _,str:=range []string{s.Bank.Validators,s.Bank.LongTerm,s.Bank.Hybrid,s.Bank.Matching}{n,_:=budgetInt(str);accounted.Add(accounted,n)}
 accrued,unassigned:=new(big.Int),new(big.Int)
 for i,b:=range stake.Bindings{
  row,bank:=s.Stake.Programs[i],s.StakeBank[i]
  if row.Binding!=b||row.Funded!=timeStakeTotal(s.Reward,i)||len(row.Accounts)>timeStakeMaxAccounts{return empty,fmt.Errorf("recovery stake program")}
  positions,e:=timeStakeSnapshot(b,bank,q.Actual);if e!=nil{return empty,e}
  if i==0{held,_:=budgetInt(bank.Held);accounted.Add(accounted,held)}else{
   lp:=s.LP[i-1]
   if lp.PoolPolicyHash!=g.Programs[i-1].PoolPolicyHash||bank.Supply!=lp.Supply||bank.ProtocolLocked!=lp.Locked{return empty,fmt.Errorf("recovery LP supply or lock mismatch")}
   if _,e=ReviewLiquidityLPCoverage(lp.Pool,lp.Supply,lp.Locked);e!=nil{return empty,e}
  }
  u,e:=budgetInt(row.Unassigned);if e!=nil{return empty,e}
  sum:=new(big.Int).Set(u);unassigned.Add(unassigned,u)
  for j,a:=range row.Accounts{
   n,e:=budgetInt(a.Stake);if e!=nil{return empty,e};earned,e:=budgetInt(a.Accrued);if e!=nil{return empty,e}
   if !liquidityCustodyPattern.MatchString(a.Owner)||a.Owner==b.Custody||(j>0&&row.Accounts[j-1].Owner>=a.Owner)||(n.Sign()==0&&earned.Sign()==0){return empty,fmt.Errorf("recovery stake account")}
   if n.Sign()>0{if positions[a.Owner]!=a.Stake{return empty,fmt.Errorf("recovery stake position mismatch")};delete(positions,a.Owner)}
   sum.Add(sum,earned);accrued.Add(accrued,earned)
  }
  if len(positions)!=0||sum.String()!=row.Funded{return empty,fmt.Errorf("recovery stake reward conservation")}
 }
 supply,_:=budgetInt(q.Actual)
 if accounted.Cmp(supply)>0{return empty,fmt.Errorf("recovery native account coverage")}
 digest,e:=revenuePin(MonetaryRecoverySchema+"/checkpoint",struct{Policy string; Snapshot MonetaryRecoverySnapshot}{pin,s})
 if e!=nil{return empty,e}
 return MonetaryRecoveryReport{CheckpointHash:digest,FundedVault:funded.String(),NativeBankAccounted:accounted.String(),NativeBankUnaccounted:budgetSub(supply,accounted).String(),Protected:s.Reward.Protected,ExchangeReserved:ex.Reserved,ProtectedUnreserved:ex.ProtectedUnreserved,RewardsAccrued:accrued.String(),RewardsUnassigned:unassigned.String(),AccountingMatched:true},nil
}
