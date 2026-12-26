//go:build native_network_review

package app

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"

 sdkmath "cosmossdk.io/math"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 sdk "github.com/cosmos/cosmos-sdk/types"
 cmtcfg "github.com/cometbft/cometbft/config"
 cmtlog "github.com/cometbft/cometbft/libs/log"
 cmtjson "github.com/cometbft/cometbft/libs/json"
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
 upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const networkWorkerEnv="INPINITY_DISPOSABLE_NATIVE_WORKER"

type networkReviewSpec struct{
 Root,GenesisPin,Network string
 IDs,Addresses []string
 Ports []int
 Index,Phase int
 Target int64
 Prior *nativeDaemonPoint
 SnapshotHeight int64
 SyncRPCPorts []int
 UpgradeHeight int64 `json:",omitempty"`
 UpgradeBinarySHA string `json:",omitempty"`
 PriorOwnerHistory *upgradeOwnerHistory `json:",omitempty"`
}
type networkReviewObservation struct{
 NodeID,ValidatorAddress,GenesisPin string
 PID,Phase int
 Point nativeDaemonPoint
 PriorReverified bool
 OwnerHistory *upgradeOwnerHistory `json:",omitempty"`
 UpgradeVersion uint64 `json:",omitempty"`
 UpgradeDoneHeight int64 `json:",omitempty"`
 BinarySHA, BinaryRole string `json:",omitempty"`
}
type networkReviewExit struct{ Height int64 }
type networkReviewHeartbeat struct{ Height,Tick int64 }

// The worker exists only in this explicitly tagged test binary. It never
// accepts a user home, external network endpoints, or an imported signer.
func networkReviewChain(s networkReviewSpec)string{if s.Network==""{return nativeReleaseNetwork};return s.Network}
func workerConfig(s networkReviewSpec)(*cmtcfg.Config,error){
 if s.Network!=""&&!nativeTestnetReviewPattern.MatchString(s.Network){return nil,fmt.Errorf("invalid testnet review network")}
 temp,err:=filepath.EvalSymlinks(os.TempDir());if err!=nil{return nil,err}
 real,err:=filepath.EvalSymlinks(s.Root)
 if err!=nil||real!=s.Root||filepath.Dir(real)!=temp||!strings.HasPrefix(filepath.Base(real),"inpinity-native-network-review-"){
  return nil,fmt.Errorf("disposable network root required")
 }
 info,err:=os.Stat(real);if err!=nil||!info.IsDir()||info.Mode().Perm()!=0700{return nil,fmt.Errorf("private network root required")}
 if len(s.IDs)!=4||len(s.Addresses)!=4||len(s.Ports)!=4||s.Index<0||s.Index>=4||
  (s.Phase<1||s.Phase>3)||s.Target<2||s.Target>200||
  (s.Phase==1&&s.Prior!=nil)||(s.Phase>1&&(s.Prior==nil||s.Prior.Height>=s.Target)){
  return nil,fmt.Errorf("invalid network review inventory")
 }
 if s.UpgradeHeight!=0{
  if s.UpgradeHeight!=30||s.Network==""||s.SnapshotHeight!=0||!localPinPattern.MatchString(s.UpgradeBinarySHA)||
   (s.Phase==1&&(s.PriorOwnerHistory!=nil||s.Target>=s.UpgradeHeight-2||networkUpgradeRole!="source-v1"))||
   (s.Phase>1&&(s.PriorOwnerHistory==nil||s.Target<=s.UpgradeHeight||networkUpgradeRole!="successor-v2")){return nil,fmt.Errorf("private economic upgrade inventory")}
 }else if s.UpgradeBinarySHA!=""||s.PriorOwnerHistory!=nil{return nil,fmt.Errorf("unexpected upgrade inputs")}
 seenID,seenAddr,seenPort:=map[string]bool{},map[string]bool{},map[int]bool{}
 for i,id:=range s.IDs{
  raw,e:=hex.DecodeString(id);addr,e2:=hex.DecodeString(s.Addresses[i])
  if e!=nil||e2!=nil||len(raw)!=20||len(addr)!=20||hex.EncodeToString(raw)!=id||
   hex.EncodeToString(addr)!=s.Addresses[i]||seenID[id]||seenAddr[s.Addresses[i]]||
   s.Ports[i]<1024||s.Ports[i]>65535||seenPort[s.Ports[i]]{return nil,fmt.Errorf("invalid peer inventory")}
  seenID[id]=true;seenAddr[s.Addresses[i]]=true;seenPort[s.Ports[i]]=true
 }
 if s.SnapshotHeight!=0||len(s.SyncRPCPorts)!=0{
  if s.Phase!=1||s.Target!=4||s.SnapshotHeight!=10||len(s.SyncRPCPorts)!=4{return nil,fmt.Errorf("invalid snapshot provider fixture")}
  for _,port:=range s.SyncRPCPorts{
   if port<1024||port>65535||seenPort[port]{return nil,fmt.Errorf("invalid snapshot RPC port")};seenPort[port]=true
  }
 }
 home:=filepath.Join(real,fmt.Sprintf("node%d",s.Index))
 for _,path:=range []string{home,filepath.Join(home,"config"),filepath.Join(home,"data")}{
  resolved,e:=filepath.EvalSymlinks(path);if e!=nil||resolved!=path{return nil,fmt.Errorf("invalid disposable home")}
 }
 cfg:=reviewNodeConfig(home)
 cfg.P2P.ListenAddress=fmt.Sprintf("tcp://127.0.0.1:%d",s.Ports[s.Index])
 cfg.P2P.AllowDuplicateIP=true;cfg.P2P.AddrBookStrict=false
 cfg.Consensus.TimeoutCommit=time.Second
 peers:=[]string{}
 for i,id:=range s.IDs{if i!=s.Index{peers=append(peers,fmt.Sprintf("%s@127.0.0.1:%d",id,s.Ports[i]))}}
 cfg.P2P.PersistentPeers=strings.Join(peers,",")
 if s.SnapshotHeight!=0{cfg.RPC.ListenAddress=fmt.Sprintf("tcp://127.0.0.1:%d",s.SyncRPCPorts[s.Index])}
 return cfg,cfg.ValidateBasic()
}
func reviewFile(s networkReviewSpec,name string)string{
 return filepath.Join(s.Root,fmt.Sprintf("phase%d-node%d-%s",s.Phase,s.Index,name))
}
func writeReviewFile(path string,v any)error{
 raw,err:=json.Marshal(v);if err!=nil{return err}
 tmp:=path+".tmp"
 if err=os.WriteFile(tmp,raw,0600);err!=nil{return err}
 return os.Rename(tmp,path)
}

