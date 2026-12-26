package app

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "path/filepath"
 "testing"
 "time"

 authmodulev1 "cosmossdk.io/api/cosmos/auth/module/v1"
 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 moneymodule "github.com/xpective/inpinity-pyramid/chain/x/monetary/module"
)

const committedVaultFixtureStore="native_committed_vault_review"
const committedVaultCapacity="100000000000000000000"
func committedVaultPolicy()monetary.LiquidityBudgetPolicy{
 return monetary.LiquidityBudgetPolicy{Burst:"1000000000000000000",PerTx:"1000000000000000000"}
}
func committedVaultKey(ordinal uint64)[]byte{return []byte(fmt.Sprintf("route/v1/%020d",ordinal))}

type committedVaultReceipt struct{
 Chain,Genesis,Previous string
 Height int64
 Ordinal uint64
 Before,After monetary.ValidatorVaultRouteBalances
 Prior,Funding monetary.LiquidityFundingState
 Plan monetary.LiquiditySeedReview
 Rewards []money.VoteReward
}

// This wrapper lives ONLY in a test file and replaces one module in an
// already isolated SDK app. It preserves the real module order, init and
// EndBlock. The normal native profile continues to distribute the full
// validator share. No CLI, public message, live authority or new tokenomics.
type committedVaultModule struct{
 moneymodule.AppModule
 app *App
 key *storetypes.KVStoreKey
 genesis string
}
func(m committedVaultModule) BeginBlock(c context.Context)error{
 ctx:=sdk.UnwrapSDKContext(c)
 if ctx.BlockHeight()==1{return m.AppModule.BeginBlock(c)}
 if ctx.ExecMode()!=sdk.ExecModeFinalize||ctx.ChainID()!=nativeReleaseNetwork{return fmt.Errorf("private routed block context")}
 return m.settle(ctx,false)
}
func(m committedVaultModule) settle(ctx sdk.Context,late bool)error{
 a:=m.app
 cache,publish:=ctx.CacheContext()
 k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());if err!=nil{return err}
 state,err:=k.State(cache);if err!=nil{return err}
 ordinal:=state.Ordinal+1
 if ordinal==0{return fmt.Errorf("route ordinal overflow")}
 store:=cache.KVStore(m.key);key:=committedVaultKey(ordinal)
 marker:=[]byte(fmt.Sprintf("validator-reward/v1/%020d",ordinal))
 ledger:=cache.KVStore(a.nativeRelease.key)
 if store.Has(key)||ledger.Has(marker){return fmt.Errorf("committed vault route replay")}
 prior,err:=monetary.NewLiquidityFundingState(committedVaultCapacity);if err!=nil{return err}
 previous:=m.genesis
 if ordinal>1{
  raw:=store.Get(committedVaultKey(ordinal-1))
  var old committedVaultReceipt
  if len(raw)==0||json.Unmarshal(raw,&old)!=nil||old.Ordinal!=ordinal-1||old.Height!=ctx.BlockHeight()-1||
   old.Chain!=ctx.ChainID()||old.Genesis!=m.genesis{return fmt.Errorf("missing prior routed receipt")}
  canonical,e:=json.Marshal(old);if e!=nil||!bytes.Equal(raw,canonical){return fmt.Errorf("prior route encoding")}
  prior=old.Funding;previous=reviewSHA(raw)
 }
 if err=k.EmitBlock(cache);err!=nil{return err}
 settled,err:=k.VerifyBlockSettlement(cache);if err!=nil{return err}
 gross:=settled.Gross.Sub(state.Gross)
 scheduled:=sdkmath.NewIntFromBigInt(monetary.Split(gross.BigInt())["validators"])
 source:=money.ModuleName+"_validators"
 names:=money.ProtectedVaultModuleNames()
 balance:=func(name string)string{return a.BankKeeper.GetBalance(cache,authtypes.NewModuleAddress(name),"uinpi").Amount.String()}
 observe:=func()monetary.ValidatorVaultRouteBalances{
  return monetary.ValidatorVaultRouteBalances{Funding:monetary.LiquidityFundingBalances{
   Validators:balance(source),LongTerm:balance(names[0]),Hybrid:balance(names[1]),Matching:balance(names[2]),Supply:a.BankKeeper.GetSupply(cache,"uinpi").Amount.String()},Distribution:balance(distrtypes.ModuleName)}
 }
 before:=observe()
 if err=monetary.ValidateLiquidityFundingRecovery(committedVaultPolicy(),prior,committedVaultCapacity,ordinal-1,before.Funding);err!=nil{return err}
 plan,err:=monetary.ReviewLiquiditySeed(gross.String(),scheduled.String(),prior.RemainingCapacity,false);if err!=nil{return err}
 for i,units:=range []string{plan.LongTerm,plan.Hybrid,plan.Matching}{
  name:=names[i];addr:=authtypes.NewModuleAddress(name)
  if err=money.VerifyProtectedVaultAccount(name,a.AuthKeeper.GetModuleAccount(cache,name),a.BankKeeper.BlockedAddr(addr));err!=nil{return err}
  n,ok:=sdkmath.NewIntFromString(units);if !ok{return fmt.Errorf("vault units")}
  if n.IsPositive(){
   coins:=sdk.NewCoins(sdk.NewCoin("uinpi",n));permit:=newReviewVaultPermit(cache,addr,coins)
   if err=a.BankKeeper.SendCoinsFromModuleToModule(cache.WithValue(vaultFundingPermitKey{},permit),source,name,coins);err!=nil{return err}
   if !permit.used.Load(){return fmt.Errorf("unconsumed funding permit")}
  }
 }
 net,ok:=sdkmath.NewIntFromString(plan.ValidatorNet);if !ok{return fmt.Errorf("validator net units")}
 rewards,err:=money.SplitCommitRewards(net,cache.VoteInfos());if err!=nil{return err}
 if net.IsPositive(){if err=a.BankKeeper.SendCoinsFromModuleToModule(cache,source,distrtypes.ModuleName,sdk.NewCoins(sdk.NewCoin("uinpi",net)));err!=nil{return err}}
 for _,r:=range rewards{
  validator,e:=a.StakingKeeper.GetValidatorByConsAddr(cache,r.Address);if e!=nil{return e}
  operator,e:=sdk.ValAddressFromBech32(validator.GetOperator());if e!=nil{return e}
  old,e:=a.DistrKeeper.GetValidatorOutstandingRewards(cache,operator);if e!=nil{return e}
  if r.Amount.IsPositive(){if e=a.DistrKeeper.AllocateTokensToValidator(cache,validator,sdk.NewDecCoinsFromCoins(sdk.NewCoin("uinpi",r.Amount)));e!=nil{return e}}
  next,e:=a.DistrKeeper.GetValidatorOutstandingRewards(cache,operator);if e!=nil{return e}
  if !next.Rewards.AmountOf("uinpi").Sub(old.Rewards.AmountOf("uinpi")).Equal(sdkmath.LegacyNewDecFromInt(r.Amount)){return fmt.Errorf("F1 outstanding delta")}
 }
 after:=observe()
 funding,verified,err:=monetary.ReconcileValidatorVaultRouting(committedVaultPolicy(),prior,ordinal,gross.String(),scheduled.String(),before,after);if err!=nil{return err}
 if verified!=plan{return fmt.Errorf("routed plan mismatch")}
 // Private marker: legacy full-allocation reader must not certify a
 // split payout. No new production Monetary store schema is claimed.
 ledger.Set(marker,[]byte("private-committed-vault-route"))
 receipt:=committedVaultReceipt{Chain:ctx.ChainID(),Genesis:m.genesis,Previous:previous,Height:ctx.BlockHeight(),Ordinal:ordinal,Before:before,After:after,Prior:prior,Funding:funding,Plan:plan,Rewards:rewards}
 raw,err:=json.Marshal(receipt);if err!=nil{return err}
 store.Set(key,raw)
 if _,err=k.ProcessRarityExpiries(cache,money.NativeExpiryBatch);err!=nil{return err}
 if _,err=k.VerifyBlockSettlement(cache);err!=nil{return err}
 if late{return fmt.Errorf("injected late committed route failure")}
 publish();return nil
}

