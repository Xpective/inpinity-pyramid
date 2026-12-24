package monetary

import (
 "math/big"
 "strings"
 "testing"
)

func TestMonetaryRecoveryCrossLedger(t *testing.T){
 g,v,base,routes,gpin,gs,f,b,a:=globalRewardFixture(t)
 genesis,_:=budgetInt(PlannedGenesisUnits)
 projected:=Project(1,genesis)
 b.Supply=projected.Net.String();a.Supply=b.Supply
 stake:=TimeStakePolicy{TimeWeightedSchema,gpin,[]TimeStakeBinding{{"native","uinpi",strings.Repeat("1",40)}}}
 for i,r:=range routes{stake.Bindings=append(stake.Bindings,TimeStakeBinding{g.Programs[i].PoolPolicyHash,r.Identity.LPDenom,strings.Repeat(string(rune('2'+i)),40)})}
 sp,e:=TimeStakePolicyPin(stake,g,v,base,routes);if e!=nil{t.Fatal(e)}
 st,e:=NewTimeStakeState(stake,g,v,base,routes,sp);if e!=nil{t.Fatal(e)}
 snap:=[]TimeStakeSnapshot{}
 for i,x:=range stake.Bindings{
  supply,locked:=a.Supply,"0";if i>0{supply,locked="1000","100"}
  snap=append(snap,TimeStakeSnapshot{x,"0",supply,locked,nil})
 }
 st,reward,funding,e:=ReviewTimeWeightedFunding(stake,g,v,base,routes,sp,st,gs,f,1,"100000000000000000000",b.Validators,b,a,snap,snap)
 if e!=nil{t.Fatal(e)}
 _,_,roster,_,_,_,_,_:=releaseFixture(t)
 rp,e:=LiquidityRosterPin(roster);if e!=nil{t.Fatal(e)}
 exchange:=ExchangeMandatePolicy{Schema:ExchangeMandateSchema,RewardHash:gpin,RosterHash:rp,ReserveFloor:"1",Ceiling:"1000",PerTx:"100",StartOrdinal:1,Venues:[]ExchangeVenue{{"fixture","cex",strings.Repeat("4",40),"quote",strings.Repeat("a",64),"1000"}}}
 ep,e:=ExchangeMandatePolicyPin(exchange,g,v,base,routes);if e!=nil{t.Fatal(e)}
 ex,e:=NewExchangeReservationState(exchange,g,v,base,routes,ep);if e!=nil{t.Fatal(e)}
 p:=MonetaryRecoveryPolicy{MonetaryRecoverySchema,gpin,sp,ep,[4]string{strings.Repeat("5",40),strings.Repeat("6",40),strings.Repeat("7",40),strings.Repeat("9",40)}}
 pin,e:=MonetaryRecoveryPolicyPin(p,g,v,base,routes,stake,exchange);if e!=nil{t.Fatal(e)}
 s:=MonetaryRecoverySnapshot{Supply:RecoverySupply{PlannedGenesisUnits,projected.Gross.String(),projected.Burned.String(),"0",a.Supply,1},Funding:funding,Bank:a,Reward:reward,Stake:st,StakeBank:snap,Exchange:ex}
 for _,r:=range g.Programs{s.LP=append(s.LP,RecoveryLP{r.PoolPolicyHash,LiquidityPoolSnapshot{BaseReserve:"1000",QuoteReserve:"1000",Shares:"1000",LockedShares:"100"},"1000","100"})}
 review:=func(s MonetaryRecoverySnapshot)(MonetaryRecoveryReport,error){return ReviewMonetaryRecovery(p,g,v,base,routes,stake,exchange,pin,roster,s)}
 got,e:=review(s)
 if e!=nil||!got.AccountingMatched||got.ProductionAuthorized||got.HistoricalExecutionVerified||got.FundedVault!="2250000000000000000"||got.NativeBankAccounted!="45000000000000000000"||got.RewardsAccrued!="0"||got.RewardsUnassigned!="675000000000000000"||got.Protected!="900000000000000000"||got.ProtectedUnreserved!=got.Protected{t.Fatal(got,e)}
 if again,e:=review(s);e!=nil||again!=got{t.Fatal("nondeterministic checkpoint",again,e)}
 for _,fault:=range []string{"gross","burn","external","supply","ordinal","funding","reward","stake","lp","exchange","coverage"}{
  bad:=s
  switch fault{
  case "gross":bad.Supply.Gross="1"
  case "burn":bad.Supply.RegularBurned="0"
  case "external":bad.Supply.ExternalBurned="1"
  case "supply":bad.Bank.Supply="1"
  case "ordinal":bad.Stake.Ordinal=0
  case "funding":bad.Funding.RemainingCapacity="1"
  case "reward":bad.Reward.Protected="1"
  case "stake":bad.Stake.Programs=append([]TimeStakeProgram{},s.Stake.Programs...);bad.Stake.Programs[0].Unassigned="0"
  case "lp":bad.LP=append([]RecoveryLP{},s.LP...);bad.LP[0].Locked="99"
  case "exchange":bad.Exchange.PolicyHash=strings.Repeat("f",64)
  case "coverage":
   // Native escrow alone covers the full supply, but shares it with
   // already-accounted validator and vault balances.
   bad.StakeBank=append([]TimeStakeSnapshot{},s.StakeBank...)
   owner:=strings.Repeat("e",40)
   bad.StakeBank[0].Held=a.Supply;bad.StakeBank[0].Positions=[]TimeStakePosition{{owner,a.Supply}}
   bad.Stake.Programs=append([]TimeStakeProgram{},s.Stake.Programs...)
   bad.Stake.Programs[0].Accounts=[]TimeStakeAccount{{owner,a.Supply,"0"}}
  }
  if _,e:=review(bad);e==nil{t.Fatal("accepted inconsistent recovery",fault)}
 }
 bad:=p;bad.FundingAccounts[0]=stake.Bindings[0].Custody
 if _,e=MonetaryRecoveryPolicyPin(bad,g,v,base,routes,stake,exchange);e==nil{t.Fatal("custody alias")}
 bad=p;bad.FundingAccounts[0]=exchange.Venues[0].Destination
 if _,e=MonetaryRecoveryPolicyPin(bad,g,v,base,routes,stake,exchange);e==nil{t.Fatal("exchange destination alias")}
 // Independently consistent external burn reduces net, never gross.
 reduced:=s;reduced.Supply.ExternalBurned="1";reduced.Supply.Actual=new(big.Int).Sub(projected.Net,big.NewInt(1)).String();reduced.Bank.Supply=reduced.Supply.Actual
 reduced.StakeBank=append([]TimeStakeSnapshot{},s.StakeBank...);reduced.StakeBank[0].Supply=reduced.Supply.Actual
 if x,e:=review(reduced);e!=nil||x.CheckpointHash==got.CheckpointHash{t.Fatal("external burn",x,e)}
 checkFullRecovery(t,p,g,v,base,routes,stake,exchange,pin,roster,s)
}