func TestNativeNetworkReviewWorker(t *testing.T){
 if os.Getenv(networkWorkerEnv)!="1"{t.Skip("only disposable child process")}
 raw,err:=io.ReadAll(io.LimitReader(os.Stdin,65537));require.NoError(t,err);require.LessOrEqual(t,len(raw),65536)
 var s networkReviewSpec
 require.NoError(t,json.Unmarshal(raw,&s))
 cfg,err:=workerConfig(s);require.NoError(t,err)
 genesisBytes,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,err)
 require.Equal(t,s.GenesisPin,reviewSHA(genesisBytes))
 doc,err:=cmttypes.GenesisDocFromJSON(genesisBytes);require.NoError(t,err)
 require.Equal(t,networkReviewChain(s),doc.ChainID);require.Equal(t,int64(1),doc.InitialHeight);require.Len(t,doc.Validators,4)
 list:=[]*cmttypes.Validator{}
 seen:=map[string]bool{}
 for _,v:=range doc.Validators{
  require.Equal(t,int64(1),v.Power);address:=hex.EncodeToString(v.PubKey.Address())
  require.Contains(t,s.Addresses,address);require.False(t,seen[address]);seen[address]=true
  list=append(list,cmttypes.NewValidator(v.PubKey,v.Power))
 }
 vals:=cmttypes.NewValidatorSet(list)
 for _,file:=range []string{cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile(),cfg.NodeKeyFile()}{
  info,err:=os.Lstat(file);require.NoError(t,err);require.True(t,info.Mode().IsRegular())
 }
 signer:=privval.LoadFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile())
 pub,err:=signer.GetPubKey();require.NoError(t,err);require.Equal(t,s.Addresses[s.Index],hex.EncodeToString(pub.Address()))
 nk,err:=p2p.LoadNodeKey(cfg.NodeKeyFile());require.NoError(t,err);require.Equal(t,s.IDs[s.Index],string(nk.ID()))
 db,err:=dbm.NewGoLevelDB("application",filepath.Join(cfg.RootDir,"data"),nil);require.NoError(t,err);defer db.Close()
 n,err:=newNativeReleaseOptions(cfg.RootDir);require.NoError(t,err);n.genesisPin=reviewSHA(doc.AppState);n.network=doc.ChainID
 var options []func(*baseapp.BaseApp)
 const upgradePlan="native-four-owner-monetary-v2-review"
 var history upgradeOwnerHistory
 var binary string
 var schedule func(sdk.Context)error
 if s.UpgradeHeight!=0{
  binary,err=executablePin();require.NoError(t,err);require.Equal(t,s.UpgradeBinarySHA,binary)
  var prior upgradeOwnerHistory
  if s.PriorOwnerHistory!=nil{prior=*s.PriorOwnerHistory}
  history=prepareUpgradeOwnerHistory(t,cfg.RootDir,s.GenesisPin,doc.ChainID,s.Phase==1,prior)
  key:=storetypes.NewKVStoreKey(upgradeOwnerArchiveStore)
  options=append(options,func(b *baseapp.BaseApp){b.MountStores(key)})
  if s.Phase==1{
   encoded,e:=json.Marshal(history);require.NoError(t,e)
   // Bind the keeper after construction, but before InitChain.
   n.reviewInitHook=func(ctx sdk.Context)error{
    if schedule==nil{return fmt.Errorf("four-validator schedule unbound")}
    ctx.KVStore(key).Set(upgradeOwnerArchiveKey,encoded)
    return schedule(ctx)
   }
  }
 }
 if s.SnapshotHeight!=0{options=append(options,networkSnapshotOption(t,cfg.RootDir))}
 require.NoError(t,withNativeReviewOptions(n,db,func(a *App)(retErr error){
  if s.SnapshotHeight!=0{defer a.SnapshotManager().Close()}
  if s.Phase==1&&a.LastBlockHeight()!=0||s.Phase>1&&a.LastBlockHeight()<s.Prior.Height{
   return fmt.Errorf("unexpected worker database height")
  }
  if s.UpgradeHeight!=0{
   k,e:=money.New(n.key,a.BankKeeper,n.monetaryConfig());require.NoError(t,e)
   if s.Phase==1{
    schedule=func(ctx sdk.Context)error{return a.UpgradeKeeper.ScheduleUpgrade(ctx,upgradetypes.Plan{Name:upgradePlan,Height:s.UpgradeHeight})}
   }else{
    q,e:=a.CreateQueryContext(a.LastBlockHeight(),false);require.NoError(t,e);q=q.WithChainID(doc.ChainID)
    if a.LastBlockHeight()<s.UpgradeHeight{
     plan,e:=a.UpgradeKeeper.GetUpgradePlan(q);require.NoError(t,e);require.Equal(t,upgradePlan,plan.Name);require.Equal(t,s.UpgradeHeight,plan.Height);require.Error(t,k.RequireStateV2(q))
    }else{require.NoError(t,k.RequireStateV2(q))}
    require.NoError(t,installNetworkEconomicUpgrade(a,k,s.UpgradeHeight,upgradePlan))
   }
  }
  budget:=100*time.Second;if s.SnapshotHeight!=0{budget=150*time.Second}
  ctx,cancel:=context.WithTimeout(context.Background(),budget);defer cancel()
  node,err:=cmtnode.NewNodeWithContext(ctx,cfg,signer,nk,
   proxy.NewLocalClientCreator(server.NewCometABCIWrapper(a)),cmtnode.DefaultGenesisDocProviderFunc(cfg),
   cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewNopLogger())
  if err!=nil{return err}
  if err=node.Start();err!=nil{return err}
  stopped:=false
  defer func(){if !stopped{if e:=node.Stop();retErr==nil&&e!=nil{retErr=e}}}()
  rpc:=cmtlocal.New(node)
  if err=waitNativeHeight(ctx,rpc,s.Target+2,doc.ChainID);err!=nil{return err}
  if s.Prior!=nil{
   prior,err:=daemonPoint(ctx,a,rpc,s.Prior.Height,vals);if err!=nil{return err}
   require.Equal(t,*s.Prior,prior,"historical state changed on process restart")
   if s.UpgradeHeight!=0{verifyUpgradeOwnerHistory(t,ctx,a,prior,history)}
  }
  point,err:=daemonPoint(ctx,a,rpc,s.Target,vals);if err!=nil{return err}
  observation:=networkReviewObservation{NodeID:s.IDs[s.Index],ValidatorAddress:s.Addresses[s.Index],GenesisPin:s.GenesisPin,PID:os.Getpid(),Phase:s.Phase,Point:point,PriorReverified:s.Prior!=nil}
  if s.UpgradeHeight!=0{
   verifyUpgradeOwnerHistory(t,ctx,a,point,history)
   q,e:=a.CreateQueryContext(point.Height,false);require.NoError(t,e);q=q.WithChainID(doc.ChainID)
   versions,e:=a.UpgradeKeeper.GetModuleVersionMap(q);require.NoError(t,e)
   done,e:=a.UpgradeKeeper.GetDoneHeight(q,upgradePlan);require.NoError(t,e)
   observation.OwnerHistory=&history;observation.UpgradeVersion=versions[money.ModuleName];observation.UpgradeDoneHeight=done;observation.BinarySHA=binary;observation.BinaryRole=networkUpgradeRole
   if s.Phase==1{require.EqualValues(t,1,observation.UpgradeVersion);require.Zero(t,done)}else{require.EqualValues(t,2,observation.UpgradeVersion);require.Equal(t,s.UpgradeHeight,done)}
  }
  // Export the actual signed successor, not a reported AppHash alone.
  following:=s.Target+1
  commit,err:=rpc.Commit(ctx,&following);if err!=nil{return err}
  signed,err:=cmtjson.Marshal(commit.SignedHeader);if err!=nil{return err}
  if err=writeReviewFile(reviewFile(s,"sync-witness.json"),nativeSyncWitness{s.IDs[s.Index],signed});err!=nil{return err}
  if s.SnapshotHeight!=0{
   if err=waitNativeHeight(ctx,rpc,s.SnapshotHeight+4,doc.ChainID);err!=nil{return err}
   snap,err:=daemonPoint(ctx,a,rpc,s.SnapshotHeight,vals);if err!=nil{return err}
   next,err:=daemonPoint(ctx,a,rpc,s.SnapshotHeight+2,vals);if err!=nil{return err}
   if _,err=a.SnapshotManager().Create(uint64(s.SnapshotHeight));err!=nil{return err}
   if err=writeReviewFile(reviewFile(s,"snapshot.json"),nativeSyncProvider{snap,next});err!=nil{return err}
  }
  if err=writeReviewFile(reviewFile(s,"observation.json"),observation);err!=nil{return err}
  ticker:=time.NewTicker(100*time.Millisecond);defer ticker.Stop()
  tick:=int64(0)
  for{
   tick++
   status,err:=rpc.Status(ctx);if err!=nil{return err}
   if err=writeReviewFile(reviewFile(s,"heartbeat.json"),networkReviewHeartbeat{status.SyncInfo.LatestBlockHeight,tick});err!=nil{return err}
   _,err=os.Stat(reviewFile(s,"stop"))
   if err==nil{break}
   if !os.IsNotExist(err){return err}
   select{case <-ctx.Done():return ctx.Err();case <-ticker.C:}
  }
  err=node.Stop();stopped=true;if err!=nil{return err}
  return writeReviewFile(reviewFile(s,"exit.json"),networkReviewExit{a.LastBlockHeight()})
 },options...))
}

