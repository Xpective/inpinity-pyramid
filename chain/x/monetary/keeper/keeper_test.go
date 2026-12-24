package keeper

import (
 "context"
 "encoding/json"
 "fmt"
 "strings"
 "testing"

 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/store/v2"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Fake bank is backed by the SAME SDK multistore cache. Real BankKeeper
// execution remains covered by chain/app/native_monetary_test.go.
// This fixture separately exercises the proposed new module names.
type fixtureBank struct{key *storetypes.KVStoreKey;failBurn bool}
func (b fixtureBank) read(ctx context.Context,key string)sdkmath.Int{
 v:=sdk.UnwrapSDKContext(ctx).KVStore(b.key).Get([]byte(key))
 if v==nil{return sdkmath.ZeroInt()}
 n,ok:=sdkmath.NewIntFromString(string(v));if !ok{panic("bad fixture")};return n
}
func (b fixtureBank) write(ctx context.Context,key string,n sdkmath.Int){
 sdk.UnwrapSDKContext(ctx).KVStore(b.key).Set([]byte(key),[]byte(n.String()))
}
func bankKey(name string)string{return "balance/"+authtypes.NewModuleAddress(name).String()}
func (b fixtureBank) GetBalance(ctx context.Context,addr sdk.AccAddress,denom string)sdk.Coin{
 return sdk.NewCoin(denom,b.read(ctx,"balance/"+addr.String()))
}
func (b fixtureBank) GetSupply(ctx context.Context,denom string)sdk.Coin{return sdk.NewCoin(denom,b.read(ctx,"supply"))}
func (b fixtureBank) MintCoins(ctx context.Context,module string,c sdk.Coins)error{
 if module!=ModuleName{return fmt.Errorf("wrong minter")}
 n:=c.AmountOf("uinpi")
 b.write(ctx,bankKey(module),b.read(ctx,bankKey(module)).Add(n));b.write(ctx,"supply",b.read(ctx,"supply").Add(n));return nil
}
func (b fixtureBank) BurnCoins(ctx context.Context,module string,c sdk.Coins)error{
 n:=c.AmountOf("uinpi");v:=b.read(ctx,bankKey(module))
 if b.failBurn||module!=ModuleName||v.LT(n){return fmt.Errorf("burn failure")}
 b.write(ctx,bankKey(module),v.Sub(n));b.write(ctx,"supply",b.read(ctx,"supply").Sub(n));return nil
}
func (b fixtureBank) SendCoinsFromModuleToModule(ctx context.Context,from,to string,c sdk.Coins)error{
 n:=c.AmountOf("uinpi");v:=b.read(ctx,bankKey(from))
 if _,ok:=PermissionPlan()[to];!ok||from!=ModuleName||v.LT(n){return fmt.Errorf("invalid transfer")}
 b.write(ctx,bankKey(from),v.Sub(n));b.write(ctx,bankKey(to),b.read(ctx,bankKey(to)).Add(n));return nil
}
func open(t *testing.T,db dbm.DB,fail bool)(Keeper,fixtureBank,sdk.Context,storetypes.CommitMultiStore){
 t.Helper()
 k,b:=storetypes.NewKVStoreKey("monetary_fixture"),storetypes.NewKVStoreKey("bank_fixture")
 ms:=store.NewCommitMultiStore(db,log.NewNopLogger())
 ms.MountStoreWithDB(k,storetypes.StoreTypeIAVL,nil);ms.MountStoreWithDB(b,storetypes.StoreTypeIAVL,nil)
 require.NoError(t,ms.LoadLatestVersion())
 bank:=fixtureBank{b,fail}
 cfg:=Config{"monetary-fixture-1","uinpi",GenesisRoot,2}
 keeper,err:=New(k,bank,cfg);require.NoError(t,err)
 ctx:=sdk.NewContext(ms,cmtproto.Header{ChainID:cfg.ChainID,Height:1},false,log.NewNopLogger())
 return keeper,bank,ctx,ms
}
func TestKeeperAtomicBlockAndReopen(t *testing.T){
 dir:=t.TempDir();db,err:=dbm.NewGoLevelDB("fixture",dir,nil);require.NoError(t,err)
 k,b,ctx,ms:=open(t,db,true)
 cap,_:=monetary.Parse("100000000000")
 genesis:=amount(cap).SubRaw(101)
 b.write(ctx,"supply",genesis)
 require.NoError(t,k.Init(ctx,genesis));require.Error(t,k.Init(ctx,genesis))
 require.Error(t,k.EmitBlock(ctx.WithBlockHeight(3)))
 require.Error(t,k.EmitBlock(ctx.WithBlockHeight(2)))
 require.Equal(t,genesis,b.read(ctx,"supply"))
 state,err:=k.State(ctx);require.NoError(t,err);require.Zero(t,state.Ordinal)
 for _,name:=range buckets{require.True(t,k.balance(ctx,ModuleName+"_"+name).IsZero())}
 k.bank=fixtureBank{b.key,false}
 require.NoError(t,k.EmitBlock(ctx.WithBlockHeight(2)))
 require.Error(t,k.EmitBlock(ctx.WithBlockHeight(2)))
 require.Error(t,k.EmitBlock(ctx.WithChainID("foreign").WithBlockHeight(3)))
 state,err=k.State(ctx);require.NoError(t,err)
 require.Equal(t,amount(cap),state.Gross)
 require.Equal(t,amount(cap).Sub(state.Burned),b.read(ctx,"supply"))
 id:=ms.Commit();require.NoError(t,db.Close())
 db,err=dbm.NewGoLevelDB("fixture",dir,nil);require.NoError(t,err);defer db.Close()
 k,b,ctx,ms=open(t,db,false);require.Equal(t,id,ms.LastCommitID())
 restored,err:=k.State(ctx);require.NoError(t,err);require.Equal(t,state,restored)
 require.NoError(t,k.EmitBlock(ctx.WithBlockHeight(3)))
 done,err:=k.State(ctx);require.NoError(t,err);require.Equal(t,uint64(2),done.Ordinal)
 require.Equal(t,state.Gross,done.Gross);require.Equal(t,state.Burned,done.Burned)
 require.Equal(t,amount(cap).Sub(done.Burned),b.read(ctx,"supply"))
}

func TestStakingBurnAtomicAndCap(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 genesis:=capAmount().SubRaw(101)
 b.write(ctx,"supply",genesis)
 require.NoError(t,k.Init(ctx,genesis));ctx=ctx.WithBlockHeight(2)
 require.NoError(t,k.EmitBlock(ctx))
 initial,err:=k.State(ctx);require.NoError(t,err)
 initialSupply:=b.read(ctx,"supply")
 id:=strings.Repeat("a",64)
 fake:=func(c sdk.Context)(sdkmath.Int,error){
  b.write(c,"supply",b.read(c,"supply").SubRaw(9))
  return sdkmath.NewInt(8),nil
 }
 _,err=k.ApplyStakingBurn(ctx,id,fake);require.ErrorContains(t,err,"delta mismatch")
 require.Equal(t,initialSupply,b.read(ctx,"supply"))
 after,err:=k.State(ctx);require.NoError(t,err);require.Equal(t,initial,after)
 execute:=func(c sdk.Context)(sdkmath.Int,error){
  b.write(c,"supply",b.read(c,"supply").SubRaw(9))
  return sdkmath.NewInt(9),nil
 }
 _,err=k.ApplyStakingBurn(ctx,id,execute);require.NoError(t,err)
 _,err=k.ApplyStakingBurn(ctx,id,execute);require.ErrorContains(t,err,"replay")
 require.NoError(t,k.EmitBlock(ctx.WithBlockHeight(3)))
 done,err:=k.State(ctx);require.NoError(t,err)
 require.Equal(t,capAmount(),done.Gross)
 require.Equal(t,initial.Burned.AddRaw(9),done.Burned)
 require.Equal(t,sdkmath.NewInt(9),done.ExternalBurned)
 require.Equal(t,initialSupply.SubRaw(9),b.read(ctx,"supply"))
}

func TestBurnPassportAudit(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
 run:=func(id string,units int64){
  _,err:=k.ApplyStakingBurn(ctx,id,func(c sdk.Context)(sdkmath.Int,error){
   b.write(c,"supply",b.read(c,"supply").SubRaw(units));return sdkmath.NewInt(units),nil
  })
  require.NoError(t,err)
 }
 first,second:=strings.Repeat("a",64),strings.Repeat("b",64)
 run(first,9);run(second,13)
 audit,err:=k.AuditBurns(ctx,2);require.NoError(t,err)
 require.Equal(t,uint64(2),audit.PassportRecords)
 require.Equal(t,sdkmath.NewInt(22),audit.ExternalBurned)
 require.Equal(t,b.read(ctx,"supply"),audit.Net)
 _,err=k.AuditBurns(ctx,1);require.ErrorContains(t,err,"incomplete")
 store:=ctx.KVStore(k.key)
 // Existing V1 history remains readable without fabricated provenance.
 legacy,err:=json.Marshal(legacyBurn{"staking",sdkmath.NewInt(9),2});require.NoError(t,err)
 store.Set([]byte(burnPrefix+first),legacy)
 audit,err=k.AuditBurns(ctx,2);require.NoError(t,err)
 require.Equal(t,uint64(1),audit.LegacyRecords)
 require.Equal(t,uint64(1),audit.PassportRecords)
 raw:=store.Get([]byte(burnPrefix+second))
 var pass BurnPassport;require.NoError(t,json.Unmarshal(raw,&pass))
 pass.SupplyAfter=pass.SupplyAfter.AddRaw(1)
 corrupt,err:=json.Marshal(pass);require.NoError(t,err);store.Set([]byte(burnPrefix+second),corrupt)
 _,err=k.AuditBurns(ctx,2);require.ErrorContains(t,err,"delta")
 store.Set([]byte(burnPrefix+second),raw)
 store.Delete([]byte(burnPrefix+first))
 _,err=k.AuditBurns(ctx,2);require.ErrorContains(t,err,"sum mismatch")
}


func TestBlockSettlementRejectsUnbookedSupplyAndOrdinal(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
 initial,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
 require.Equal(t,initial.Net,initial.ActualSupply)
 require.Equal(t,initial.Gross,initial.Net.Add(initial.RegularBurned).Add(initial.ExternalBurned))
 _,err=k.VerifyBlockSettlement(ctx.WithBlockHeight(3));require.ErrorContains(t,err,"ordinal")
 _,err=k.VerifyBlockSettlement(ctx.WithChainID("foreign"));require.Error(t,err)
 for _,delta:=range []int64{-1,1}{
  cache,_:=ctx.CacheContext()
  b.write(cache,"supply",b.read(cache,"supply").AddRaw(delta))
  _,err=k.VerifyBlockSettlement(cache);require.ErrorContains(t,err,"monetary invariant")
 }
 // Even a balanced but invented issuance/burn counter pair must fail
 // independently derived projection, not just net supply reconciliation.
 cache,_:=ctx.CacheContext()
 state,err:=k.State(cache);require.NoError(t,err)
 state.Gross=state.Gross.AddRaw(1);state.Burned=state.Burned.AddRaw(1)
 require.NoError(t,k.save(cache,state))
 _,err=k.VerifyBlockSettlement(cache);require.ErrorContains(t,err,"issuance or burn drift")
 unchanged,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err);require.Equal(t,initial,unchanged)
}


