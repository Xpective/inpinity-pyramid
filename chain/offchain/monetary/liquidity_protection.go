package monetary

import (
 "fmt"
 "math/big"
)

// LiquidityCircuit is a review-only latch, not another pool or budget
// store. Host owns authenticated evidence, authority and atomic persistence.
// A trip disables protected outflows, not a holder's ordinary exit.
type LiquidityCircuit struct{
 Identity LiquidityOrderIdentity // Owner is the independently chosen governance identity
 TrippedAt, LastWindow uint64
 Healthy uint32
 Paused bool
}
func(c LiquidityCircuit) valid(expected LiquidityOrderIdentity)bool{
 if c.Identity!=expected||c.Healthy>3||c.LastWindow%100!=0||
  !liquidityID.MatchString(expected.ChainID)||!liquidityID.MatchString(expected.PoolID)||
  !liquidityID.MatchString(expected.BaseDenom)||!liquidityID.MatchString(expected.QuoteDenom)||
  expected.BaseDenom==expected.QuoteDenom||!liquidityID.MatchString(expected.Owner)||
  !liquidityHash.MatchString(expected.GenesisHash)||!liquidityHash.MatchString(expected.PolicyHash){return false}
 if c.TrippedAt==0{return !c.Paused&&c.Healthy==0&&c.LastWindow==0}
 if c.LastWindow<c.TrippedAt&&c.Healthy!=0{return false}
 if c.Healthy>0&&(c.LastWindow<=c.TrippedAt||c.LastWindow-c.TrippedAt<uint64(c.Healthy)*100){return false}
 if c.Paused{return true}
 return c.Healthy==3
}
func(c LiquidityCircuit) Trip(expected LiquidityOrderIdentity,ordinal uint64,verifiedIncident bool)(LiquidityCircuit,error){
 if !c.valid(expected)||!verifiedIncident||ordinal==0||ordinal<=c.TrippedAt||ordinal<c.LastWindow{return c,fmt.Errorf("invalid circuit incident")}
 c.Paused=true;c.TrippedAt=ordinal;c.LastWindow=ordinal-ordinal%100;c.Healthy=0
 return c,nil
}
// ObserveHealthy takes a completed, independently verified window. A gap
// or unhealthy observation resets the counter; no automatic unpause.
func(c LiquidityCircuit) ObserveHealthy(expected LiquidityOrderIdentity,end uint64,healthy,verified bool)(LiquidityCircuit,error){
 if !c.valid(expected)||!c.Paused||!verified||end==0||end%100!=0||end<=c.LastWindow||end<=c.TrippedAt{return c,fmt.Errorf("invalid circuit window")}
 // Only windows entirely after the trip can count. A partial window is
 // recorded as a reset, and cannot shorten the cooling interval.
 if end-c.TrippedAt<100||!healthy||end-c.LastWindow!=100{c.Healthy=0}else if c.Healthy<3{c.Healthy++}
 c.LastWindow=end;return c,nil
}
func(c LiquidityCircuit) Resume(expected LiquidityOrderIdentity,ordinal uint64,independentApproval bool)(LiquidityCircuit,error){
 if !c.valid(expected)||!c.Paused||!independentApproval||c.Healthy!=3||ordinal<=c.LastWindow||ordinal-c.LastWindow>100{return c,fmt.Errorf("circuit resume not permitted")}
 c.Paused=false;return c,nil
}

// Protection inputs are externally verified fixture observations. No AI,
// local clock, price target, or mere caller boolean can be production
// authority. These flags describe additional host obligations.
type LiquidityProtectionView struct{
 PolicyApproved, CurrentEvidence, QuoteHealthy, EnforcedProtocolLock, DistinctAccounts bool
}
func(c LiquidityCircuit) ProtectedRate(expected LiquidityOrderIdentity,ordinal uint64,risk LiquidityRiskReview,
 pool LiquidityPoolSnapshot,input,supply,custody string,v LiquidityProtectionView)uint32{
 if !c.valid(expected)||c.Paused||!v.PolicyApproved||!v.CurrentEvidence||!v.QuoteHealthy||!v.EnforcedProtocolLock||!v.DistinctAccounts{return 0}
 if c.TrippedAt!=0&&(ordinal<=c.LastWindow){return 0}
 if risk.Cursor==nil{return 0}
 r:=risk.Cursor
 if c.TrippedAt!=0&&r.EndOrdinal<c.LastWindow{return 0}
 if r.ChainID!=expected.ChainID||r.GenesisHash!=expected.GenesisHash||r.PolicyHash!=expected.PolicyHash||
 r.PoolID!=expected.PoolID||r.BaseDenom!=expected.BaseDenom||r.QuoteDenom!=expected.QuoteDenom{return 0}
 if ok,e:=ReviewLiquidityLPCoverage(pool,supply,custody);e!=nil||!ok{return 0}
 return risk.Effective(ordinal,pool,input)
}

