package monetary

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "math/big"
)

// Candidate snapshot commitment; not a Merkle membership or light-client
// proof. The caller must independently verify a committed bank/LP state.
type LiquidityPoolSnapshot struct {
 BaseReserve, QuoteReserve, Shares, LockedShares string
}
func LiquiditySnapshotPin(s LiquidityPoolSnapshot)(string,error){
 for _,raw:=range []string{s.BaseReserve,s.QuoteReserve,s.Shares,s.LockedShares}{
  if _,e:=budgetInt(raw);e!=nil{return "",e}
 }
 x,_:=budgetInt(s.BaseReserve);y,_:=budgetInt(s.QuoteReserve)
 shares,_:=budgetInt(s.Shares);locked,_:=budgetInt(s.LockedShares)
 if x.Sign()==0||y.Sign()==0||shares.Sign()==0||locked.Cmp(shares)>0{return "",fmt.Errorf("invalid pool snapshot")}
 raw,e:=liquidityBytes("inpinity.liquidity.pool-snapshot.review.v1\x00",s);if e!=nil{return "",e}
 hash:=sha256.Sum256(raw);return hex.EncodeToString(hash[:]),nil
}

type LiquidityRiskReview struct {
 Cursor *LiquidityObservationContext
 Rate, Pending, Confirmations uint32
}

// Risk floors match the existing offline Python candidate. All inputs are
// base units with six quote decimals. No target-price control.
func liquidityDepthOK(y,n *big.Int)bool{
 left:=new(big.Int).Mul(y,big.NewInt(99700000))
 right:=new(big.Int).Mul(new(big.Int).Add(new(big.Int).Mul(y,big.NewInt(10000)),new(big.Int).Mul(n,big.NewInt(9970))),big.NewInt(9000))
 return y.Sign()>0&&n.Sign()>0&&left.Cmp(right)>=0
}
func liquidityDepthCeiling(y *big.Int, risk uint32)uint32{
 var rate uint32
 for i,floor:=range []int64{20000000000,50000000000,100000000000,250000000000}{
  if y.Cmp(big.NewInt(floor))>=0&&risk<=[]uint32{100,75,50,25}[i]{rate=liquidityRates[i+1]}
 }
 return rate
}
func riskRateIndex(v uint32)int{for i,r:=range liquidityRates{if r==v{return i}};return -1}

// validRiskState is shared by admission and execution review. A restored
// malformed pending rung or cursor must not enable an old approved rate.
func(s LiquidityRiskReview) validRiskState()bool{
 idx:=riskRateIndex(s.Rate)
 if idx<0||s.Confirmations>2||(s.Confirmations==0&&s.Pending!=0)||
  (s.Confirmations>0&&(idx==4||s.Pending!=liquidityRates[idx+1])){return false}
 if s.Cursor==nil{return s.Rate==0&&s.Pending==0&&s.Confirmations==0}
 return s.Cursor.EndOrdinal>0&&s.Cursor.EndOrdinal%100==0
}

// Admit requires caller-selected context and a snapshot whose hash matches
// the signed context. No independent proof of the market measurements is
// supplied here. Persist this result atomically with the admission cursor.
func(s LiquidityRiskReview) Admit(o LiquidityObservation,sigs []LiquidityObservationSignature,
 roster LiquidityObservationRoster,pin string,expected LiquidityObservationContext,
 snapshot LiquidityPoolSnapshot)(LiquidityRiskReview,error){
 idx:=riskRateIndex(s.Rate)
 if !s.validRiskState(){
   return s,fmt.Errorf("invalid risk state")
 }
 actual,e:=LiquiditySnapshotPin(snapshot);if e!=nil{return s,e}
 locked:=snapshot.Shares==snapshot.LockedShares
 if actual!=expected.SnapshotHash||snapshot.QuoteReserve!=o.QuoteReserve||locked!=o.OwnershipOK{
  return s,fmt.Errorf("snapshot mismatch")
 }
 next,e:=AdvanceLiquidityObservation(s.Cursor,o,sigs,roster,pin,expected);if e!=nil{return s,e}
 result:=LiquidityRiskReview{Cursor:&next,Rate:s.Rate}
 y,e:=budgetInt(o.QuoteReserve);if e!=nil{return s,e}
 n,e:=budgetInt(o.TradeNotional);if e!=nil{return s,e}
 risk:=o.DeviationBPS;if o.VolatilityBPS>risk{risk=o.VolatilityBPS}
 target:=uint32(0)
 if o.ActivityOK&&locked&&o.DepegBPS<=50&&liquidityDepthOK(y,n){target=liquidityDepthCeiling(y,risk)}
 if target<=s.Rate{result.Rate=target;return result,nil}
 rung:=liquidityRates[idx+1];count:=uint32(1)
 if s.Pending==rung{count=s.Confirmations+1}
 if count==3{result.Rate=rung;return result,nil}
 result.Pending=rung;result.Confirmations=count;return result,nil
}

// Effective rechecks current pool liquidity and ownership. On stale or
// invalid input it returns zero; external price/approval gates still apply.
func(s LiquidityRiskReview) Effective(ordinal uint64,current LiquidityPoolSnapshot,input string)uint32{
 if !s.validRiskState()||s.Cursor==nil||ordinal<=s.Cursor.EndOrdinal||ordinal-s.Cursor.EndOrdinal>100{return 0}
 if _,e:=LiquiditySnapshotPin(current);e!=nil||current.Shares!=current.LockedShares{return 0}
 y,_:=budgetInt(current.QuoteReserve);n,e:=budgetInt(input);if e!=nil||!liquidityDepthOK(y,n){return 0}
 ceiling:=liquidityDepthCeiling(y,0);if ceiling<s.Rate{return ceiling};return s.Rate
}