// A deliberately faulty bank offsets an overmint with an overburn. Its
// final supply and reserve balances could otherwise look correct.
type compensatingBank struct{fixtureBank}
func(b compensatingBank) MintCoins(c context.Context,m string,coins sdk.Coins)error{
 if err:=b.fixtureBank.MintCoins(c,m,coins);err!=nil{return err}
 b.write(c,"supply",b.read(c,"supply").AddRaw(1))
 b.write(c,bankKey(m),b.read(c,bankKey(m)).AddRaw(1))
 return nil
}
func(b compensatingBank) BurnCoins(c context.Context,m string,coins sdk.Coins)error{
 return b.fixtureBank.BurnCoins(c,m,sdk.NewCoins(sdk.NewCoin("uinpi",coins.AmountOf("uinpi").AddRaw(1))))
}

func TestEmissionRejectsCompensatingBankMutation(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 k.bank=compensatingBank{b}
 ctx=ctx.WithBlockHeight(2)
 require.ErrorContains(t,k.EmitBlock(ctx),"mint delta mismatch")
 require.True(t,b.read(ctx,"supply").IsZero())
 s,err:=k.State(ctx);require.NoError(t,err);require.Zero(t,s.Ordinal)
 for _,name:=range buckets{require.True(t,k.balance(ctx,ModuleName+"_"+name).IsZero())}
 k.bank=b;require.NoError(t,k.EmitBlock(ctx))
}