func TestRegularNativeFourProcessNetwork(t *testing.T){
 root,err:=os.MkdirTemp("","inpinity-native-network-review-");require.NoError(t,err)
 t.Cleanup(func(){os.RemoveAll(root)})
 root,err=filepath.EvalSymlinks(root);require.NoError(t,err)
 specs:=networkReviewSpec{Root:root,Phase:1,Target:2,Network:"inpinity-testnet-review-"+reviewSHA([]byte(root))[:12]}
 spec:=NativeTestnetGenesisSpec{Network:specs.Network,GenesisTime:time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)}
 listeners:=[]net.Listener{}
 for i:=0;i<4;i++{
  listener,err:=net.Listen("tcp","127.0.0.1:0");require.NoError(t,err);listeners=append(listeners,listener)
  t.Cleanup(func(){listener.Close()})
  specs.Ports=append(specs.Ports,listener.Addr().(*net.TCPAddr).Port)
  cfg:=reviewNodeConfig(filepath.Join(root,fmt.Sprintf("node%d",i)));cmtcfg.EnsureRoot(cfg.RootDir)
  pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
  pub,err:=pv.GetPubKey();require.NoError(t,err)
  nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());require.NoError(t,err)
  account:=sdk.AccAddress(secp256k1.GenPrivKey().PubKey().Address())
  spec.Validators=append(spec.Validators,NativeTestnetPublicValidator{ConsensusKey:hex.EncodeToString(pub.Bytes()),Account:account.String()})
  specs.IDs=append(specs.IDs,string(nk.ID()));specs.Addresses=append(specs.Addresses,hex.EncodeToString(pub.Address()))
 }
 genesisBytes,err:=BuildNativeTestnetGenesis(spec,productionGenesisArtifactsDir(t));require.NoError(t,err)
 reversed:=spec;reversed.Validators=append([]NativeTestnetPublicValidator(nil),spec.Validators...)
 for i,j:=0,len(reversed.Validators)-1;i<j;i,j=i+1,j-1{reversed.Validators[i],reversed.Validators[j]=reversed.Validators[j],reversed.Validators[i]}
 same,err:=BuildNativeTestnetGenesis(reversed,productionGenesisArtifactsDir(t));require.NoError(t,err);require.Equal(t,genesisBytes,same)
 accounts,err:=InspectNativeGenesisAccounts(genesisBytes);require.NoError(t,err)
 require.Equal(t,"44000000000000000000",accounts.Supply);require.Equal(t,"4000000000000000000",accounts.Bonded)
 require.Equal(t,4,accounts.Accounts);require.Equal(t,4,accounts.Validators)
 bad:=spec;bad.Network="inpinity-pyramid-1";_,err=BuildNativeTestnetGenesis(bad,productionGenesisArtifactsDir(t));require.Error(t,err)
 bad=spec;bad.Validators=append([]NativeTestnetPublicValidator(nil),spec.Validators...);bad.Validators[1].Account=bad.Validators[0].Account
 _,err=BuildNativeTestnetGenesis(bad,productionGenesisArtifactsDir(t));require.Error(t,err)
 for i:=0;i<4;i++{
  cfg:=reviewNodeConfig(filepath.Join(root,fmt.Sprintf("node%d",i)))
  require.NoError(t,os.WriteFile(cfg.GenesisFile(),genesisBytes,0600))
  raw,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,err)
  if i==0{specs.GenesisPin=reviewSHA(raw)}else{require.Equal(t,specs.GenesisPin,reviewSHA(raw))}
 }
 for _,l:=range listeners{require.NoError(t,l.Close())}
 exe,err:=os.Executable();require.NoError(t,err)
 // Only an explicitly tagged source binary with a private freshly
 // built successor may select this mode. Ordinary network/snapshot
 // fixtures never mount the archive store or schedule an upgrade.
 successor:=os.Getenv("INPINITY_FOUR_UPGRADE_SUCCESSOR")
 var sourceSHA,successorSHA string
 if successor!=""{
  require.Equal(t,"source-v1",networkUpgradeRole)
  real,e:=filepath.EvalSymlinks(successor);require.NoError(t,e);require.Equal(t,real,successor)
  temp,e:=filepath.EvalSymlinks(os.TempDir());require.NoError(t,e)
  require.Equal(t,temp,filepath.Dir(filepath.Dir(real)));require.True(t,strings.HasPrefix(filepath.Base(filepath.Dir(real)),"inpinity-four-upgrade-build-"))
  info,e:=os.Lstat(real);require.NoError(t,e);require.True(t,info.Mode().IsRegular())
  require.Equal(t,filepath.Dir(real),filepath.Dir(exe))
  sourceSHA,e=executablePin();require.NoError(t,e)
  f,e:=os.Open(real);require.NoError(t,e)
  digest:=sha256.New();_,e=io.Copy(digest,f);closeErr:=f.Close();require.NoError(t,e);require.NoError(t,closeErr)
  successorSHA=hex.EncodeToString(digest.Sum(nil));require.NotEqual(t,sourceSHA,successorSHA)
  specs.UpgradeHeight=30;specs.UpgradeBinarySHA=sourceSHA
 }
 var threeProgress,twoHalt int64
 // A full stop and fresh process for every validator between phases.
 // Waiting for all reports before stopping avoids premature quorum loss.
 phase:=func(s networkReviewSpec)([]networkReviewObservation,int64){
  t.Helper()
  type child struct{cmd *exec.Cmd;done chan error;log string;spec networkReviewSpec}
  children:=[]child{}
  ctx,cancel:=context.WithTimeout(context.Background(),110*time.Second);defer cancel()
  for i:=0;i<4;i++{
   sub:=s;sub.Index=i
   raw,err:=json.Marshal(sub);require.NoError(t,err)
   logPath:=reviewFile(sub,"worker.log");f,err:=os.Create(logPath);require.NoError(t,err)
   workerBinary:=exe;if s.UpgradeHeight!=0&&s.Phase>1{workerBinary=successor}
   cmd:=exec.CommandContext(ctx,workerBinary,"-test.run=^TestNativeNetworkReviewWorker$","-test.v","-test.timeout=105s")
   cmd.Env=append(os.Environ(),networkWorkerEnv+"=1","GOMAXPROCS=2")
   cmd.Stdin=bytes.NewReader(raw);cmd.Stdout=f;cmd.Stderr=f
   err=cmd.Start();f.Close();require.NoError(t,err)
   done:=make(chan error,1)
   go func(){done<-cmd.Wait()}()
   children=append(children,child{cmd,done,logPath,sub})
  }
  defer func(){
   for _,c:=range children{if c.cmd.Process!=nil{_ = c.cmd.Process.Kill()}}
  }()
  fail:=func(c child,why any){raw,_:=os.ReadFile(c.log);t.Fatalf("native worker %d phase %d: %v\n%s",c.spec.Index,c.spec.Phase,why,raw)}
  observations:=make([]networkReviewObservation,4)
  for _,c:=range children{
   for{
    raw,err:=os.ReadFile(reviewFile(c.spec,"observation.json"))
    if err==nil{require.NoError(t,json.Unmarshal(raw,&observations[c.spec.Index]));break}
    if !os.IsNotExist(err){fail(c,err)}
    select{case e:=<-c.done:fail(c,e);case <-ctx.Done():fail(c,ctx.Err());case <-time.After(100*time.Millisecond):}
   }
   o:=observations[c.spec.Index]
   require.Equal(t,c.cmd.Process.Pid,o.PID);require.Equal(t,s.IDs[c.spec.Index],o.NodeID)
   require.Equal(t,s.Addresses[c.spec.Index],o.ValidatorAddress);require.Equal(t,s.GenesisPin,o.GenesisPin)
   require.Equal(t,s.Phase,o.Phase);require.Equal(t,s.Target,o.Point.Height)
   require.Equal(t,s.Phase>1,o.PriorReverified)
   require.Equal(t,3,o.Point.MonetaryMembershipsVerified)
   proof:=o.Point.IBC
   require.Equal(t,uint64(s.Target),proof.TrustedHeight)
   require.Equal(t,uint64(s.Target+1),proof.VerifiedHeight)
   require.Equal(t,3,proof.MembershipsVerified)
   require.Len(t,proof.LedgerSHA256,64)
   require.True(t,proof.HeaderUpdateVerified&&proof.InvalidSignatureRejected&&proof.AlteredRootRejected&&
    proof.WrongPathRejected&&proof.WrongValueRejected)
   require.False(t,proof.IndependentDestinationChain||proof.ProductionAuthorized)
   require.Equal(t,observations[0].Point,o.Point,"four peer historical observations diverged")
   if s.UpgradeHeight!=0{
    require.NotNil(t,o.OwnerHistory);require.Equal(t,observations[0].OwnerHistory,o.OwnerHistory)
    require.Equal(t,s.UpgradeBinarySHA,o.BinarySHA)
    if s.Phase==1{require.Equal(t,"source-v1",o.BinaryRole);require.EqualValues(t,1,o.UpgradeVersion);require.Zero(t,o.UpgradeDoneHeight)}else{require.Equal(t,"successor-v2",o.BinaryRole);require.EqualValues(t,2,o.UpgradeVersion);require.Equal(t,s.UpgradeHeight,o.UpgradeDoneHeight);require.Equal(t,s.PriorOwnerHistory,o.OwnerHistory)}
   }
  }
  maxHeight:=int64(0)
  signal:=func(c child){require.NoError(t,os.WriteFile(reviewFile(c.spec,"stop"),[]byte("stop"),0600))}
  exited:=func(c child)int64{
   select{case e:=<-c.done:if e!=nil{fail(c,e)};case <-ctx.Done():fail(c,ctx.Err())}
   raw,err:=os.ReadFile(reviewFile(c.spec,"exit.json"));require.NoError(t,err)
   var exit networkReviewExit;require.NoError(t,json.Unmarshal(raw,&exit))
   require.GreaterOrEqual(t,exit.Height,s.Target+2)
   if exit.Height>maxHeight{maxHeight=exit.Height};return exit.Height
  }
  heartbeat:=func(c child)networkReviewHeartbeat{
   for{
    raw,err:=os.ReadFile(reviewFile(c.spec,"heartbeat.json"))
    if err==nil{var hb networkReviewHeartbeat;require.NoError(t,json.Unmarshal(raw,&hb));return hb}
    if !os.IsNotExist(err){fail(c,err)}
    select{case e:=<-c.done:fail(c,e);case <-ctx.Done():fail(c,ctx.Err());case <-time.After(100*time.Millisecond):}
   }
  }
  if s.Phase==2{
   signal(children[3]);stoppedAt:=exited(children[3])
   for{
    min:=heartbeat(children[0]).Height
    for i:=1;i<3;i++{if h:=heartbeat(children[i]).Height;h<min{min=h}}
    if min>=stoppedAt+3{threeProgress=min-stoppedAt;break}
    select{case <-ctx.Done():t.Fatal("three-validator quorum did not progress");case <-time.After(200*time.Millisecond):}
   }
   signal(children[2]);exited(children[2])
   select{case <-ctx.Done():t.Fatal(ctx.Err());case <-time.After(4*time.Second):}
   a,b:=heartbeat(children[0]),heartbeat(children[1])
   select{case <-ctx.Done():t.Fatal(ctx.Err());case <-time.After(5*time.Second):}
   aa,bb:=heartbeat(children[0]),heartbeat(children[1])
   require.Greater(t,aa.Tick,a.Tick);require.Greater(t,bb.Tick,b.Tick)
   require.Equal(t,a.Height,aa.Height,"first survivor committed without quorum")
   require.Equal(t,b.Height,bb.Height,"second survivor committed without quorum")
   twoHalt=aa.Height;if bb.Height>twoHalt{twoHalt=bb.Height}
   for _,c:=range children[:2]{signal(c)}
   for _,c:=range children[:2]{exited(c)}
  }else{
   for _,c:=range children{signal(c)}
   for _,c:=range children{exited(c)}
  }
  return observations,maxHeight
 }
 before,last:=phase(specs)
 specs.Phase=2;specs.Target=last+3;specs.Prior=&before[0].Point
 if specs.UpgradeHeight!=0{require.Less(t,last,specs.UpgradeHeight);specs.Target=specs.UpgradeHeight+2;specs.UpgradeBinarySHA=successorSHA;specs.PriorOwnerHistory=before[0].OwnerHistory}
 after,outageLast:=phase(specs)
 specs.Phase=3;specs.Target=outageLast+3;specs.Prior=&after[0].Point
 if specs.UpgradeHeight!=0{specs.PriorOwnerHistory=after[0].OwnerHistory}
 recovered,_:=phase(specs)
 require.Positive(t,threeProgress);require.Positive(t,twoHalt)
 unit:=sdkmath.NewInt(1000000000000000000)
 delta:=specs.Target-before[0].Point.Height
 for i:=range before{
  require.NotEqual(t,before[i].PID,after[i].PID,"expected separate OS process")
  require.Equal(t,before[i].NodeID,after[i].NodeID)
  require.Equal(t,before[i].ValidatorAddress,after[i].ValidatorAddress)
 }
 p,q:=before[0].Point,recovered[0].Point
 require.Equal(t,money.GenesisRoot,p.GenesisRoot);require.Equal(t,p.GenesisRoot,q.GenesisRoot)
 require.Equal(t,uint64(p.Height-1),p.Settlement.Ordinal);require.Equal(t,uint64(q.Height-1),q.Settlement.Ordinal)
 require.Equal(t,unit.MulRaw(100*delta),q.Settlement.Gross.Sub(p.Settlement.Gross))
 require.Equal(t,unit.MulRaw(90*delta),q.Settlement.Net.Sub(p.Settlement.Net))
 require.Equal(t,unit.MulRaw(10*delta),q.Settlement.RegularBurned.Sub(p.Settlement.RegularBurned))
 require.Equal(t,unit.MulRaw(2*delta),q.Settlement.RarityReserve.Sub(p.Settlement.RarityReserve))
 require.True(t,q.Settlement.ExternalBurned.IsZero())
 // Derive a future P2P state-sync anchor from all four recovered
 // processes. Independently reverify the actual signatures against
 // the exact common Genesis and expected successor hash.
 genesis,err:=boundedReviewRead(filepath.Join(root,"node0","config","genesis.json"),64*1024*1024);require.NoError(t,err)
 witnesses:=[]nativeSyncWitness{}
 for i:=0;i<4;i++{
  sub:=specs;sub.Index=i
  raw,err:=boundedReviewRead(reviewFile(sub,"sync-witness.json"),256*1024);require.NoError(t,err)
  var witness nativeSyncWitness;require.NoError(t,json.Unmarshal(raw,&witness))
  require.Equal(t,specs.IDs[i],witness.NodeID);witnesses=append(witnesses,witness)
 }
 now:=time.Now()
 syncAnchor,err:=nativeStateSyncAnchor(genesis,specs.GenesisPin,q.Height+1,q.FollowingBlockHash,witnesses,now)
 require.NoError(t,err);require.Equal(t,q.AppHash,syncAnchor.AppHash)
 require.Equal(t,4,syncAnchor.Witnesses)
 _,err=nativeStateSyncAnchor(genesis,specs.GenesisPin,q.Height+1,q.FollowingBlockHash,[]nativeSyncWitness{witnesses[0],witnesses[0]},now);require.Error(t,err)
 _,err=nativeStateSyncAnchor(genesis,specs.GenesisPin,q.Height+1,strings.Repeat("0",64),witnesses,now);require.Error(t,err)
 _,err=nativeStateSyncAnchor(genesis,specs.GenesisPin,q.Height+1,q.FollowingBlockHash,witnesses,now.Add(2*time.Hour));require.Error(t,err)
 report:=map[string]any{"schema":"inpinity.native-four-process-review.v1","state_sync_anchor":syncAnchor,"genesis_sha256":specs.GenesisPin,
  "before":before,"outage_start":after,"after":recovered,"all_peers_agree":true,"all_processes_restarted":true,"public_spec_reproduced_exact_genesis":true,"genesis_account_review":accounts,"review_network":specs.Network,
  "three_validator_progress_blocks":threeProgress,"two_validator_halt_height":twoHalt,"halt_observation_seconds":5,
  "independent_operators_authenticated":false,"public_daemon_started":false,"production_authorized":false}
 if specs.UpgradeHeight!=0{report["owner_archive_upgrade_height"]=specs.UpgradeHeight;report["source_binary_sha256"]=sourceSHA;report["successor_binary_sha256"]=successorSHA;report["owner_archive_verified_all_phases"]=true}
 raw,err:=json.Marshal(report);require.NoError(t,err);t.Log(string(raw))
 if path:=os.Getenv("INPINITY_NATIVE_REVIEW_REPORT");path!=""{
  f,err:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);require.NoError(t,err)
  _,err=f.Write(raw);require.NoError(t,err);require.NoError(t,f.Close())
 }
}