// Start a separate native app using the already validated fixture Genesis.
// Commit H2, reopen the persistent database, then commit H3. Verify
// actual bank memberships and receipts independently at each local root.
// ABCI vote inputs are synthetic, NOT remote CometBFT signed commits.
func reviewCommittedVaultLifecycle(t *testing.T,init abci.RequestInitChain,validatorsHash,cons []byte){
 t.Helper()
 dir:=t.TempDir();genesis:=reviewSHA(init.AppStateBytes)
 var firstRaw []byte
 var firstRoot string
 open:=func(fresh bool,fn func(*App,committedVaultModule)){
  t.Helper()
  db,e:=dbm.NewGoLevelDB("routed-vault",dir,nil);require.NoError(t,e);defer db.Close()
  n,e:=newNativeReleaseOptions(filepath.Join(dir,"home"));require.NoError(t,e)
  for _,name:=range money.ProtectedVaultModuleNames(){n.permissions=append(n.permissions,&authmodulev1.ModuleAccountPermission{Account:name});n.blocked=append(n.blocked,name)}
  key:=storetypes.NewKVStoreKey(committedVaultFixtureStore)
  require.NoError(t,withNativeReviewOptions(n,db,func(a *App)error{
   base,ok:=a.ModuleManager.Modules[money.ModuleName].(moneymodule.AppModule);require.True(t,ok)
   m:=committedVaultModule{AppModule:base,app:a,key:key,genesis:genesis}
   a.ModuleManager.Modules[money.ModuleName]=m
   a.BankKeeper.AppendSendRestriction(reviewVaultSendRestriction)
   if fresh{require.Zero(t,a.LastBlockHeight());_,e:=a.InitChain(&init);require.NoError(t,e)}
   fn(a,m);return nil
  },func(b *baseapp.BaseApp){b.MountStores(key)}))
 }
 view:=func(a *App)sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{ChainID:nativeReleaseNetwork,Height:a.LastBlockHeight(),Time:init.Time.Add(time.Duration(a.LastBlockHeight())*time.Second)})}
 step:=func(a *App,h int64){
  t.Helper()
  hash:=sha256.Sum256([]byte(fmt.Sprintf("private-routed-block/%d",h)))
  req:=&abci.RequestFinalizeBlock{Height:h,Time:init.Time.Add(time.Duration(h)*time.Second),Hash:hash[:],NextValidatorsHash:validatorsHash,ProposerAddress:cons}
  if h>1{req.DecidedLastCommit=abci.CommitInfo{Votes:[]abci.VoteInfo{{Validator:abci.Validator{Address:cons,Power:1},BlockIdFlag:cmtproto.BlockIDFlagCommit}}}}
  _,e:=a.FinalizeBlock(req);require.NoError(t,e);_,e=a.Commit();require.NoError(t,e)
 }
 verify:=func(a *App,m committedVaultModule,ordinal uint64)(committedVaultReceipt,[]byte,string){
  t.Helper()
  ctx:=view(a);id,bank,_:=provenFixtureInventory(t,a,ctx,genesis)
  key:=committedVaultKey(ordinal)
  raw:=ctx.KVStore(m.key).Get(key)
  var r committedVaultReceipt;require.NoError(t,json.Unmarshal(raw,&r))
  canonical,e:=json.Marshal(r);require.NoError(t,e);require.Equal(t,raw,canonical)
  q,e:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+m.key.Name()+"/key",Data:key,Height:id.StateHeight,Prove:true});require.NoError(t,e);require.Zero(t,q.Code,q.Log);require.Equal(t,id.StateHeight,q.Height);require.Equal(t,raw,q.Value)
  root,e:=hex.DecodeString(id.AppHash);require.NoError(t,e)
  proof:=money.MonetaryStateValue{Key:q.Key,Value:q.Value,Proof:q.ProofOps}
  require.NoError(t,money.VerifyReviewMembership(root,m.key.Name(),key,proof))
  bad:=proof;bad.Value=append(bytes.Clone(proof.Value),' ');require.Error(t,money.VerifyReviewMembership(root,m.key.Name(),key,bad))
  require.Equal(t,id.StateHeight,r.Height);require.Equal(t,ordinal,r.Ordinal);require.Equal(t,genesis,r.Genesis)
  next,plan,e:=monetary.ReconcileValidatorVaultRouting(committedVaultPolicy(),r.Prior,ordinal,r.Plan.Gross,r.Plan.ValidatorAllocation,r.Before,r.After);require.NoError(t,e);require.Equal(t,r.Funding,next);require.Equal(t,r.Plan,plan)
  read:=func(name string)string{n:=bank.Balances[hex.EncodeToString(authtypes.NewModuleAddress(name))];if n==""{return "0"};return n}
  names:=money.ProtectedVaultModuleNames()
  actual:=monetary.LiquidityFundingBalances{Validators:read(money.ModuleName+"_validators"),LongTerm:read(names[0]),Hybrid:read(names[1]),Matching:read(names[2]),Supply:bank.Supply}
  require.Equal(t,r.After.Funding,actual);require.Equal(t,r.After.Distribution,read(distrtypes.ModuleName))
  require.NoError(t,monetary.ValidateLiquidityFundingRecovery(committedVaultPolicy(),r.Funding,committedVaultCapacity,ordinal,actual))
  k,e:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,e)
  settlement,e:=k.VerifyBlockSettlement(ctx);require.NoError(t,e);require.Equal(t,ordinal,settlement.Ordinal);require.Equal(t,bank.Supply,settlement.ActualSupply.String())
  _,e=k.ValidatorRewardAllocated(ctx,ordinal);require.Error(t,e)
  require.Equal(t,"0",actual.Validators);require.Len(t,r.Rewards,1);require.Equal(t,r.Plan.ValidatorNet,r.Rewards[0].Amount.String())
  require.Equal(t,"2250000000000000000",r.Plan.Vault)
  return r,bytes.Clone(raw),id.AppHash
 }
 open(true,func(a *App,m committedVaultModule){
  step(a,1)
  // Late failure at the exact next context rolls back even the emission.
  trial,_:=view(a).WithBlockHeight(2).WithExecMode(sdk.ExecModeFinalize).WithVoteInfos([]abci.VoteInfo{{Validator:abci.Validator{Address:cons,Power:1},BlockIdFlag:cmtproto.BlockIDFlagCommit}}).CacheContext()
  supply:=a.BankKeeper.GetSupply(trial,"uinpi").Amount
  require.ErrorContains(t,m.settle(trial,true),"injected late committed route failure")
  require.Equal(t,supply,a.BankKeeper.GetSupply(trial,"uinpi").Amount);require.Nil(t,trial.KVStore(m.key).Get(committedVaultKey(1)))
  step(a,2);r,raw,root:=verify(a,m,1);require.Equal(t,genesis,r.Previous);firstRaw,firstRoot=raw,root
 })
 open(false,func(a *App,m committedVaultModule){
  require.EqualValues(t,2,a.LastBlockHeight())
  first,raw,root:=verify(a,m,1);require.Equal(t,firstRaw,raw);require.Equal(t,firstRoot,root)
  step(a,3);second,_,_:=verify(a,m,2);require.Equal(t,reviewSHA(firstRaw),second.Previous);require.Equal(t,first.Funding,second.Prior)
  require.Equal(t,firstRaw,view(a).KVStore(m.key).Get(committedVaultKey(1)))
 })
}