func TestBurnAdapterRequiresCurrentOrdinalAndNoNestedAccounting(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
 id:=strings.Repeat("c",64);nested:=strings.Repeat("d",64)
 execute:=func(c sdk.Context)(sdkmath.Int,error){
  b.write(c,"supply",b.read(c,"supply").SubRaw(1))
  return sdkmath.OneInt(),nil
 }
 before,err:=k.State(ctx);require.NoError(t,err)
 _,err=k.ApplyStakingBurn(ctx.WithBlockHeight(3),id,execute)
 require.ErrorContains(t,err,"ordinal mismatch")
 _,err=k.ApplyStakingBurn(ctx,id,func(c sdk.Context)(sdkmath.Int,error){
  return k.ApplyStakingBurn(c,nested,execute)
 })
 require.ErrorContains(t,err,"altered monetary accounting")
 after,err:=k.State(ctx);require.NoError(t,err);require.Equal(t,before,after)
 require.False(t,ctx.KVStore(k.key).Has([]byte(burnPrefix+id)))
 require.False(t,ctx.KVStore(k.key).Has([]byte(burnPrefix+nested)))
 require.Equal(t,before.Gross.Sub(before.Burned),b.read(ctx,"supply"))
 _,err=k.ApplyStakingBurn(ctx,id,execute);require.NoError(t,err)
}

