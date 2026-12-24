package monetary

import (
 "crypto/ed25519"
 "encoding/hex"
 "strings"
 "testing"
)

func TestRevenueReceiptCustodyAndReplay(t *testing.T){
 _,_,roster,keys,_,_,_,_:=releaseFixture(t)
 rp,e:=LiquidityRosterPin(roster);if e!=nil{t.Fatal(e)}
 p:=RevenuePolicy{RevenueReviewSchema,"fixture",strings.Repeat("a",64),rp,[]RevenueAsset{
  {"btc","bitcoin-fixture","native",strings.Repeat("1",40),8},
  {"eth","evm-fixture","native",strings.Repeat("2",40),18},
  {"usdc","evm-fixture","issuer-fixture",strings.Repeat("3",40),6},
 }}
 pin,e:=RevenuePolicyPin(p);if e!=nil{t.Fatal(e)};s,e:=NewRevenueState(p,pin);if e!=nil{t.Fatal(e)}
 before:=[]RevenueBalance{};for _,a:=range p.Assets{before=append(before,RevenueBalance{a.Denom,a.Custody,"0"})}
 r:=RevenueReceipt{pin,"usdc","evm-fixture","issuer-fixture",strings.Repeat("b",64),strings.Repeat("c",64),0,"100","3","97",1,10}
 sign:=func(r RevenueReceipt)[]LiquidityObservationSignature{t.Helper();raw,e:=RevenueReceiptBytes(r);if e!=nil{t.Fatal(e)};out:=[]LiquidityObservationSignature{};for _,k:=range roster.Keys[:2]{out=append(out,LiquidityObservationSignature{k,hex.EncodeToString(ed25519.Sign(keys[k],raw))})};return out}
 after:=append([]RevenueBalance{},before...);after[2].Held="97"
 sigs:=sign(r)
 for _,bad:=range []struct{b []RevenueBalance;s []LiquidityObservationSignature;at uint64}{
  {before,sigs,1},{after,sigs[:1],1},{after,[]LiquidityObservationSignature{sigs[0],sigs[0]},1},{after,sigs,11},
 }{got,e:=ReviewRevenueReceipt(p,pin,roster,s,r,bad.s,bad.at,before,bad.b);if e==nil||len(got.Entries)!=0{t.Fatal("bad receipt accepted")}}
 next,e:=ReviewRevenueReceipt(p,pin,roster,s,r,sigs,1,before,after);if e!=nil||len(next.Entries)!=1||len(s.Entries)!=0{t.Fatal(next,e)}
 // Same event, newly signed as another asset. Different denominations
 // and evidence do not create an additional source event.
 other:=r;other.Denom="eth";other.SourceAsset="native";other.EvidenceHash=strings.Repeat("d",64)
 both:=append([]RevenueBalance{},after...);both[1].Held="97"
 if _,e=ReviewRevenueReceipt(p,pin,roster,next,other,sign(other),2,after,both);e==nil{t.Fatal("cross-asset replay")}
 other.EventIndex=1
 final,e:=ReviewRevenueReceipt(p,pin,roster,next,other,sign(other),2,after,both);if e!=nil||len(final.Entries)!=2{t.Fatal(final,e)}
 if e=ValidateRevenueCustody(p,pin,final,both);e!=nil{t.Fatal(e)}
 wrong:=append([]RevenueBalance{},both...);wrong[2].Held="96";if ValidateRevenueCustody(p,pin,final,wrong)==nil{t.Fatal("underfunding")}
 wrong=append([]RevenueBalance{},both...);wrong[2].Custody=wrong[1].Custody;if ValidateRevenueCustody(p,pin,final,wrong)==nil{t.Fatal("custody alias")}
 bad:=r;bad.Net="98";if _,e=RevenueReceiptBytes(bad);e==nil{t.Fatal("net mismatch")}
 bad=r;bad.SourceAsset="unapproved";if _,e=ReviewRevenueReceipt(p,pin,roster,s,bad,sign(bad),1,before,after);e==nil{t.Fatal("unapproved asset")}
 bad=r;bad.TxHash=strings.Repeat("A",64);if _,e=RevenueReceiptBytes(bad);e==nil{t.Fatal("noncanonical event")}
}
