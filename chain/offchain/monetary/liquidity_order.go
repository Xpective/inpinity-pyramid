package monetary

import (
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
)

const liquidityOrderDomain = "inpinity.liquidity.order.review.v1\x00"

// Detached order for the isolated laboratory only. The independently
// configured owner/key mapping is NOT Cosmos SDK account authentication.
type LiquidityOrderIdentity struct {
 ChainID, GenesisHash, PolicyHash, PoolID, BaseDenom, QuoteDenom, Owner string
}
type LiquidityOrder struct {
 Identity LiquidityOrderIdentity
 Nonce, ValidFrom, Deadline uint64
 Input, MinimumOutput string
 MaxRate uint32
 AllowNormalFallback bool
}

func LiquidityOrderBytes(o LiquidityOrder)([]byte,error){
 id:=o.Identity
 if !liquidityID.MatchString(id.ChainID)||!liquidityID.MatchString(id.PoolID)||
 !liquidityID.MatchString(id.BaseDenom)||!liquidityID.MatchString(id.QuoteDenom)||
 id.BaseDenom==id.QuoteDenom||!liquidityHash.MatchString(id.GenesisHash)||
 !liquidityHash.MatchString(id.PolicyHash)||!liquidityID.MatchString(id.Owner)||
 o.Nonce==0||o.Nonce==^uint64(0)||o.ValidFrom==0||o.Deadline<o.ValidFrom||
 o.Deadline-o.ValidFrom>100||riskRateIndex(o.MaxRate)<0{return nil,fmt.Errorf("order identity or limits")}
 for _,raw:=range []string{o.Input,o.MinimumOutput}{
  n,err:=budgetInt(raw);if err!=nil||n.Sign()==0{return nil,fmt.Errorf("order amount")}
 }
 return liquidityBytes(liquidityOrderDomain,o)
}

// VerifyLiquidityOrder returns the receipt ID and next nonce only after
// checking the exact expected identity and independently registered key.
// Persist the nonce atomically with settlement; do not consume it on error.
func VerifyLiquidityOrder(o LiquidityOrder,signature,registeredKey string,
 expected LiquidityOrderIdentity,nextNonce,ordinal uint64)(string,uint64,error){
 raw,err:=LiquidityOrderBytes(o);if err!=nil{return "",nextNonce,err}
 if o.Identity!=expected||o.Nonce!=nextNonce||ordinal<o.ValidFrom||ordinal>o.Deadline||
 !liquidityHash.MatchString(registeredKey){return "",nextNonce,fmt.Errorf("order authorization context")}
 key,_:=hex.DecodeString(registeredKey)
 sig,err:=hex.DecodeString(signature)
 if err!=nil||len(sig)!=ed25519.SignatureSize||hex.EncodeToString(sig)!=signature||
 !ed25519.Verify(ed25519.PublicKey(key),raw,sig){return "",nextNonce,fmt.Errorf("order signature")}
 hash:=sha256.Sum256(raw)
 return hex.EncodeToString(hash[:]),nextNonce+1,nil
}

// ReviewAuthorizedLiquidityBuy binds the verified order constraints to
// existing integer settlement. An external caller still owns nonce state,
// route selection, evidence verification and actual bank transfers.
func ReviewAuthorizedLiquidityBuy(o LiquidityOrder,signature,registeredKey string,
 expected LiquidityOrderIdentity,nextNonce,ordinal uint64,p LiquidityBudgetPolicy,
 s LiquidityBudgetState,snapshot LiquidityPoolSnapshot,risk LiquidityRiskReview,
 approved bool)(LiquidityBuyReview,string,uint64,error){
 var empty LiquidityBuyReview
 id,next,err:=VerifyLiquidityOrder(o,signature,registeredKey,expected,nextNonce,ordinal)
 if err!=nil{return empty,"",nextNonce,err}
 if _,err=LiquiditySnapshotPin(snapshot);err!=nil{return empty,"",nextNonce,err}
 rate:=uint32(0)
 if approved&&risk.Cursor!=nil{
  c:=risk.Cursor
  if c.ChainID!=expected.ChainID||c.GenesisHash!=expected.GenesisHash||
   c.PolicyHash!=expected.PolicyHash||c.PoolID!=expected.PoolID||
   c.BaseDenom!=expected.BaseDenom||c.QuoteDenom!=expected.QuoteDenom{
   return empty,"",nextNonce,fmt.Errorf("order risk route mismatch")
  }
  rate=risk.Effective(ordinal,snapshot,o.Input)
 }
 if rate>o.MaxRate{rate=o.MaxRate}
 b,err:=ReviewLiquidityBuy(p,s,ordinal,snapshot.BaseReserve,snapshot.QuoteReserve,o.Input,o.MinimumOutput,rate,approved)
 if err!=nil{return empty,"",nextNonce,err}
 if o.MaxRate!=0&&b.Rate==0&&!o.AllowNormalFallback{return empty,"",nextNonce,fmt.Errorf("normal fallback not authorized")}
 return b,id,next,nil
}

// ReviewProtectedAuthorizedLiquidityBuy is the opt-in stronger review
// boundary. The circuit identity belongs to independently configured
// governance, not the trader. It leaves the signed order unchanged and
// delegates nonce/slippage/settlement to the existing order reviewer.
// No new budget, mint, or public Msg; host must persist circuit and order
// state atomically and authenticate current evidence and custody.
func ReviewProtectedAuthorizedLiquidityBuy(o LiquidityOrder,signature,registeredKey string,
 expected LiquidityOrderIdentity,nextNonce,ordinal uint64,p LiquidityBudgetPolicy,
 s LiquidityBudgetState,snapshot LiquidityPoolSnapshot,risk LiquidityRiskReview,
 circuit LiquidityCircuit,governance LiquidityOrderIdentity,lpSupply,lpCustody string,
 view LiquidityProtectionView)(LiquidityBuyReview,string,uint64,error){
 route:=governance;route.Owner=expected.Owner
 if route!=expected||!circuit.valid(governance){return LiquidityBuyReview{},"",nextNonce,fmt.Errorf("circuit identity mismatch")}
 rate:=circuit.ProtectedRate(governance,ordinal,risk,snapshot,o.Input,lpSupply,lpCustody,view)
 // A stopped protected route can only proceed as an explicitly allowed
 // normal swap. The original signed max rate remains an upper limit.
 if rate==0{return ReviewAuthorizedLiquidityBuy(o,signature,registeredKey,expected,nextNonce,ordinal,p,s,snapshot,LiquidityRiskReview{},false)}
 // Only tighten the reviewed rate. Reset pending fields in this temporary
 // value so an earlier higher rung cannot bypass the additional ceiling.
 safe:=risk
 if rate<safe.Rate{safe.Rate=rate;safe.Pending=0;safe.Confirmations=0}
 return ReviewAuthorizedLiquidityBuy(o,signature,registeredKey,expected,nextNonce,ordinal,p,s,snapshot,safe,true)
}