func TestBurnPassportRejectsHistoricalCounterDrift(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
 id:=strings.Repeat("e",64)
 _,err:=k.ApplyStakingBurn(ctx,id,func(c sdk.Context)(sdkmath.Int,error){
  b.write(c,"supply",b.read(c,"supply").SubRaw(1))
  return sdkmath.OneInt(),nil
 });require.NoError(t,err)
 ctx=ctx.WithBlockHeight(3);require.NoError(t,k.EmitBlock(ctx))
 _,err=k.AuditBurns(ctx,1);require.NoError(t,err)
 key:=[]byte(burnPrefix+id);raw:=ctx.KVStore(k.key).Get(key)
 for _,mutate:=range []func(*BurnPassport){
  func(p *BurnPassport){p.Ordinal++},
  func(p *BurnPassport){p.Gross=p.Gross.AddRaw(1)},
  func(p *BurnPassport){p.SupplyBefore=p.SupplyBefore.SubRaw(1);p.SupplyAfter=p.SupplyAfter.SubRaw(1)},
 }{
  var pass BurnPassport;require.NoError(t,json.Unmarshal(raw,&pass));mutate(&pass)
  cache,_:=ctx.CacheContext();changed,err:=json.Marshal(pass);require.NoError(t,err)
  cache.KVStore(k.key).Set(key,changed)
  _,err=k.AuditBurns(cache,1);require.Error(t,err)
 }
 _,err=k.AuditBurns(ctx,1);require.NoError(t,err)
}

