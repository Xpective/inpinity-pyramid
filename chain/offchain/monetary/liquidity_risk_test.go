package monetary

import(
 "bytes"
 "crypto/ed25519"
 "encoding/hex"
 "sort"
 "strings"
 "testing"
)

func TestLiquidityRiskReview(t *testing.T){
 keys:=map[string]ed25519.PrivateKey{}
 roster:=LiquidityObservationRoster{Threshold:2}
 for i:=byte(1);i<=3;i++{
  priv:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{i},32))
  pub:=hex.EncodeToString(priv.Public().(ed25519.PublicKey))
  keys[pub]=priv;roster.Keys=append(roster.Keys,pub)
 }
 sort.Strings(roster.Keys)
 pin,e:=LiquidityRosterPin(roster);if e!=nil{t.Fatal(e)}
 pool:=LiquidityPoolSnapshot{"500000000000000000000000000","250000000000","100000","100000"}
 snapshot,e:=LiquiditySnapshotPin(pool);if e!=nil{t.Fatal(e)}
 c:=LiquidityObservationContext{ChainID:"fixture",GenesisHash:strings.Repeat("a",64),
 PolicyHash:strings.Repeat("b",64),PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"ibc/testquote",
 SnapshotHash:snapshot,RosterHash:pin}
 sign:=func(o LiquidityObservation)[]LiquidityObservationSignature{
  raw,e:=liquidityObservationBytes(o);if e!=nil{t.Fatal(e)}
  var sigs []LiquidityObservationSignature
  for _,pub:=range roster.Keys[:2]{sigs=append(sigs,LiquidityObservationSignature{pub,hex.EncodeToString(ed25519.Sign(keys[pub],raw))})};return sigs
 }
 s:=LiquidityRiskReview{}
 var o LiquidityObservation
 for i:=uint32(1);i<=12;i++{
  c.EndOrdinal=uint64(i)*100
  o=LiquidityObservation{Context:c,EvidenceHash:strings.Repeat("d",64),QuoteReserve:pool.QuoteReserve,TradeNotional:"1000000000",ActivityOK:true,OwnershipOK:true}
  s,e=s.Admit(o,sign(o),roster,pin,c,pool);if e!=nil{t.Fatal(e)}
  if s.Rate!=liquidityRates[i/3]{t.Fatal(i,s)}
 }
 if s.Effective(1201,pool,"1000000000")!=31410||s.Effective(1301,pool,"1000000000")!=0{t.Fatal("expiry")}
 if s.Effective(1201,pool,"1000000000000")!=0{t.Fatal("depth")}
 shallow:=pool;shallow.QuoteReserve="20000000000"
 if s.Effective(1201,shallow,"1000000000")!=3141{t.Fatal("route ceiling")}
 public:=pool;public.LockedShares="99999"
 if s.Effective(1201,public,"1000000000")!=0{t.Fatal("ownership")}
 if _,e=s.Admit(o,sign(o),roster,pin,c,pool);e==nil{t.Fatal("replay")}
 c.EndOrdinal=1300;o.Context=c;o.DepegBPS=51
 if _,e=s.Admit(o,sign(o),roster,pin,c,shallow);e==nil{t.Fatal("snapshot substitution")}
 s,e=s.Admit(o,sign(o),roster,pin,c,pool)
 if e!=nil||s.Rate!=0||s.Confirmations!=0{t.Fatal("depeg fallback",s,e)}
}

func TestMalformedRiskRecoveryFailsClosed(t *testing.T){
 pool:=LiquidityPoolSnapshot{"500000000000000000000000000","250000000000","100000","100000"}
 c:=LiquidityObservationContext{EndOrdinal:1200}
 good:=LiquidityRiskReview{Cursor:&c,Rate:10000}
 if good.Effective(1201,pool,"1000000000")!=10000{t.Fatal("valid controller")}
 for _,bad:=range []LiquidityRiskReview{
  {Cursor:&c,Rate:10000,Pending:31410,Confirmations:1},
  {Cursor:&c,Rate:10000,Pending:16180,Confirmations:3},
  {Cursor:&c,Rate:10000,Pending:16180},
  {Cursor:&c,Rate:31410,Pending:31410,Confirmations:1},
  {Cursor:&c,Rate:99},{Rate:10000},
  {Cursor:&LiquidityObservationContext{EndOrdinal:1199},Rate:10000},
 }{if bad.Effective(1201,pool,"1000000000")!=0{t.Fatal("unsafe recovered rate",bad)}}
}
