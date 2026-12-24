package monetary

import (
 "bytes"
 "crypto/ed25519"
 "encoding/hex"
 "strings"
 "testing"
)

func TestLiquidityOrderReview(t *testing.T){
 private:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{9},32))
 key:=hex.EncodeToString(private.Public().(ed25519.PublicKey))
 id:=LiquidityOrderIdentity{"fixture",strings.Repeat("a",64),strings.Repeat("b",64),"fixture-pool","nativefixture","liquidityquote","owner"}
 o:=LiquidityOrder{Identity:id,Nonce:1,ValidFrom:14000,Deadline:14010,Input:"1000000000",MinimumOutput:"1",MaxRate:3141,AllowNormalFallback:true}
 sign:=func(o LiquidityOrder)string{
  raw,e:=LiquidityOrderBytes(o);if e!=nil{t.Fatal(e)}
  return hex.EncodeToString(ed25519.Sign(private,raw))
 }
 sig:=sign(o)
 receipt,next,e:=VerifyLiquidityOrder(o,sig,key,id,1,14000)
 if e!=nil||len(receipt)!=64||next!=2{t.Fatal(receipt,next,e)}
 for _,mutate:=range []func(*LiquidityOrder){
  func(o *LiquidityOrder){o.Identity.Owner="other"},
  func(o *LiquidityOrder){o.Identity.ChainID="other"},
  func(o *LiquidityOrder){o.Identity.GenesisHash=strings.Repeat("c",64)},
  func(o *LiquidityOrder){o.Identity.PolicyHash=strings.Repeat("c",64)},
  func(o *LiquidityOrder){o.Identity.PoolID="other"},
  func(o *LiquidityOrder){o.Identity.QuoteDenom="other"},
  func(o *LiquidityOrder){o.Input="1000000001"},
  func(o *LiquidityOrder){o.MinimumOutput="2"},
  func(o *LiquidityOrder){o.Nonce=2},
  func(o *LiquidityOrder){o.ValidFrom=13999},
  func(o *LiquidityOrder){o.Deadline=14011},
  func(o *LiquidityOrder){o.MaxRate=10000},
  func(o *LiquidityOrder){o.AllowNormalFallback=false},
 }{
  changed:=o;mutate(&changed)
  if _,_,e=VerifyLiquidityOrder(changed,sig,key,changed.Identity,changed.Nonce,14000);e==nil{t.Fatal("modified order accepted")}
 }
 for _,n:=range []uint64{13999,14011}{
  if _,_,e=VerifyLiquidityOrder(o,sig,key,id,1,n);e==nil{t.Fatal("invalid deadline")}
 }
 if _,_,e=VerifyLiquidityOrder(o,sig,key,id,2,14000);e==nil{t.Fatal("replay")}
 if _,_,e=VerifyLiquidityOrder(o,sig,strings.Repeat("0",64),id,1,14000);e==nil{t.Fatal("wrong owner key")}
 p:=LiquidityBudgetPolicy{"6480000000000000000000","6480000000000000000000"}
 s:=NewLiquidityBudget()
 for n:=uint64(1);n<=14000;n++{s,e=s.Fund(p,n,"450000000000000000");if e!=nil{t.Fatal(e)}}
 pool:=LiquidityPoolSnapshot{"40000000000000000000000000","20000000000","100000","100000"}
 c:=LiquidityObservationContext{ChainID:id.ChainID,GenesisHash:id.GenesisHash,PolicyHash:id.PolicyHash,PoolID:id.PoolID,BaseDenom:id.BaseDenom,QuoteDenom:id.QuoteDenom,EndOrdinal:13900}
 risk:=LiquidityRiskReview{Cursor:&c,Rate:3141}
 b,got,n,e:=ReviewAuthorizedLiquidityBuy(o,sig,key,id,1,14000,p,s,pool,risk,true)
 if e!=nil||got!=receipt||n!=2||b.Rate!=3141||b.VaultOutput!="5683336394010047066735"{t.Fatal(b,got,n,e)}
 normal,_,_,e:=ReviewAuthorizedLiquidityBuy(o,sig,key,id,1,14000,p,s,pool,risk,false)
 if e!=nil||normal.Rate!=0||normal.Output!=b.Output||normal.Budget!=s{t.Fatal(normal,e)}
 strict:=o;strict.AllowNormalFallback=false
 if _,_,n,e=ReviewAuthorizedLiquidityBuy(strict,sign(strict),key,id,1,14000,p,s,pool,risk,false);e==nil||n!=1{t.Fatal("unauthorized fallback or nonce change")}
 tooHigh:=o;tooHigh.MinimumOutput=pool.BaseReserve
 if _,_,n,e=ReviewAuthorizedLiquidityBuy(tooHigh,sign(tooHigh),key,id,1,14000,p,s,pool,risk,true);e==nil||n!=1{t.Fatal("slippage or nonce change")}
 // The protected wrapper shares the same budget, signed order and nonce.
 governance:=id;governance.Owner="governance"
 circuit:=LiquidityCircuit{Identity:governance}
 view:=LiquidityProtectionView{true,true,true,true,true}
 call:=func(order LiquidityOrder,ctr LiquidityCircuit,v LiquidityProtectionView,gov LiquidityOrderIdentity)(LiquidityBuyReview,string,uint64,error){
  return ReviewProtectedAuthorizedLiquidityBuy(order,sign(order),key,id,1,14000,p,s,pool,risk,ctr,gov,pool.Shares,pool.LockedShares,v)
 }
 protected,proof,nonce,e:=call(o,circuit,view,governance)
 if e!=nil||protected!=b||proof!=receipt||nonce!=2{t.Fatal("protected parity",protected,e)}
 paused,e:=circuit.Trip(governance,13901,true);if e!=nil{t.Fatal(e)}
 fallback,_,nonce,e:=call(o,paused,view,governance)
 if e!=nil||fallback!=normal||fallback.Budget!=s||nonce!=2{t.Fatal("paused fallback",fallback,e)}
 if _,_,nonce,e=call(strict,paused,view,governance);e==nil||nonce!=1{t.Fatal("paused strict order")}
 // A consistent public LP pool is valid, but cannot draw the hybrid vault.
 public:=pool;public.LockedShares="99999"
 fallback,_,nonce,e=ReviewProtectedAuthorizedLiquidityBuy(o,sig,key,id,1,14000,p,s,public,risk,circuit,governance,public.Shares,public.LockedShares,view)
 if e!=nil||fallback!=normal||fallback.Budget!=s||nonce!=2{t.Fatal("public LP fallback",fallback,e)}
 if _,_,nonce,e=ReviewProtectedAuthorizedLiquidityBuy(strict,sign(strict),key,id,1,14000,p,s,public,risk,circuit,governance,public.Shares,public.LockedShares,view);e==nil||nonce!=1{t.Fatal("public LP strict order")}
 view.EnforcedProtocolLock=false
 fallback,_,nonce,e=call(o,circuit,view,governance)
 if e!=nil||fallback!=normal||nonce!=2{t.Fatal("unproved lock",fallback,e)}
 foreign:=governance;foreign.PoolID="foreign"
 if _,_,nonce,e=call(o,circuit,view,foreign);e==nil||nonce!=1{t.Fatal("foreign circuit")}
 c.PoolID="foreign"
 if _,_,_,e=ReviewAuthorizedLiquidityBuy(o,sig,key,id,1,14000,p,s,pool,risk,true);e==nil{t.Fatal("foreign risk")}
}