// A late transfer or burn may preserve total supply and the immediate
// destination while moving previously allocated rewards elsewhere.
type allocationDriftBank struct{fixtureBank;phase string}
func(b allocationDriftBank) shift(c context.Context){
 from,to:=bankKey(ModuleName+"_chain_creator"),bankKey(ModuleName+"_community")
 b.write(c,from,b.read(c,from).SubRaw(1))
 b.write(c,to,b.read(c,to).AddRaw(1))
}
func(b allocationDriftBank) SendCoinsFromModuleToModule(c context.Context,from,to string,coins sdk.Coins)error{
 if err:=b.fixtureBank.SendCoinsFromModuleToModule(c,from,to,coins);err!=nil{return err}
 if b.phase=="late-transfer"&&to==ModuleName+"_validators"{b.shift(c)}
 if b.phase=="early-credit"&&to==ModuleName+"_chain_creator"{
  // Credit a future bucket before its scheduled allocation, with no
  // supply change. The original source debit remains correct.
  key:=bankKey(ModuleName+"_community")
  b.write(c,key,b.read(c,key).AddRaw(1))
 }
 if b.phase=="source-delta"&&to==ModuleName+"_chain_creator"{
  b.write(c,bankKey(ModuleName),b.read(c,bankKey(ModuleName)).AddRaw(1))
 }
 return nil
}
func(b allocationDriftBank) BurnCoins(c context.Context,m string,coins sdk.Coins)error{
 if err:=b.fixtureBank.BurnCoins(c,m,coins);err!=nil{return err}
 if b.phase=="burn"{b.shift(c)}
 return nil
}
func TestEmissionRejectsCrossBucketDrift(t *testing.T){
 for _,tc:=range []struct{phase,message string}{
  {"late-transfer","final allocation delta mismatch"},
  {"burn","final allocation delta mismatch"},
  {"early-credit","bucket changed before allocation"},
  {"source-delta","allocation source delta mismatch"},
 }{t.Run(tc.phase,func(t *testing.T){
  db:=dbm.NewMemDB();defer db.Close()
  k,b,ctx,_:=open(t,db,false)
  require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
  ctx=ctx.WithBlockHeight(2)
  require.NoError(t,k.EmitBlock(ctx))
  initial,err:=k.State(ctx);require.NoError(t,err)
  supply:=b.read(ctx,"supply")
  balances:=map[string]sdkmath.Int{}
  for _,name:=range buckets{balances[name]=k.balance(ctx,ModuleName+"_"+name)}
  ctx=ctx.WithBlockHeight(3)
  k.bank=allocationDriftBank{b,tc.phase}
  require.ErrorContains(t,k.EmitBlock(ctx),tc.message)
  after,err:=k.State(ctx);require.NoError(t,err);require.Equal(t,initial,after)
  require.Equal(t,supply,b.read(ctx,"supply"))
  require.True(t,k.balance(ctx,ModuleName).IsZero())
  for _,name:=range buckets{require.Equal(t,balances[name],k.balance(ctx,ModuleName+"_"+name))}
  k.bank=b;require.NoError(t,k.EmitBlock(ctx))
  final,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
  require.Equal(t,uint64(2),final.Ordinal)
  require.Equal(t,supply.Add(amount(monetary.Reward(2))).Sub(amount(monetary.Split(monetary.Reward(2))["burn"])),final.ActualSupply)
 })}
}

