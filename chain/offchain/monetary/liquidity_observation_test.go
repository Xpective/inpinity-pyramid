package monetary

import (
    "bytes"
    "crypto/ed25519"
    "encoding/hex"
    "sort"
    "strings"
    "testing"
)

func TestLiquidityObservationSignatures(t *testing.T) {
    keys:=map[string]ed25519.PrivateKey{}
    roster:=LiquidityObservationRoster{Threshold:2}
    for i:=byte(1);i<=3;i++ {
        priv:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{i},ed25519.SeedSize))
        pub:=hex.EncodeToString(priv.Public().(ed25519.PublicKey))
        keys[pub]=priv
        roster.Keys=append(roster.Keys,pub)
    }
    sort.Strings(roster.Keys)
    pin,err:=LiquidityRosterPin(roster)
    if err!=nil {t.Fatal(err)}
    ctx:=LiquidityObservationContext{
        ChainID:"offline-review-1",GenesisHash:strings.Repeat("a",64),
        PolicyHash:strings.Repeat("b",64),PoolID:"inpi-usdc",
        BaseDenom:"uinpi",QuoteDenom:"ibc/testquote",
        SnapshotHash:strings.Repeat("c",64),RosterHash:pin,EndOrdinal:100,
    }
    o:=LiquidityObservation{Context:ctx,EvidenceHash:strings.Repeat("d",64),
        QuoteReserve:"20000000000",TradeNotional:"1000000000",
        DeviationBPS:10,VolatilityBPS:20,ActivityOK:true,OwnershipOK:true}
    raw,err:=liquidityObservationBytes(o)
    if err!=nil {t.Fatal(err)}
    sigs:=[]LiquidityObservationSignature{}
    for _,pub:=range roster.Keys[:2] {
        sigs=append(sigs,LiquidityObservationSignature{pub,hex.EncodeToString(ed25519.Sign(keys[pub],raw))})
    }
    verify:=func(v LiquidityObservation,s []LiquidityObservationSignature,r LiquidityObservationRoster,p string,c LiquidityObservationContext)error{
        return VerifyLiquidityObservation(v,s,r,p,c)
    }
    if err=verify(o,sigs,roster,pin,ctx);err!=nil {t.Fatal(err)}
    for _,f:=range []func(*LiquidityObservation){
        func(v *LiquidityObservation){v.QuoteReserve="20000000001"},
        func(v *LiquidityObservation){v.TradeNotional="0"},
        func(v *LiquidityObservation){v.DepegBPS=51},
        func(v *LiquidityObservation){v.ActivityOK=false},
        func(v *LiquidityObservation){v.OwnershipOK=false},
        func(v *LiquidityObservation){v.EvidenceHash=strings.Repeat("e",64)},
        func(v *LiquidityObservation){v.Context.SnapshotHash=strings.Repeat("f",64)},
        func(v *LiquidityObservation){v.Context.RosterHash=strings.Repeat("f",64)},
        func(v *LiquidityObservation){v.Context.PoolID="other"},
        func(v *LiquidityObservation){v.Context.EndOrdinal=200},
        func(v *LiquidityObservation){v.Context.PolicyHash=strings.Repeat("f",64)},
        func(v *LiquidityObservation){v.Context.ChainID="other"},
        func(v *LiquidityObservation){v.Context.GenesisHash=strings.Repeat("f",64)},
        func(v *LiquidityObservation){v.Context.QuoteDenom="ibc/other"},
    } {
        changed:=o;f(&changed)
        if verify(changed,sigs,roster,pin,changed.Context)==nil {t.Fatal("altered signed body accepted")}
    }
    next:=ctx;next.EndOrdinal=200
    if verify(o,sigs,roster,pin,next)==nil {t.Fatal("old window accepted for next window")}
    if verify(o,sigs[:1],roster,pin,ctx)==nil {t.Fatal("subquorum accepted")}
    if verify(o,[]LiquidityObservationSignature{sigs[0],sigs[0]},roster,pin,ctx)==nil {t.Fatal("duplicate accepted")}
    if verify(o,sigs,roster,strings.Repeat("0",64),ctx)==nil {t.Fatal("wrong pin accepted")}
    altered:=roster;altered.Threshold=1
    if _,err=LiquidityRosterPin(altered);err==nil {t.Fatal("weak quorum accepted")}
    wrong:=append([]LiquidityObservationSignature(nil),sigs...)
    wrong[0].Signature=strings.Repeat("0",128)
    if verify(o,wrong,roster,pin,ctx)==nil {t.Fatal("bad signature accepted")}
}

func TestLiquidityObservationUint256Boundary(t *testing.T){
 c:=LiquidityObservationContext{ChainID:"fixture",GenesisHash:strings.Repeat("a",64),PolicyHash:strings.Repeat("b",64),
 PoolID:"pool",BaseDenom:"uinpi",QuoteDenom:"quote",SnapshotHash:strings.Repeat("c",64),RosterHash:strings.Repeat("d",64),EndOrdinal:100}
 o:=LiquidityObservation{Context:c,EvidenceHash:strings.Repeat("e",64),QuoteReserve:"1",TradeNotional:"1"}
 const maximum="115792089237316195423570985008687907853269984665640564039457584007913129639935"
 const overflow="115792089237316195423570985008687907853269984665640564039457584007913129639936"
 o.TradeNotional=maximum
 if _,e:=liquidityObservationBytes(o);e!=nil{t.Fatal(e)}
 for _,x:=range []string{overflow,strings.Repeat("9",78),"01","-1"}{
  changed:=o;changed.TradeNotional=x
  if _,e:=liquidityObservationBytes(changed);e==nil{t.Fatal("invalid notional",x)}
  changed=o;changed.QuoteReserve=x
  if _,e:=liquidityObservationBytes(changed);e==nil{t.Fatal("invalid reserve",x)}
 }
}
