//go:build native_upgrade_review

package app

import (
 "bytes"
 "context"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"

 sdkmath "cosmossdk.io/math"
 cmtcfg "github.com/cometbft/cometbft/config"
 cmtlog "github.com/cometbft/cometbft/libs/log"
 cmtnode "github.com/cometbft/cometbft/node"
 "github.com/cometbft/cometbft/p2p"
 "github.com/cometbft/cometbft/privval"
 "github.com/cometbft/cometbft/proxy"
 cmtlocal "github.com/cometbft/cometbft/rpc/client/local"
 cmttypes "github.com/cometbft/cometbft/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/server"
 "github.com/cosmos/cosmos-sdk/baseapp"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

const nativeUpgradeHeight int64=6
const nativeUpgradePlan="native-daemon-monetary-v2-review"

type nativeUpgradeSnapshot struct{
 GenesisPin,NodeID,ValidatorAddress,Role,BinarySHA256 string
 PID int
 Height,SigningHeight,DoneHeight int64
 AppHash string
 CheckpointPin string
 Versions map[string]uint64
 Point nativeDaemonPoint
 Settlement money.BlockSettlement
 OwnerHistory upgradeOwnerHistory
 OwnerHistoryProofHeight int64
}

func TestRegularNativeDaemonUpgradeBoundary(t *testing.T){
 phase,home:=os.Getenv("INPINITY_NATIVE_UPGRADE_PHASE"),os.Getenv("INPINITY_NATIVE_UPGRADE_HOME")
 if phase==""{t.Skip("explicit disposable upgrade worker")}
 require.Contains(t,[]string{"source","successor","reopen"},phase)
 if phase=="source"{require.Equal(t,"source-v1",nativeUpgradeRole)}else{require.Equal(t,"successor-v2",nativeUpgradeRole)}
 temp,err:=filepath.EvalSymlinks(os.TempDir());require.NoError(t,err)
 actual,err:=filepath.EvalSymlinks(home);require.NoError(t,err)
 require.Equal(t,actual,home);require.Equal(t,temp,filepath.Dir(home))
 require.True(t,strings.HasPrefix(filepath.Base(home),"inpinity-native-upgrade-review-"))
 info,err:=os.Stat(home);require.NoError(t,err);require.Equal(t,os.FileMode(0700),info.Mode().Perm())
 cfg:=reviewNodeConfig(home);cfg.Consensus.TimeoutCommit=5*time.Second
 // No user home or keys, and no parallel signer instances. The orchestrator
 // waits for the entire process to exit before opening the same DB.
 if phase=="source"{
  entries,err:=os.ReadDir(home);require.NoError(t,err);require.Empty(t,entries)
  cmtcfg.EnsureRoot(home)
  pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
  pub,err:=pv.GetPubKey();require.NoError(t,err)
  _,err=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());require.NoError(t,err)
  val:=cmttypes.GenesisValidator{Address:pub.Address(),PubKey:pub,Power:1}
  raw,err:=nativeDaemonGenesisSet([]cmttypes.GenesisValidator{val},productionGenesisArtifactsDir(t));require.NoError(t,err)
  doc:=cmttypes.GenesisDoc{GenesisTime:time.Now().UTC(),ChainID:nativeReleaseNetwork,InitialHeight:1,
   ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:[]cmttypes.GenesisValidator{val},AppState:raw}
  require.NoError(t,doc.ValidateAndComplete());require.NoError(t,doc.SaveAs(cfg.GenesisFile()))
 }
 require.NoError(t,cfg.ValidateBasic())
 raw,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,err)
 pin:=reviewSHA(raw)
 doc,err:=cmttypes.GenesisDocFromJSON(raw);require.NoError(t,err)
 require.Equal(t,nativeReleaseNetwork,doc.ChainID);require.Len(t,doc.Validators,1)
 pv:=privval.LoadFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile())
 pub,err:=pv.GetPubKey();require.NoError(t,err);require.Equal(t,doc.Validators[0].PubKey.Address(),pub.Address())
 nk,err:=p2p.LoadNodeKey(cfg.NodeKeyFile());require.NoError(t,err)
 vals:=cmttypes.NewValidatorSet([]*cmttypes.Validator{cmttypes.NewValidator(pub,1)})
 binary,err:=executablePin();require.NoError(t,err)
 load:=func(name string)nativeUpgradeSnapshot{
  t.Helper();r,err:=boundedReviewRead(filepath.Join(home,name+".json"),65536);require.NoError(t,err)
  var s nativeUpgradeSnapshot;require.NoError(t,json.Unmarshal(r,&s));return s
 }
 var prior nativeUpgradeSnapshot
 if phase!="source"{
  name:="source";if phase=="reopen"{name="successor"}
  prior=load(name)
  require.Equal(t,pin,prior.GenesisPin);require.Equal(t,string(nk.ID()),prior.NodeID)
  require.Equal(t,hex.EncodeToString(pub.Address()),prior.ValidatorAddress)
  require.Equal(t,prior.SigningHeight,pv.LastSignState.Height)
  if phase=="successor"{require.NotEqual(t,prior.BinarySHA256,binary)}else{require.Equal(t,prior.BinarySHA256,binary)}
 }
 db,err:=dbm.NewGoLevelDB("application",filepath.Join(home,"data"),nil);require.NoError(t,err);defer db.Close()
 n,err:=newNativeReleaseOptions(home);require.NoError(t,err);n.genesisPin=reviewSHA(doc.AppState)
 var snapshot nativeUpgradeSnapshot
 historyKey:=storetypes.NewKVStoreKey(upgradeOwnerArchiveStore)
 history:=prepareUpgradeOwnerHistory(t,home,pin,nativeReleaseNetwork,phase=="source",prior.OwnerHistory)
 historyRaw,err:=json.Marshal(history);require.NoError(t,err)
 // The hook must be attached before New seals BaseApp. The closure
 // receives the keeper after construction, before CometBFT InitChain.
 var schedule func(sdk.Context)error
 if phase=="source"{
  n.reviewInitHook=func(ctx sdk.Context)error{
   if schedule==nil{return fmt.Errorf("native test schedule not bound")}
   return schedule(ctx)
  }
 }
 require.NoError(t,withNativeReviewOptions(n,db,func(a *App)(retErr error){
  k,err:=money.New(n.key,a.BankKeeper,n.monetaryConfig());require.NoError(t,err)
  // Bind the bank inventory and existing monetary store export to the
  // committed identity. No claim completeness or capability proof is claimed.
  checkpoint:=func(q sdk.Context,height int64,root string)(monetary.NativeCheckpointReview,error){
   _,archivePin,err:=k.ExportStore(q);if err!=nil{return monetary.NativeCheckpointReview{},err}
   bank:=monetary.EVMNativeSnapshot{Supply:a.BankKeeper.GetSupply(q,"uinpi").Amount.String(),Balances:map[string]string{}}
   a.BankKeeper.IterateAllBalances(q,func(addr sdk.AccAddress,coin sdk.Coin)bool{
    if coin.Denom=="uinpi"&&coin.Amount.IsPositive(){bank.Balances[hex.EncodeToString(addr)]=coin.Amount.String()}
    return false
   })
   id:=monetary.NativeCheckpointIdentity{ChainID:nativeReleaseNetwork,GenesisHash:pin,AppHash:root,StateHeight:height}
   return monetary.NativeCheckpointReview{BankIdentity:id,ClaimsIdentity:id,State:monetary.NativePrecompileSnapshot{Bank:bank,ModuleStateHash:archivePin}},nil
  }
  if phase=="source"{
   require.Zero(t,a.LastBlockHeight())
   schedule=func(ctx sdk.Context)error{
    ctx.KVStore(historyKey).Set(upgradeOwnerArchiveKey,historyRaw)
    return a.UpgradeKeeper.ScheduleUpgrade(ctx,upgradetypes.Plan{Name:nativeUpgradePlan,Height:nativeUpgradeHeight})
   }
  }else{
   require.Equal(t,prior.Height,a.LastBlockHeight());require.Equal(t,prior.AppHash,hex.EncodeToString(a.LastCommitID().Hash))
   q,err:=a.CreateQueryContext(prior.Height,false);require.NoError(t,err);q=q.WithChainID(nativeReleaseNetwork)
   before,err:=k.VerifyBlockSettlement(q);require.NoError(t,err);require.Equal(t,prior.Settlement,before)
   observed,err:=checkpoint(q,prior.Height,prior.AppHash);require.NoError(t,err)
   require.NoError(t,monetary.VerifyNativeCheckpoint(observed,observed.BankIdentity,prior.CheckpointPin))
   versions,err:=a.UpgradeKeeper.GetModuleVersionMap(q);require.NoError(t,err);require.Equal(t,prior.Versions,map[string]uint64(versions))
   if phase=="successor"{
    require.Equal(t,nativeUpgradeHeight-1,prior.Height)
    plan,err:=a.UpgradeKeeper.GetUpgradePlan(q);require.NoError(t,err)
    require.Equal(t,nativeUpgradePlan,plan.Name);require.Equal(t,nativeUpgradeHeight,plan.Height)
    require.Error(t,k.RequireStateV2(q))
   }else{require.NoError(t,k.RequireStateV2(q))}
   require.NoError(t,installNativeUpgradeReview(a,k))
  }
  ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
  node,err:=cmtnode.NewNodeWithContext(ctx,cfg,pv,nk,proxy.NewLocalClientCreator(server.NewCometABCIWrapper(a)),
   cmtnode.DefaultGenesisDocProviderFunc(cfg),cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewNopLogger())
  if err!=nil{return err}
  if err=node.Start();err!=nil{return err}
  stopped:=false
  defer func(){if !stopped{if e:=node.Stop();retErr==nil&&e!=nil{retErr=e}}}()
  rpc:=cmtlocal.New(node)
  target:=nativeUpgradeHeight-1
  if phase=="successor"{target=nativeUpgradeHeight+2}
  if phase=="reopen"{target=prior.Height+2}
  if err=waitNativeHeight(ctx,rpc,target);err!=nil{return err}
  if phase!="source"{
   p,err:=daemonPoint(ctx,a,rpc,prior.Point.Height,vals);if err!=nil{return err}
   require.Equal(t,prior.Point,p,"old signed checkpoint changed after binary switch")
   verifyUpgradeOwnerHistory(t,ctx,a,p,history)
  }
  point,err:=daemonPoint(ctx,a,rpc,target-1,vals);if err!=nil{return err}
  verifyUpgradeOwnerHistory(t,ctx,a,point,history)
  // daemonPoint already verifies both signed headers and three monetary
  // memberships. Bind the historical observation to that exact state.
  historical,err:=a.CreateQueryContext(point.Height,false);require.NoError(t,err)
  historical=historical.WithChainID(nativeReleaseNetwork)
  signed,err:=checkpoint(historical,point.Height,point.AppHash);require.NoError(t,err)
  signedPin,err:=monetary.NativeCheckpointPin(signed);require.NoError(t,err)
  identity:=monetary.NativeCheckpointIdentity{ChainID:nativeReleaseNetwork,GenesisHash:pin,StateHeight:point.Height,AppHash:point.AppHash}
  rarityAddr:=hex.EncodeToString(authtypes.NewModuleAddress(money.ModuleName+"_rarity"))
  require.NoError(t,monetary.ReviewNativeCheckpointMonetary(signed,identity,signedPin,point.Settlement.ActualSupply.String(),rarityAddr,point.Settlement.RarityReserve.String()))
  wrongIdentity:=identity;wrongIdentity.StateHeight++
  require.Error(t,monetary.ReviewNativeCheckpointMonetary(signed,wrongIdentity,signedPin,point.Settlement.ActualSupply.String(),rarityAddr,point.Settlement.RarityReserve.String()))

  if err=node.Stop();err!=nil{return err};stopped=true
  height:=a.LastBlockHeight()
  require.GreaterOrEqual(t,height,target)
  if phase=="source"{require.Equal(t,nativeUpgradeHeight-1,height,"source crossed scheduled boundary")}
  q,err:=a.CreateQueryContext(height,false);require.NoError(t,err);q=q.WithChainID(nativeReleaseNetwork)
  settlement,err:=k.VerifyBlockSettlement(q);require.NoError(t,err)
  versions,err:=a.UpgradeKeeper.GetModuleVersionMap(q);require.NoError(t,err)
  done,err:=a.UpgradeKeeper.GetDoneHeight(q,nativeUpgradePlan);require.NoError(t,err)
  if phase=="source"{
   require.Equal(t,uint64(1),versions[money.ModuleName]);require.Zero(t,done)
   require.Error(t,k.RequireStateV2(q))
  }else{
   require.Equal(t,uint64(2),versions[money.ModuleName]);require.Equal(t,nativeUpgradeHeight,done)
   require.NoError(t,k.RequireStateV2(q))
   want:=make(map[string]uint64,len(prior.Versions));for name,v:=range prior.Versions{want[name]=v};want[money.ModuleName]=2
   require.Equal(t,want,map[string]uint64(versions))
   unit:=sdkmath.NewInt(1000000000000000000);delta:=height-prior.Height
   require.Equal(t,unit.MulRaw(100*delta),settlement.Gross.Sub(prior.Settlement.Gross))
   require.Equal(t,unit.MulRaw(90*delta),settlement.Net.Sub(prior.Settlement.Net))
   require.Equal(t,unit.MulRaw(10*delta),settlement.RegularBurned.Sub(prior.Settlement.RegularBurned))
   require.Equal(t,unit.MulRaw(2*delta),settlement.RarityReserve.Sub(prior.Settlement.RarityReserve))
   require.Equal(t,prior.Settlement.ExternalBurned,settlement.ExternalBurned)
   counters:=func(s money.BlockSettlement)monetary.NativeMonetaryCounters{
    return monetary.NativeMonetaryCounters{Gross:s.Gross.String(),RegularBurned:s.RegularBurned.String(),ExternalBurned:s.ExternalBurned.String(),Supply:s.ActualSupply.String(),RarityReserve:s.RarityReserve.String()}
   }
   expectedDelta:=monetary.NativeMonetaryCounters{Gross:unit.MulRaw(100*delta).String(),RegularBurned:unit.MulRaw(10*delta).String(),ExternalBurned:"0",Supply:unit.MulRaw(90*delta).String(),RarityReserve:unit.MulRaw(2*delta).String()}
   require.NoError(t,monetary.ReviewNativeMigrationDelta(counters(prior.Settlement),counters(settlement),expectedDelta))

  }
  require.Equal(t,money.GenesisRoot,point.GenesisRoot)
  require.Equal(t,3,point.MonetaryMembershipsVerified)
  observed,err:=checkpoint(q,height,hex.EncodeToString(a.LastCommitID().Hash));require.NoError(t,err)
  checkpointPin,err:=monetary.NativeCheckpointPin(observed);require.NoError(t,err)
  snapshot=nativeUpgradeSnapshot{pin,string(nk.ID()),hex.EncodeToString(pub.Address()),nativeUpgradeRole,binary,
   os.Getpid(),height,privval.LoadFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile()).LastSignState.Height,done,
   hex.EncodeToString(a.LastCommitID().Hash),checkpointPin,versions,point,settlement,history,point.Height}
  require.GreaterOrEqual(t,snapshot.SigningHeight,height)
  return nil
 },func(b *baseapp.BaseApp){b.MountStores(historyKey)}))
 after,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,err);require.True(t,bytes.Equal(raw,after))
 encoded,err:=json.Marshal(snapshot);require.NoError(t,err)
 require.NoError(t,localExclusive(filepath.Join(home,phase+".json"),encoded))
 t.Log(fmt.Sprintf("native upgrade %s height=%d done=%d binary=%s",phase,snapshot.Height,snapshot.DoneHeight,snapshot.BinarySHA256))
}