// Seed the exact projected historical accounting in an isolated test store.
// This is a boundary fixture, not a replay of billions of signed blocks.
func TestEmissionHistoricalHalvingBoundary(t *testing.T){
 for _,epoch:=range []uint64{1,2,67}{
  t.Run(fmt.Sprint(epoch),func(t *testing.T){
   db:=dbm.NewMemDB();defer db.Close()
   k,b,ctx,_:=open(t,db,false)
   genesis:=sdkmath.ZeroInt()
   require.NoError(t,k.Init(ctx,genesis))
   last:=monetary.Boundary(epoch).Uint64()
   prior:=monetary.Project(last-1,genesis.BigInt())
   s,err:=k.State(ctx);require.NoError(t,err)
   s.Ordinal=last-1;s.Gross=amount(prior.Gross);s.Burned=amount(prior.Burned)
   b.write(ctx,"supply",amount(prior.Net))
   for _,name:=range buckets{b.write(ctx,bankKey(ModuleName+"_"+name),amount(prior.Buckets[name]))}
   require.NoError(t,k.save(ctx,s))
   for _,ordinal:=range []uint64{last,last+1}{
    at:=ctx.WithBlockHeight(int64(ordinal)+1)
    require.NoError(t,k.EmitBlock(at))
    settled,err:=k.VerifyBlockSettlement(at);require.NoError(t,err)
    want:=monetary.Project(ordinal,genesis.BigInt())
    require.Equal(t,ordinal,settled.Ordinal)
    require.Equal(t,amount(want.Gross),settled.Gross)
    require.Equal(t,amount(want.Burned),settled.RegularBurned)
    require.Equal(t,amount(want.Net),settled.ActualSupply)
    for _,name:=range buckets{require.Equal(t,amount(want.Buckets[name]),k.balance(at,ModuleName+"_"+name))}
    require.Error(t,k.EmitBlock(at))
   }
  })
 }
}

func TestBurnPassportIntervalCoverage(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
 run:=func(id string,units int64){
  _,err:=k.ApplyStakingBurn(ctx,id,func(c sdk.Context)(sdkmath.Int,error){
   b.write(c,"supply",b.read(c,"supply").SubRaw(units));return sdkmath.NewInt(units),nil
  });require.NoError(t,err)
 }
 // IDs deliberately not in execution order; zero burns are allowed.
 first,second,zero,third:=strings.Repeat("f",64),strings.Repeat("a",64),strings.Repeat("d",64),strings.Repeat("b",64)
 run(first,9);run(zero,0);run(second,9)
 ctx=ctx.WithBlockHeight(3);require.NoError(t,k.EmitBlock(ctx));run(third,9)
 audit,err:=k.AuditBurns(ctx,4);require.NoError(t,err)
 require.Equal(t,sdkmath.NewInt(27),audit.ExternalBurned)
 require.Equal(t,uint64(4),audit.PassportRecords)
 load:=func(c sdk.Context,id string)BurnPassport{
  var p BurnPassport;require.NoError(t,json.Unmarshal(c.KVStore(k.key).Get([]byte(burnPrefix+id)),&p));return p
 }
 put:=func(c sdk.Context,id string,p BurnPassport){
  raw,e:=json.Marshal(p);require.NoError(t,e);c.KVStore(k.key).Set([]byte(burnPrefix+id),raw)
 }
 // Two otherwise internally valid passports claim the same nine units.
 // Total recorded amount, bank supply and historical projection remain valid.
 cache,_:=ctx.CacheContext()
 p:=load(cache,first);p.OperationID=second;put(cache,second,p)
 _,err=k.AuditBurns(cache,4);require.ErrorContains(t,err,"overlapping passport intervals")
 // A valid historical projection with a later interval assigned to an
 // earlier height must fail even when the intervals themselves tile.
 cache,_=ctx.CacheContext()
 p=load(cache,first);q:=load(cache,third)
 p.Height,p.Ordinal,p.Gross=q.Height,q.Ordinal,q.Gross
 p.SupplyBefore=q.Gross.Sub(amount(monetary.Project(q.Ordinal,sdkmath.ZeroInt().BigInt()).Burned)).Sub(p.ExternalBefore)
 p.SupplyAfter=p.SupplyBefore.Sub(p.Amount)
 put(cache,first,p)
 _,err=k.AuditBurns(cache,4);require.ErrorContains(t,err,"passport height order")
 // A zero-value passport may not claim an interior point of a burn.
 cache,_=ctx.CacheContext()
 p=load(cache,zero);p.ExternalBefore=sdkmath.OneInt();p.ExternalAfter=sdkmath.OneInt()
 p.SupplyBefore=p.Gross.Sub(amount(monetary.Project(p.Ordinal,sdkmath.ZeroInt().BigInt()).Burned)).Sub(p.ExternalBefore)
 p.SupplyAfter=p.SupplyBefore;put(cache,zero,p)
 _,err=k.AuditBurns(cache,4);require.ErrorContains(t,err,"overlapping passport intervals")
 // Old records can explain gaps, not duplicated v2 ranges.
 cache,_=ctx.CacheContext()
 old,e:=json.Marshal(legacyBurn{"staking",sdkmath.NewInt(9),2});require.NoError(t,e)
 cache.KVStore(k.key).Set([]byte(burnPrefix+first),old)
 audit,err=k.AuditBurns(cache,4);require.NoError(t,err)
 require.Equal(t,uint64(1),audit.LegacyRecords)
 require.Equal(t,uint64(3),audit.PassportRecords)
 audit,err=k.AuditBurns(ctx,4);require.NoError(t,err)
 require.Equal(t,uint64(4),audit.PassportRecords)
}

