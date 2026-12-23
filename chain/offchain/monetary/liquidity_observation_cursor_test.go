package monetary

import (
 "bytes"
 "crypto/ed25519"
 "encoding/hex"
 "sort"
 "strings"
 "testing"
)

func TestLiquidityObservationCursor(t *testing.T){
 keys:=map[string]ed25519.PrivateKey{}
 roster:=LiquidityObservationRoster{Threshold:2}
 for i:=byte(1);i<=3;i++ {
  priv:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{i},32))
  pub:=hex.EncodeToString(priv.Public().(ed25519.PublicKey))
  keys[pub]=priv;roster.Keys=append(roster.Keys,pub)
 }
 sort.Strings(roster.Keys)
 pin,err:=LiquidityRosterPin(roster);if err!=nil{t.Fatal(err)}
 c:=LiquidityObservationContext{ChainID:"fixture",GenesisHash:strings.Repeat("a",64),
  PolicyHash:strings.Repeat("b",64),PoolID:"fixture-pool",BaseDenom:"uinpi",
  QuoteDenom:"ibc/testquote",SnapshotHash:strings.Repeat("c",64),RosterHash:pin,EndOrdinal:100}
 o:=LiquidityObservation{Context:c,EvidenceHash:strings.Repeat("d",64),QuoteReserve:"20000000000",TradeNotional:"1000000000"}
 sign:=func(o LiquidityObservation)[]LiquidityObservationSignature{
  raw,e:=liquidityObservationBytes(o);if e!=nil{t.Fatal(e)}
  var sigs []LiquidityObservationSignature
  for _,pub:=range roster.Keys[:2]{sigs=append(sigs,LiquidityObservationSignature{pub,hex.EncodeToString(ed25519.Sign(keys[pub],raw))})}
  return sigs
 }
 first,err:=AdvanceLiquidityObservation(nil,o,sign(o),roster,pin,c);if err!=nil{t.Fatal(err)}
 if _,err=AdvanceLiquidityObservation(&first,o,sign(o),roster,pin,c);err==nil{t.Fatal("replay")}
 for _,change:=range []func(*LiquidityObservationContext){
  func(c *LiquidityObservationContext){c.EndOrdinal=300},
  func(c *LiquidityObservationContext){c.PoolID="foreign"},
  func(c *LiquidityObservationContext){c.PolicyHash=strings.Repeat("e",64)},
 }{
  next:=c;next.EndOrdinal=200;change(&next)
  changed:=o;changed.Context=next
  if _,err=AdvanceLiquidityObservation(&first,changed,sign(changed),roster,pin,next);err==nil{t.Fatal("bad transition")}
 }
 next:=c;next.EndOrdinal=200;next.SnapshotHash=strings.Repeat("f",64)
 changed:=o;changed.Context=next
 got,err:=AdvanceLiquidityObservation(&first,changed,sign(changed),roster,pin,next)
 if err!=nil||got!=next{t.Fatal(got,err)}
 if _,err=AdvanceLiquidityObservation(nil,changed,sign(changed),roster,pin,next);err==nil{t.Fatal("initial gap")}
}