// Exit balances are actual holder balance and both underlying asset
// supplies, before/after a public LP redemption. The caller must bind
// accounts/denoms and derive the plan via ReviewLiquidityLPWithdraw from
// authenticated holder spendable LP, not accept an untrusted plan.
type LiquidityExitBalances struct{
 HolderLP, HolderBase, HolderQuote, BaseSupply, QuoteSupply string
}
func VerifyPublicLiquidityExit(plan LiquidityLPReview,prior,actual LiquidityPoolSnapshot,
 shares,custody string,before,after LiquidityExitBalances)error{
 if plan.Action!="withdraw"||plan.Locked||prior.LockedShares!=actual.LockedShares||before.BaseSupply!=after.BaseSupply||before.QuoteSupply!=after.QuoteSupply{return fmt.Errorf("invalid public exit identity")}
 if e:=VerifyLiquidityLPDelta(plan,actual,shares,custody);e!=nil{return e}
 // Recompute the same mathematical exit from the pre-state. HolderLP
 // is total actual balance, not a substitute for spendability at approval.
 recomputed,e:=ReviewLiquidityLPWithdraw(prior,prior.Shares,prior.LockedShares,before.HolderLP,plan.Shares,plan.Base,plan.Quote)
 if e!=nil||recomputed!=plan{return fmt.Errorf("public exit plan mismatch")}
 raw:=[]string{before.HolderLP,after.HolderLP,before.HolderBase,after.HolderBase,before.HolderQuote,after.HolderQuote,
 before.BaseSupply,before.QuoteSupply,plan.Shares,plan.Base,plan.Quote,prior.BaseReserve,prior.QuoteReserve,actual.BaseReserve,actual.QuoteReserve}
 v:=make([]*big.Int,len(raw))
 for i,x:=range raw{n,e:=budgetInt(x);if e!=nil{return e};v[i]=n}
 if budgetSub(v[0],v[8]).Cmp(v[1])!=0||budgetAdd(v[2],v[9]).Cmp(v[3])!=0||
 budgetAdd(v[4],v[10]).Cmp(v[5])!=0||
 budgetAdd(v[2],v[11]).Cmp(v[6])>0||budgetAdd(v[3],v[13]).Cmp(v[6])>0||
 budgetAdd(v[4],v[12]).Cmp(v[7])>0||budgetAdd(v[5],v[14]).Cmp(v[7])>0{return fmt.Errorf("public exit bank delta mismatch")}
 return nil
}

// Timed LP release is deliberately separate from permanent protocol
// custody and from redemption. A release only returns LP to the original
// holder; no reserve withdrawal or change to total LP supply is implied.
type LiquidityTermLock struct{
 ChainID,PolicyHash,PoolID,LPDenom,Owner,ID,Shares string
 OpenedAt,UnlockAt int64
 Released bool
}
func ReviewLiquidityTermRelease(lock,expected LiquidityTermLock,actor string,now int64)(LiquidityTermLock,error){
 if lock!=expected||lock.Released||actor!=lock.Owner||!liquidityCustodyPattern.MatchString(actor)||
 !liquidityID.MatchString(lock.ChainID)||!liquidityID.MatchString(lock.PoolID)||!liquidityID.MatchString(lock.LPDenom)||
 !liquidityHash.MatchString(lock.PolicyHash)||!liquidityHash.MatchString(lock.ID)||
 lock.OpenedAt<=0||lock.UnlockAt<=lock.OpenedAt||now<lock.UnlockAt{return lock,fmt.Errorf("term lock not releasable")}
 term:=lock.UnlockAt-lock.OpenedAt
 if term!=180*86400&&term!=365*86400{return lock,fmt.Errorf("unknown term")}
 if n,e:=budgetInt(lock.Shares);e!=nil||n.Sign()==0{return lock,fmt.Errorf("invalid term shares")}
 lock.Released=true;return lock,nil
}