func TestPlannedGenesisBurnNeverReopensCap(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 target,ok:=sdkmath.NewIntFromString(monetary.PlannedGenesisUnits);require.True(t,ok)
 b.write(ctx,"supply",target);require.NoError(t,k.Init(ctx,target))
 // Seed the independently projected last positive-reward predecessor,
 // not an actual replay of billions of blocks.
 last:=monetary.Boundary(67).Uint64()
 prior:=monetary.Project(last-1,target.BigInt())
 s,err:=k.State(ctx);require.NoError(t,err)
 s.Ordinal=last-1;s.Gross=amount(prior.Gross);s.Burned=amount(prior.Burned)
 b.write(ctx,"supply",amount(prior.Net))
 for _,name:=range buckets{b.write(ctx,bankKey(ModuleName+"_"+name),amount(prior.Buckets[name]))}
 require.NoError(t,k.save(ctx,s))
 ctx=ctx.WithBlockHeight(int64(last)+1);require.NoError(t,k.EmitBlock(ctx))
 atCap,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
 require.Equal(t,capAmount(),atCap.Gross)
 id:=strings.Repeat("e",64)
 burned,err:=k.ApplyStakingBurn(ctx,id,func(c sdk.Context)(sdkmath.Int,error){
  b.write(c,"supply",b.read(c,"supply").SubRaw(17));return sdkmath.NewInt(17),nil
 })
 require.NoError(t,err);require.Equal(t,sdkmath.NewInt(17),burned)
 for i:=int64(1);i<=3;i++{
  at:=ctx.WithBlockHeight(ctx.BlockHeight()+i);require.NoError(t,k.EmitBlock(at))
  point,err:=k.VerifyBlockSettlement(at);require.NoError(t,err)
  require.Equal(t,capAmount(),point.Gross)
  require.Equal(t,atCap.RegularBurned,point.RegularBurned)
  require.Equal(t,sdkmath.NewInt(17),point.ExternalBurned)
  require.Equal(t,atCap.ActualSupply.SubRaw(17),point.ActualSupply)
 }
 audit,err:=k.AuditBurns(ctx.WithBlockHeight(ctx.BlockHeight()+3),1);require.NoError(t,err)
 require.Equal(t,capAmount(),audit.Gross)
 require.Equal(t,sdkmath.NewInt(17),audit.ExternalBurned)
}
