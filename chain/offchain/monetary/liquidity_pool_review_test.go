package monetary

import (
 "math/big"
 "testing"
)

func TestNormalLiquiditySwapBothDirections(t *testing.T){
 s:=LiquidityPoolSnapshot{"1000000","500000","100000","100000"}
 for _,v:=range []struct{dir,input,out,fee,x,y string}{
  {"buy_base","10000","19550","5","980450","509995"},
  {"sell_base","10000","4935","5","1009995","495065"},
 }{
  got,e:=ReviewNormalLiquiditySwap(s,v.dir,v.input,"1")
  if e!=nil||got.Output!=v.out||got.ProtocolFee!=v.fee||got.Pool.BaseReserve!=v.x||got.Pool.QuoteReserve!=v.y||got.Pool.Shares!=s.Shares||got.Pool.LockedShares!=s.LockedShares{t.Fatal(v,got,e)}
  x,_:=budgetInt(got.Pool.BaseReserve);y,_:=budgetInt(got.Pool.QuoteReserve)
  if new(big.Int).Mul(x,y).Cmp(big.NewInt(500000000000))<0{t.Fatal("product decreased")}
 }
 p:=LiquidityBudgetPolicy{"100","100"}
 b,e:=NewLiquidityBudget().Fund(p,1,"0");if e!=nil{t.Fatal(e)}
 normal,e:=ReviewNormalLiquiditySwap(s,"buy_base","10000","1");if e!=nil{t.Fatal(e)}
 old,e:=ReviewLiquidityBuy(p,b,1,s.BaseReserve,s.QuoteReserve,"10000","1",0,false)
 if e!=nil||old.Output!=normal.Output||old.ProtocolFee!=normal.ProtocolFee||old.BaseAfter!=normal.Pool.BaseReserve||old.QuoteAfter!=normal.Pool.QuoteReserve||old.Budget!=b{t.Fatal(old,normal,e)}
 for _,v:=range [][3]string{{"other","100","1"},{"buy_base","0","1"},{"sell_base","1","1"},{"buy_base","100","1000000"},{"sell_base","01","1"}}{
  if _,e:=ReviewNormalLiquiditySwap(s,v[0],v[1],v[2]);e==nil{t.Fatal("invalid swap accepted",v)}
 }
}

func TestLiquidityLPProportionalAndOwnership(t *testing.T){
 s:=LiquidityPoolSnapshot{"1000000","500000","100000","100000"}
 add,e:=ReviewLiquidityLPAdd(s,"100000","100000","100000","50000","10000",false)
 if e!=nil||add.Shares!="10000"||add.Pool!=(LiquidityPoolSnapshot{"1100000","550000","110000","100000"}){t.Fatal(add,e)}
 if e=VerifyLiquidityLPDelta(add,add.Pool,"110000","100000");e!=nil{t.Fatal(e)}
 if e=VerifyLiquidityLPDelta(add,add.Pool,"110001","100000");e==nil{t.Fatal("wrong LP supply")}
 bad:=add.Pool;bad.QuoteReserve="550001"
 if e=VerifyLiquidityLPDelta(add,bad,"110000","100000");e==nil{t.Fatal("wrong reserve")}
 withdraw,e:=ReviewLiquidityLPWithdraw(add.Pool,"110000","100000","10000","10000","100000","50000")
 if e!=nil||withdraw.Pool!=s||withdraw.Base!="100000"||withdraw.Quote!="50000"{t.Fatal(withdraw,e)}
 for _,v:=range [][3]string{{"10000","10001","1"},{"0","1","1"},{"10001","1","1"},{"10000","1","100000"}}{
  if _,e:=ReviewLiquidityLPWithdraw(add.Pool,"110000","100000",v[0],v[1],v[2],"1");e==nil{t.Fatal("invalid withdrawal",v)}
 }
 if _,e=ReviewLiquidityLPAdd(s,"100000","100000","100000","50001","1",false);e==nil{t.Fatal("non-proportional")}
 if _,e=ReviewLiquidityLPAdd(s,"100000","100000","100000","50000","10001",false);e==nil{t.Fatal("min shares")}
 locked,e:=ReviewLiquidityLPAdd(s,"100000","100000","100000","50000","1",true)
 if e!=nil||locked.Pool.Shares!=locked.Pool.LockedShares{t.Fatal(locked,e)}
 if _,e=ReviewLiquidityLPWithdraw(locked.Pool,locked.Pool.Shares,locked.Pool.LockedShares,"1","1","1","1");e==nil{t.Fatal("locked share withdrawal")}
}

