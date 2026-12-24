package keeper

import (
 "crypto/ed25519"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "sort"
 "strings"
 "testing"

 sdkmath "cosmossdk.io/math"
 dbm "github.com/cosmos/cosmos-db"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
 m "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Isolated SDK multistore fixture, never an installed keeper or Msg.
// All quote balances below are synthetic, already funded before intake.
// No external chain proof, bridge mint, quote conversion or withdrawal.
const revHead="fixture/revenue/head/v1"
const revEvent="fixture/revenue/event/"
const revRow="fixture/revenue/row/"
type revState struct{
 PolicyHash string
 Count,LastOrdinal uint64
 Totals []m.RevenueBalance
}
type revRecord struct{
 Sequence,Ordinal uint64
 Receipt m.RevenueReceipt
 Signatures []m.LiquidityObservationSignature
 Entry m.RevenueEntry
}
func revRowKey(i uint64)[]byte{return []byte(fmt.Sprintf("%s%020d",revRow,i))}
func revBankKey(denom,account string)string{return "fixture/revenue-bank/"+denom+"/"+account}
func revRead(ctx sdk.Context,k Keeper,key []byte,out any)error{
 raw:=ctx.KVStore(k.key).Get(key)
 if len(raw)==0||len(raw)>65536{return fmt.Errorf("missing or oversized revenue record")}
 if e:=json.Unmarshal(raw,out);e!=nil{return e}
 encoded,e:=json.Marshal(out);if e!=nil||string(encoded)!=string(raw){return fmt.Errorf("noncanonical revenue record")};return nil
}
func revWrite(ctx sdk.Context,k Keeper,key []byte,v any)error{
 raw,e:=json.Marshal(v);if e!=nil{return e};ctx.KVStore(k.key).Set(key,raw);return nil
}
func revLoad(k Keeper,b fixtureBank,ctx sdk.Context,p m.RevenuePolicy,pin string)(revState,error){
 var s revState
 h,e:=m.RevenuePolicyPin(p)
 if e!=nil||h!=pin||ctx.ChainID()!=p.ChainID||p.ChainID!=k.config.ChainID{return s,fmt.Errorf("revenue policy or chain mismatch")}
 if e=revRead(ctx,k,[]byte(revHead),&s);e!=nil{return s,e}
 point,e:=k.VerifyBlockSettlement(ctx);if e!=nil{return s,e}
 if s.PolicyHash!=pin||len(s.Totals)!=len(p.Assets)||s.LastOrdinal>point.Ordinal||
 ((s.Count==0)!=(s.LastOrdinal==0)){return s,fmt.Errorf("revenue header mismatch")}
 for i,a:=range p.Assets{
  v:=s.Totals[i]
  n,e:=stagingInt(v.Held)
  if e!=nil||v.Denom!=a.Denom||v.Custody!=a.Custody||!n.Equal(b.read(ctx,revBankKey(a.Denom,a.Custody))){return s,fmt.Errorf("revenue custody mismatch")}
 }
 return s,nil
}
func revInit(k Keeper,b fixtureBank,ctx sdk.Context,p m.RevenuePolicy,pin string)error{
 c,write:=ctx.CacheContext()
 if c.KVStore(k.key).Has([]byte(revHead)){return fmt.Errorf("revenue already initialized")}
 point,e:=k.VerifyBlockSettlement(c);if e!=nil{return e};if point.Ordinal!=0{return fmt.Errorf("fixture requires fresh registry")}
 if _,e=m.NewRevenueState(p,pin);e!=nil{return e}
 s:=revState{PolicyHash:pin,Totals:[]m.RevenueBalance{}}
 for _,a:=range p.Assets{s.Totals=append(s.Totals,m.RevenueBalance{Denom:a.Denom,Custody:a.Custody,Held:"0"})}
 if e=revWrite(c,k,[]byte(revHead),s);e!=nil{return e}
 if _,e=revLoad(k,b,c,p,pin);e!=nil{return e};write();return nil
}
func revExecute(k Keeper,b fixtureBank,ctx sdk.Context,p m.RevenuePolicy,pin string,roster m.LiquidityObservationRoster,r m.RevenueReceipt,sigs []m.LiquidityObservationSignature,fault string)(revState,error){
 c,write:=ctx.CacheContext()
 s,e:=revLoad(k,b,c,p,pin);if e!=nil{return s,e}
 point,e:=k.VerifyBlockSettlement(c);if e!=nil{return s,e}
 if point.Ordinal==0||point.Ordinal<s.LastOrdinal||s.Count==^uint64(0){return s,fmt.Errorf("revenue ordinal or count")}
 entry,e:=m.VerifyRevenueReceiptAuthorization(p,pin,roster,r,sigs,point.Ordinal);if e!=nil{return s,e}
 store:=c.KVStore(k.key)
 eventKey:=[]byte(revEvent+entry.EventID)
 if store.Has(eventKey){return s,fmt.Errorf("source event already booked")}
 seq:=s.Count+1
 if store.Has(revRowKey(seq)){return s,fmt.Errorf("revenue sequence already occupied")}
 idx:=-1
 for i,a:=range p.Assets{if a.Denom==entry.Denom{idx=i}}
 if idx<0{return s,fmt.Errorf("unknown revenue asset")}
 n,e:=stagingInt(entry.Net);if e!=nil{return s,e}
 a:=p.Assets[idx]
 sourceKey:=revBankKey(a.Denom,"fixture-source")
 destKey:=revBankKey(a.Denom,a.Custody)
 source:=b.read(c,sourceKey);held:=b.read(c,destKey)
 if source.LT(n){return s,fmt.Errorf("fixture source insufficient")}
 credit,e:=held.SafeAdd(n);if e!=nil{return s,e}
 // Synthetic transfer of existing quote units, not minting.
 b.write(c,sourceKey,source.Sub(n))
 if fault=="debit-error"{return s,fmt.Errorf("injected post-debit failure")}
 if fault!="missing-credit"{b.write(c,destKey,credit)}
 if fault=="other-asset"{
  for _,other:=range p.Assets{if other.Denom!=a.Denom{key:=revBankKey(other.Denom,other.Custody);b.write(c,key,b.read(c,key).AddRaw(1));break}}
 }
 if !b.read(c,sourceKey).Equal(source.Sub(n)){return s,fmt.Errorf("revenue source delta")}
 next:=s;next.Totals=append([]m.RevenueBalance{},s.Totals...)
 next.Count=seq;next.LastOrdinal=point.Ordinal;next.Totals[idx].Held=credit.String()
 rec:=revRecord{seq,point.Ordinal,r,sigs,entry}
 if e=revWrite(c,k,revRowKey(seq),rec);e!=nil{return s,e}
 if e=revWrite(c,k,eventKey,seq);e!=nil{return s,e}
 if e=revWrite(c,k,[]byte(revHead),next);e!=nil{return s,e}
 if _,e=revLoad(k,b,c,p,pin);e!=nil{return s,e}
 if fault=="journal-error"{return s,fmt.Errorf("injected journal failure")}
 write();return next,nil
}
// Bounded diagnostic, not part of admission. Check every declared row,
// event pointer, signature, ordering and per-asset cumulative balance.
// Does not authenticate a coherently replaced database or detect every
// orphan key beyond the declared journal count.
func revAudit(k Keeper,b fixtureBank,ctx sdk.Context,p m.RevenuePolicy,pin string,roster m.LiquidityObservationRoster,max uint64)error{
 s,e:=revLoad(k,b,ctx,p,pin);if e!=nil{return e}
 if max>10000||s.Count>max{return fmt.Errorf("incomplete revenue audit")}
 totals:=map[string]sdkmath.Int{}
 for _,a:=range p.Assets{totals[a.Denom]=sdkmath.ZeroInt()}
 var last uint64
 seen:=map[string]bool{}
 for i:=uint64(1);i<=s.Count;i++{
  var row revRecord
  if e=revRead(ctx,k,revRowKey(i),&row);e!=nil{return e}
  if row.Sequence!=i||row.Ordinal<last||row.Ordinal>s.LastOrdinal{return fmt.Errorf("revenue journal ordering")}
  entry,e:=m.VerifyRevenueReceiptAuthorization(p,pin,roster,row.Receipt,row.Signatures,row.Ordinal)
  if e!=nil||entry!=row.Entry||seen[entry.EventID]{return fmt.Errorf("revenue journal authorization")}
  var seq uint64
  if e=revRead(ctx,k,[]byte(revEvent+entry.EventID),&seq);e!=nil||seq!=i{return fmt.Errorf("revenue event pointer")}
  seen[entry.EventID]=true
  n,e:=stagingInt(entry.Net);if e!=nil{return e}
  totals[entry.Denom],e=totals[entry.Denom].SafeAdd(n);if e!=nil{return e}
  last=row.Ordinal
 }
 if last!=s.LastOrdinal{return fmt.Errorf("revenue journal height")}
 for _,v:=range s.Totals{if totals[v.Denom].String()!=v.Held{return fmt.Errorf("revenue journal sum")}}
 return nil
}
func TestRevenueIndexSDKFixtureRecovery(t *testing.T){
 dir:=t.TempDir();db,e:=dbm.NewGoLevelDB("revenue-index",dir,nil);require.NoError(t,e)
 k,b,ctx,ms:=open(t,db,false)
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 roster:=m.LiquidityObservationRoster{Threshold:2};keys:=map[string]ed25519.PrivateKey{}
 for i:=byte(1);i<=3;i++{
  seed:=make([]byte,32);seed[0]=i;key:=ed25519.NewKeyFromSeed(seed);pub:=hex.EncodeToString(key.Public().(ed25519.PublicKey));keys[pub]=key;roster.Keys=append(roster.Keys,pub)
 }
 sort.Strings(roster.Keys);rp,e:=m.LiquidityRosterPin(roster);require.NoError(t,e)
 p:=m.RevenuePolicy{Schema:m.RevenueReviewSchema,ChainID:k.config.ChainID,GenesisHash:strings.Repeat("a",64),RosterHash:rp,Assets:[]m.RevenueAsset{
  {Denom:"btc",SourceNetwork:"bitcoin-fixture",SourceAsset:"native",Custody:strings.Repeat("1",40),Decimals:8},
  {Denom:"eth",SourceNetwork:"evm-fixture",SourceAsset:"native",Custody:strings.Repeat("2",40),Decimals:18},
  {Denom:"usdc",SourceNetwork:"evm-fixture",SourceAsset:"issuer-fixture",Custody:strings.Repeat("3",40),Decimals:6},
 }}
 pin,e:=m.RevenuePolicyPin(p);require.NoError(t,e)
 for _,a:=range p.Assets{b.write(ctx,revBankKey(a.Denom,"fixture-source"),sdkmath.NewInt(1000))}
 require.NoError(t,revInit(k,b,ctx,p,pin));require.Error(t,revInit(k,b,ctx,p,pin))
 ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
 r:=m.RevenueReceipt{PolicyHash:pin,Denom:"usdc",SourceNetwork:"evm-fixture",SourceAsset:"issuer-fixture",TxHash:strings.Repeat("b",64),EvidenceHash:strings.Repeat("c",64),EventIndex:0,Gross:"100",Costs:"3",Net:"97",ValidFrom:1,Deadline:10}
 sign:=func(r m.RevenueReceipt)[]m.LiquidityObservationSignature{
  raw,e:=m.RevenueReceiptBytes(r);require.NoError(t,e)
  out:=[]m.LiquidityObservationSignature{};for _,key:=range roster.Keys[:2]{out=append(out,m.LiquidityObservationSignature{PublicKey:key,Signature:hex.EncodeToString(ed25519.Sign(keys[key],raw))})};return out
 }
 before,e:=revLoad(k,b,ctx,p,pin);require.NoError(t,e)
 for _,fault:=range []string{"debit-error","missing-credit","other-asset","journal-error"}{
  _,e=revExecute(k,b,ctx,p,pin,roster,r,sign(r),fault);require.Error(t,e)
  same,e:=revLoad(k,b,ctx,p,pin);require.NoError(t,e);require.Equal(t,before,same)
  for _,a:=range p.Assets{require.Equal(t,sdkmath.NewInt(1000),b.read(ctx,revBankKey(a.Denom,"fixture-source")))}
  id,e:=m.RevenueEventID(r);require.NoError(t,e)
  require.False(t,ctx.KVStore(k.key).Has([]byte(revEvent+id)));require.False(t,ctx.KVStore(k.key).Has(revRowKey(1)))
 }
 _,e=revExecute(k,b,ctx,p,pin,roster,r,sign(r)[:1],"");require.Error(t,e)
 first,e:=revExecute(k,b,ctx,p,pin,roster,r,sign(r),"");require.NoError(t,e);require.Equal(t,uint64(1),first.Count)
 require.Equal(t,"97",first.Totals[2].Held);require.NoError(t,revAudit(k,b,ctx,p,pin,roster,1))
 cross:=r;cross.Denom="eth";cross.SourceAsset="native";cross.EvidenceHash=strings.Repeat("d",64)
 _,e=revExecute(k,b,ctx,p,pin,roster,cross,sign(cross),"");require.ErrorContains(t,e,"already booked")
 id:=ms.Commit();require.NoError(t,db.Close())
 db,e=dbm.NewGoLevelDB("revenue-index",dir,nil);require.NoError(t,e);defer db.Close()
 k,b,ctx,ms=open(t,db,false);require.Equal(t,id,ms.LastCommitID());ctx=ctx.WithBlockHeight(2)
 restored,e:=revLoad(k,b,ctx,p,pin);require.NoError(t,e);require.Equal(t,first,restored)
 _,e=revExecute(k,b,ctx,p,pin,roster,cross,sign(cross),"");require.ErrorContains(t,e,"already booked")
 cache,_:=ctx.CacheContext();event,e:=m.RevenueEventID(r);require.NoError(t,e)
 cache.KVStore(k.key).Delete([]byte(revEvent+event));require.Error(t,revAudit(k,b,cache,p,pin,roster,1))
 cache,_=ctx.CacheContext();b.write(cache,revBankKey("usdc",p.Assets[2].Custody),sdkmath.NewInt(96));require.Error(t,revAudit(k,b,cache,p,pin,roster,1))
 ctx=ctx.WithBlockHeight(3);require.NoError(t,k.MigrateV1ToV2(ctx,3));require.NoError(t,k.EmitBlock(ctx))
 cross.EventIndex=1
 final,e:=revExecute(k,b,ctx,p,pin,roster,cross,sign(cross),"");require.NoError(t,e)
 require.Equal(t,uint64(2),final.Count);require.Equal(t,"97",final.Totals[1].Held);require.Equal(t,"97",final.Totals[2].Held)
 require.Error(t,revAudit(k,b,ctx,p,pin,roster,1));require.NoError(t,revAudit(k,b,ctx,p,pin,roster,2))
}
