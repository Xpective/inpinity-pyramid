package keeper

import (
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "sort"
 "strings"
 "testing"

 sdkmath "cosmossdk.io/math"
 dbm "github.com/cosmos/cosmos-db"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Isolated SDK multistore fixture, NOT an installed custody keeper.
// Only the test bank can make these transfers; no live account creation,
// production route, actual quote authentication or arbitrary destination.
const stagingReviewKey = "fixture/genesis-staging/v1"
const stagingMatching = "inpinity_genesis_matching"
const stagingRestricted = "inpinity_genesis_restricted"
const stagingTarget = "fixture_genesis_staging"

type stagingReceipt struct {
 ReceiptHash, OrderHash, Units string
 Nonce, Ordinal uint64
}
type stagingRecord struct {
 State monetary.GenesisReleaseState
 Receipts []stagingReceipt
}
type stagingFixtureBank struct {
 fixtureBank
 fault string
}
func (b stagingFixtureBank) SendCoinsFromModuleToModule(c context.Context, from,to string, coins sdk.Coins)error{
 if from!=stagingMatching||to!=stagingTarget||len(coins)!=1||coins[0].Denom!="uinpi"||!coins[0].Amount.IsPositive(){return fmt.Errorf("fixture transfer route")}
 n:=coins[0].Amount
 v:=b.read(c,bankKey(from))
 if v.LT(n){return fmt.Errorf("fixture reserve insufficient")}
 b.write(c,bankKey(from),v.Sub(n))
 if b.fault=="debit-error"{return fmt.Errorf("injected post-debit failure")}
 if b.fault!="missing-credit"{b.write(c,bankKey(to),b.read(c,bankKey(to)).Add(n))}
 if b.fault=="restricted"{b.write(c,bankKey(stagingRestricted),b.read(c,bankKey(stagingRestricted)).SubRaw(1))}
 return nil
}
func stagingAddress(name string)string{return hex.EncodeToString(authtypes.NewModuleAddress(name))}
func stagingSnapshot(k Keeper,ctx sdk.Context)monetary.GenesisReleaseBalances{
 return monetary.GenesisReleaseBalances{
 Matching:k.balance(ctx,stagingMatching).String(),Restricted:k.balance(ctx,stagingRestricted).String(),
 Staging:k.balance(ctx,stagingTarget).String(),Supply:k.bank.GetSupply(ctx,k.config.Denom).Amount.String(),
 }
}
func stagingInt(s string)(sdkmath.Int,error){
 n,ok:=sdkmath.NewIntFromString(s)
 if !ok||n.IsNegative()||n.String()!=s{return sdkmath.ZeroInt(),fmt.Errorf("noncanonical fixture amount")}
 return n,nil
}
func stagingHash(s string)bool{
 b,e:=hex.DecodeString(s);return e==nil&&len(b)==32&&hex.EncodeToString(b)==s
}
func stagingPolicy(k Keeper,p monetary.GenesisReleasePolicy,pin string)error{
 actual,e:=monetary.GenesisReleasePolicyPin(p)
 if e!=nil||actual!=pin||p.ChainID!=k.config.ChainID||k.config.Denom!="uinpi"||
 p.MatchingAccount!=stagingAddress(stagingMatching)||p.RestrictedAccount!=stagingAddress(stagingRestricted)||
 p.StagingAccount!=stagingAddress(stagingTarget){return fmt.Errorf("fixture policy or accounts mismatch")}
 return nil
}
// Audit the complete small fixture journal. No unbounded scan is proposed
// for consensus; a production journal will need separate indexed state.
func stagingAudit(k Keeper,ctx sdk.Context,p monetary.GenesisReleasePolicy,pin string,rec stagingRecord)error{
 if e:=stagingPolicy(k,p,pin);e!=nil{return e}
 point,e:=k.VerifyBlockSettlement(ctx);if e!=nil{return e}
 initial,e:=stagingInt(p.Initial);if e!=nil{return e}
 capPerTx,e:=stagingInt(p.PerTx);if e!=nil{return e}
 staged,e:=stagingInt(rec.State.Staged);if e!=nil{return e}
 if rec.State.PolicyHash!=pin||len(rec.Receipts)>1024||rec.State.NextNonce!=uint64(len(rec.Receipts))+1||
 staged.GT(initial)||rec.State.LastOrdinal>point.Ordinal{return fmt.Errorf("fixture journal state")}
 sum:=sdkmath.ZeroInt()
 seen:=map[string]bool{}
 var last uint64
 for i,row:=range rec.Receipts{
  n,e:=stagingInt(row.Units)
  if e!=nil||!n.IsPositive()||n.GT(capPerTx)||!stagingHash(row.ReceiptHash)||!stagingHash(row.OrderHash)||
   seen[row.ReceiptHash]||row.Nonce!=uint64(i)+1||row.Ordinal<p.StartOrdinal||row.Ordinal<last||row.Ordinal>point.Ordinal{
   return fmt.Errorf("fixture receipt journal")
  }
  seen[row.ReceiptHash]=true;last=row.Ordinal
  sum,e=sum.SafeAdd(n);if e!=nil{return e}
 }
 b:=stagingSnapshot(k,ctx)
 if !sum.Equal(staged)||last!=rec.State.LastOrdinal||b.Matching!=initial.Sub(staged).String()||
 b.Staging!=staged.String()||b.Restricted!=p.Restricted{return fmt.Errorf("fixture custody recovery mismatch")}
 return nil
}
func stagingLoad(k Keeper,ctx sdk.Context,p monetary.GenesisReleasePolicy,pin string)(stagingRecord,error){
 var rec stagingRecord
 raw:=ctx.KVStore(k.key).Get([]byte(stagingReviewKey))
 if len(raw)==0||len(raw)>1024*1024{return rec,fmt.Errorf("fixture staging state missing or oversized")}
 if e:=json.Unmarshal(raw,&rec);e!=nil{return rec,e}
 canonical,e:=json.Marshal(rec);if e!=nil||string(canonical)!=string(raw){return rec,fmt.Errorf("noncanonical fixture staging record")}
 return rec,stagingAudit(k,ctx,p,pin,rec)
}
func stagingInit(k Keeper,ctx sdk.Context,p monetary.GenesisReleasePolicy,pin string)error{
 cache,write:=ctx.CacheContext()
 if cache.KVStore(k.key).Has([]byte(stagingReviewKey)){return fmt.Errorf("fixture already initialized")}
 point,e:=k.VerifyBlockSettlement(cache);if e!=nil{return e}
 if point.Ordinal!=0||point.ActualSupply.String()!=monetary.PlannedGenesisUnits{return fmt.Errorf("fixture fresh Genesis required")}
 state,e:=monetary.NewGenesisReleaseState(p,pin);if e!=nil{return e}
 rec:=stagingRecord{State:state,Receipts:[]stagingReceipt{}}
 if e=stagingAudit(k,cache,p,pin,rec);e!=nil{return e}
 raw,e:=json.Marshal(rec);if e!=nil{return e}
 cache.KVStore(k.key).Set([]byte(stagingReviewKey),raw);write();return nil
}
func stagingExecute(k Keeper,ctx sdk.Context,p monetary.GenesisReleasePolicy,pin string,r monetary.LiquidityObservationRoster,o monetary.GenesisReleaseOrder,sigs []monetary.LiquidityObservationSignature)(stagingRecord,error){
 cache,write:=ctx.CacheContext()
 rec,e:=stagingLoad(k,cache,p,pin);if e!=nil{return rec,e}
 if len(rec.Receipts)>=1024{return rec,fmt.Errorf("fixture journal capacity")}
 for _,row:=range rec.Receipts{if row.ReceiptHash==o.QuoteReceiptHash{return rec,fmt.Errorf("quote receipt already staged")}}
 point,e:=k.VerifyBlockSettlement(cache);if e!=nil{return rec,e}
 before:=stagingSnapshot(k,cache)
 n,e:=stagingInt(o.Units);if e!=nil||!n.IsPositive(){return rec,fmt.Errorf("fixture amount")}
 matching,e:=stagingInt(before.Matching);if e!=nil||matching.LT(n){return rec,fmt.Errorf("fixture matching balance")}
 held,e:=stagingInt(before.Staging);if e!=nil{return rec,e}
 expected:=before
 expected.Matching=matching.Sub(n).String()
 credit,e:=held.SafeAdd(n);if e!=nil{return rec,e};expected.Staging=credit.String()
 // Verify signatures, ordinal, nonce and proposed deltas BEFORE dispatch.
 next,e:=monetary.ReviewGenesisStaging(p,pin,r,rec.State,o,sigs,point.Ordinal,before,expected);if e!=nil{return rec,e}
 if e=k.bank.SendCoinsFromModuleToModule(cache,stagingMatching,stagingTarget,k.coins(n));e!=nil{return rec,e}
 // Recompute against the actual cached bank balances after dispatch.
 actual,e:=monetary.ReviewGenesisStaging(p,pin,r,rec.State,o,sigs,point.Ordinal,before,stagingSnapshot(k,cache))
 if e!=nil||actual!=next{return rec,fmt.Errorf("fixture staging delta mismatch: %v",e)}
 rawOrder,e:=monetary.GenesisReleaseOrderBytes(o);if e!=nil{return rec,e}
 hash:=sha256.Sum256(rawOrder)
 candidate:=stagingRecord{State:next,Receipts:append(rec.Receipts,stagingReceipt{o.QuoteReceiptHash,hex.EncodeToString(hash[:]),o.Units,o.Nonce,point.Ordinal})}
 if e=stagingAudit(k,cache,p,pin,candidate);e!=nil{return rec,e}
 raw,e:=json.Marshal(candidate);if e!=nil{return rec,e}
 cache.KVStore(k.key).Set([]byte(stagingReviewKey),raw);write();return candidate,nil
}

func stagingSetup(t *testing.T,k Keeper,b fixtureBank,ctx sdk.Context)(monetary.GenesisReleasePolicy,string,monetary.LiquidityObservationRoster,map[string]ed25519.PrivateKey){
 t.Helper()
 target,ok:=sdkmath.NewIntFromString(monetary.PlannedGenesisUnits);require.True(t,ok)
 initial:=sdkmath.NewInt(1000)
 bonded:=sdkmath.NewInt(1000000000000000000)
 restricted:=target.Sub(initial).Sub(bonded)
 b.write(ctx,"supply",target)
 b.write(ctx,bankKey(stagingMatching),initial)
 b.write(ctx,bankKey(stagingRestricted),restricted)
 b.write(ctx,bankKey("fixture_bonded"),bonded)
 require.NoError(t,k.Init(ctx,target))
 r:=monetary.LiquidityObservationRoster{Threshold:2}
 keys:=map[string]ed25519.PrivateKey{}
 for i:=byte(1);i<=3;i++{
  seed:=make([]byte,32);seed[0]=i
  key:=ed25519.NewKeyFromSeed(seed);pub:=hex.EncodeToString(key.Public().(ed25519.PublicKey))
  r.Keys=append(r.Keys,pub);keys[pub]=key
 }
 sort.Strings(r.Keys)
 rp,e:=monetary.LiquidityRosterPin(r);require.NoError(t,e)
 id:=monetary.LiquidityPolicyIdentity{ChainID:k.config.ChainID,GenesisHash:strings.Repeat("a",64),EngineHash:strings.Repeat("b",64),PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"liquidityquote",LPDenom:"liquiditylp",LPCustody:strings.Repeat("c",40),RosterHash:rp}
 base,e:=monetary.BuildPlannedLiquidityPolicyManifest(id,monetary.LiquidityBudgetPolicy{Burst:"100",PerTx:"10"});require.NoError(t,e)
 bp,e:=monetary.LiquidityPolicyManifestPin(base);require.NoError(t,e)
 m:=monetary.GenesisAllocationManifest{Schema:monetary.GenesisAllocationSchema,ChainID:id.ChainID,GenesisHash:id.GenesisHash,PolicyHash:bp,Denom:"uinpi",Accounts:[]monetary.GenesisAllocationRow{
  {Address:stagingAddress(stagingMatching),Role:"matching",Units:initial.String()},
  {Address:stagingAddress(stagingRestricted),Role:"restricted",Units:restricted.String()},
  {Address:stagingAddress("fixture_bonded"),Role:"bonded",Units:bonded.String()},
 }}
 sort.Slice(m.Accounts,func(i,j int)bool{return m.Accounts[i].Address<m.Accounts[j].Address})
 ap,e:=monetary.GenesisAllocationPin(m);require.NoError(t,e)
 p,e:=monetary.BuildGenesisReleasePolicy(m,ap,base,r,stagingAddress(stagingTarget),"100",1);require.NoError(t,e)
 pin,e:=monetary.GenesisReleasePolicyPin(p);require.NoError(t,e)
 return p,pin,r,keys
}
func stagingSign(t *testing.T,o monetary.GenesisReleaseOrder,r monetary.LiquidityObservationRoster,keys map[string]ed25519.PrivateKey)[]monetary.LiquidityObservationSignature{
 t.Helper()
 raw,e:=monetary.GenesisReleaseOrderBytes(o);require.NoError(t,e)
 out:=[]monetary.LiquidityObservationSignature{}
 for _,key:=range r.Keys[:2]{out=append(out,monetary.LiquidityObservationSignature{PublicKey:key,Signature:hex.EncodeToString(ed25519.Sign(keys[key],raw))})}
 return out
}
func TestGenesisStagingSDKFixtureAtomicRecovery(t *testing.T){
 dir:=t.TempDir()
 db,e:=dbm.NewGoLevelDB("genesis-staging",dir,nil);require.NoError(t,e)
 k,b,ctx,ms:=open(t,db,false)
 p,pin,r,keys:=stagingSetup(t,k,b,ctx)
 require.NoError(t,stagingInit(k,ctx,p,pin))
 require.Error(t,stagingInit(k,ctx,p,pin))
 ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
 before:=stagingSnapshot(k,ctx)
 initial,e:=stagingLoad(k,ctx,p,pin);require.NoError(t,e)
 o:=monetary.GenesisReleaseOrder{PolicyHash:pin,QuoteReceiptHash:strings.Repeat("e",64),PoolEvidenceHash:strings.Repeat("f",64),Units:"100",Nonce:1,ValidFrom:1,Deadline:10}
 sigs:=stagingSign(t,o,r,keys)
 for _,fault:=range []string{"debit-error","missing-credit","restricted"}{
  k.bank=stagingFixtureBank{b,fault}
  _,e=stagingExecute(k,ctx,p,pin,r,o,sigs);require.Error(t,e)
  require.Equal(t,before,stagingSnapshot(k,ctx))
  restored,e:=stagingLoad(k,ctx,p,pin);require.NoError(t,e);require.Equal(t,initial,restored)
 }
 k.bank=stagingFixtureBank{b,""}
 _,e=stagingExecute(k,ctx,p,pin,r,o,sigs[:1]);require.Error(t,e)
 require.Equal(t,before,stagingSnapshot(k,ctx))
 rec,e:=stagingExecute(k,ctx,p,pin,r,o,sigs);require.NoError(t,e)
 require.Equal(t,"100",rec.State.Staged);require.Equal(t,uint64(2),rec.State.NextNonce)
 _,e=stagingExecute(k,ctx,p,pin,r,o,sigs);require.Error(t,e)
 reused:=o;reused.Nonce=2
 _,e=stagingExecute(k,ctx,p,pin,r,reused,stagingSign(t,reused,r,keys));require.ErrorContains(t,e,"receipt already staged")
 id:=ms.Commit();require.NoError(t,db.Close())
 db,e=dbm.NewGoLevelDB("genesis-staging",dir,nil);require.NoError(t,e);defer db.Close()
 k,b,ctx,ms=open(t,db,false);require.Equal(t,id,ms.LastCommitID())
 ctx=ctx.WithBlockHeight(2)
 restored,e:=stagingLoad(k,ctx,p,pin);require.NoError(t,e);require.Equal(t,rec,restored)
 k.bank=stagingFixtureBank{b,""}
 _,e=stagingExecute(k,ctx,p,pin,r,reused,stagingSign(t,reused,r,keys));require.ErrorContains(t,e,"receipt already staged")
 // Corrupted journal or actual bank balance must not authorize recovery.
 cache,_:=ctx.CacheContext()
 corrupted:=rec;corrupted.Receipts=append([]stagingReceipt{},rec.Receipts...);corrupted.Receipts[0].Units="99"
 raw,e:=json.Marshal(corrupted);require.NoError(t,e);cache.KVStore(k.key).Set([]byte(stagingReviewKey),raw)
 _,e=stagingLoad(k,cache,p,pin);require.Error(t,e)
 cache,_=ctx.CacheContext();b.write(cache,bankKey(stagingTarget),sdkmath.NewInt(99))
 _,e=stagingLoad(k,cache,p,pin);require.Error(t,e)
 // Existing Monetary version migration must preserve the fixture journal.
 ctx=ctx.WithBlockHeight(3)
 rawBefore:=append([]byte(nil),ctx.KVStore(k.key).Get([]byte(stagingReviewKey))...)
 require.NoError(t,k.MigrateV1ToV2(ctx,3))
 require.Equal(t,rawBefore,ctx.KVStore(k.key).Get([]byte(stagingReviewKey)))
 k.bank=b;require.NoError(t,k.EmitBlock(ctx));k.bank=stagingFixtureBank{b,""}
 reused.QuoteReceiptHash=strings.Repeat("d",64)
 final,e:=stagingExecute(k,ctx,p,pin,r,reused,stagingSign(t,reused,r,keys));require.NoError(t,e)
 require.Equal(t,"200",final.State.Staged);require.Equal(t,uint64(3),final.State.NextNonce)
 require.Equal(t,"800",stagingSnapshot(k,ctx).Matching)
 require.Equal(t,p.Restricted,stagingSnapshot(k,ctx).Restricted)
 require.Len(t,final.Receipts,2)
}