func TestFundedMicroSeedConsumesExistingBudget(t *testing.T){
 p:=LiquidityBudgetPolicy{"1000000000000000000","1000000000000000000"}
 const cap="14900000000000000000000000000"
 prior,e:=NewLiquidityFundingState(cap);if e!=nil{t.Fatal(e)}
 before:=LiquidityFundingBalances{"45000000000000000000","0","0","0","90000000000000000000"}
 after:=LiquidityFundingBalances{"42750000000000000000","1575000000000000000","450000000000000000","225000000000000000",before.Supply}
 pool:=LiquidityPoolSnapshot{"1000000000000000000","1000000","1000000","1000000"}
 run:=func(enabled,approved bool,quote,custody string)(LiquiditySeedDepositReview,error){
  return ReviewFundedSeedDeposit(p,prior,cap,1,"100000000000000000000",before.Validators,before,after,pool,pool.Shares,custody,quote,"1",enabled,approved)
 }
 plan,e:=run(true,true,"1000","1000000")
 if e!=nil||plan.Seed.SeedIntent!="1000000000000000"||plan.Funding.Budget.Funded!="450000000000000000"||
  plan.Funding.Budget.Spent!="1000000000000000"||plan.Funding.Budget.Balance!="449000000000000000"||
  plan.Funding.RemainingCapacity!="14899999997750000000000000000"||plan.LP.Shares!="1000"||
  plan.LP.Pool.LockedShares!="1001000"{t.Fatal(plan,e)}
 post:=after;post.Hybrid=plan.Funding.Budget.Balance
 q0,q1:=SeedQuoteBalances{"1000000","2000000"},SeedQuoteBalances{"999000","2000000"}
 verify:=func(f LiquidityFundingBalances,q SeedQuoteBalances)error{
  return VerifySeedDepositDelta(p,plan,cap,plan.LP.Pool,plan.LP.Pool.Shares,plan.LP.Pool.LockedShares,f,q0,q)
 }
 if e=verify(post,q1);e!=nil{t.Fatal(e)}
 if e=verify(after,q1);e==nil{t.Fatal("unspent hybrid balance")}
 for _,q:=range []SeedQuoteBalances{q0,{"998999","2000000"},{"999000","2000001"},{"999001","2000000"}}{
  if e=verify(post,q);e==nil{t.Fatal("bad quote debit or supply",q)}
 }
 for _,change:=range []func(*LiquidityFundingBalances){
  func(f *LiquidityFundingBalances){f.Supply="90000000000000000001"},
  func(f *LiquidityFundingBalances){f.Validators="42750000000000000001"},
 }{bad:=post;change(&bad);if e=verify(bad,q1);e==nil{t.Fatal("unrelated mutation",bad)}}
 for _,v:=range []struct{enabled,approved bool;quote,custody string}{
  {false,true,"1000","1000000"},{true,false,"1000","1000000"},{true,true,"0","1000000"},
  {true,true,"999","1000000"},{true,true,"1000","999999"},
 }{if _,e=run(v.enabled,v.approved,v.quote,v.custody);e==nil{t.Fatal("unsafe seed accepted",v)}}
 // Public LP is consistent bank state, not permission for protocol seed.
 public:=pool;public.LockedShares="999999"
 if _,e=ReviewFundedSeedDeposit(p,prior,cap,1,"100000000000000000000",before.Validators,before,after,public,public.Shares,public.LockedShares,"1000","1",true,true);e==nil{t.Fatal("public LP funded seed")}
 // The same prior ordinal cannot be reused once the host publishes the
 // returned shared budget. There is no separate per-pool funding state.
 if _,e=ReviewFundedSeedDeposit(p,plan.Funding,cap,1,"100000000000000000000",before.Validators,before,after,pool,pool.Shares,pool.LockedShares,"1000","1",true,true);e==nil{t.Fatal("seed replay")}
}
