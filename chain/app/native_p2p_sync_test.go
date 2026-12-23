//go:build native_network_review

package app

import(
 "bytes"
 "context"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "net"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync/atomic"
 "testing"
 "time"

 abci "github.com/cometbft/cometbft/abci/types"
 cmtcfg "github.com/cometbft/cometbft/config"
 cmtlog "github.com/cometbft/cometbft/libs/log"
 cmtnode "github.com/cometbft/cometbft/node"
 "github.com/cometbft/cometbft/p2p"
 "github.com/cometbft/cometbft/privval"
 "github.com/cometbft/cometbft/proxy"
 cmtlocal "github.com/cometbft/cometbft/rpc/client/local"
 cmttypes "github.com/cometbft/cometbft/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/server"
 "github.com/cosmos/cosmos-sdk/store/v2/snapshots"
 snapshottypes "github.com/cosmos/cosmos-sdk/store/v2/snapshots/types"
 "github.com/stretchr/testify/require"
)

type nativeSyncProvider struct{ Snapshot,After nativeDaemonPoint }

func networkSnapshotOption(t *testing.T,home string)func(*baseapp.BaseApp){
 t.Helper()
 dir:=filepath.Join(home,"network-snapshots")
 require.NoError(t,os.Mkdir(dir,0700))
 db,err:=dbm.NewGoLevelDB("metadata",dir,nil);require.NoError(t,err)
 store,err:=snapshots.NewStore(db,dir);require.NoError(t,err)
 return baseapp.SetSnapshot(store,snapshottypes.NewSnapshotOptions(0,0))
}

// Instrument only the follower's real ABCI interface. No direct import,
// no source DB copies, no fabricated success marker. InitChain is forbidden
// so ordinary replay from Genesis cannot satisfy this test.
type nativeFollowerABCI struct{
 abci.Application
 height int64
 root []byte
 restored atomic.Bool
 chunks atomic.Uint32
}
func(a *nativeFollowerABCI) InitChain(context.Context,*abci.RequestInitChain)(*abci.ResponseInitChain,error){
 return nil,fmt.Errorf("native follower must use P2P state sync, not InitChain")
}
func(a *nativeFollowerABCI) OfferSnapshot(ctx context.Context,r *abci.RequestOfferSnapshot)(*abci.ResponseOfferSnapshot,error){
 if r.Snapshot==nil||r.Snapshot.Height!=uint64(a.height)||!bytes.Equal(r.AppHash,a.root)||
  r.Snapshot.Chunks==0||r.Snapshot.Chunks>64{return &abci.ResponseOfferSnapshot{Result:abci.ResponseOfferSnapshot_REJECT},nil}
 return a.Application.OfferSnapshot(ctx,r)
}
func(a *nativeFollowerABCI) ApplySnapshotChunk(ctx context.Context,r *abci.RequestApplySnapshotChunk)(*abci.ResponseApplySnapshotChunk,error){
 out,err:=a.Application.ApplySnapshotChunk(ctx,r)
 if err!=nil||out.Result!=abci.ResponseApplySnapshotChunk_ACCEPT{return out,err}
 a.chunks.Add(1)
 info,err:=a.Application.Info(ctx,&abci.RequestInfo{});if err!=nil{return nil,err}
 if info.LastBlockHeight==a.height{
  if !bytes.Equal(info.LastBlockAppHash,a.root){return nil,fmt.Errorf("restored P2P AppHash differs")}
  a.restored.Store(true)
 }
 return out,nil
}

// Four fresh provider processes and a fifth, non-voting follower. Only
// the common public Genesis file is copied. Comet's built-in light-client
// provider obtains its trusted state from two loopback RPC witnesses,
// while the snapshot chunks arrive through its P2P reactor.
func TestRegularNativeP2PStateSync(t *testing.T){
 root,err:=os.MkdirTemp("","inpinity-native-network-review-");require.NoError(t,err)
 defer os.RemoveAll(root)
 root,err=filepath.EvalSymlinks(root);require.NoError(t,err)
 spec:=networkReviewSpec{Root:root,Phase:1,Target:4,SnapshotHeight:10}
 listeners:=[]net.Listener{}
 port:=func()int{
  l,err:=net.Listen("tcp","127.0.0.1:0");require.NoError(t,err)
  listeners=append(listeners,l);t.Cleanup(func(){l.Close()});return l.Addr().(*net.TCPAddr).Port
 }
 validators:=[]cmttypes.GenesisValidator{};list:=[]*cmttypes.Validator{}
 for i:=0;i<4;i++{
  spec.Ports=append(spec.Ports,port());spec.SyncRPCPorts=append(spec.SyncRPCPorts,port())
  cfg:=reviewNodeConfig(filepath.Join(root,fmt.Sprintf("node%d",i)));cmtcfg.EnsureRoot(cfg.RootDir)
  pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
  pub,err:=pv.GetPubKey();require.NoError(t,err)
  nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());require.NoError(t,err)
  validators=append(validators,cmttypes.GenesisValidator{Address:pub.Address(),PubKey:pub,Power:1})
  list=append(list,cmttypes.NewValidator(pub,1))
  spec.IDs=append(spec.IDs,string(nk.ID()));spec.Addresses=append(spec.Addresses,hex.EncodeToString(pub.Address()))
 }
 state,err:=nativeDaemonGenesisSet(validators,productionGenesisArtifactsDir(t));require.NoError(t,err)
 doc:=cmttypes.GenesisDoc{GenesisTime:time.Now().UTC(),ChainID:nativeReleaseNetwork,InitialHeight:1,
  ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:validators,AppState:state}
 require.NoError(t,doc.ValidateAndComplete())
 var genesis []byte
 for i:=0;i<4;i++{
  cfg:=reviewNodeConfig(filepath.Join(root,fmt.Sprintf("node%d",i)));require.NoError(t,doc.SaveAs(cfg.GenesisFile()))
  raw,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,err)
  if i==0{genesis=raw;spec.GenesisPin=reviewSHA(raw)}else{require.True(t,bytes.Equal(genesis,raw))}
 }
 for _,l:=range listeners{require.NoError(t,l.Close())}
 ctx,cancel:=context.WithTimeout(context.Background(),140*time.Second);defer cancel()
 exe,err:=os.Executable();require.NoError(t,err)
 type worker struct{cmd *exec.Cmd;done chan error;spec networkReviewSpec;log string}
 workers:=[]worker{}
 defer func(){
  for _,x:=range workers{_ = x.cmd.Process.Kill()}
 }()
 for i:=0;i<4;i++{
  sub:=spec;sub.Index=i;raw,err:=json.Marshal(sub);require.NoError(t,err)
  path:=reviewFile(sub,"worker.log");log,err:=os.Create(path);require.NoError(t,err)
  cmd:=exec.CommandContext(ctx,exe,"-test.run=^TestNativeNetworkReviewWorker$","-test.v","-test.timeout=155s")
  cmd.Env=append(os.Environ(),networkWorkerEnv+"=1","GOMAXPROCS=2");cmd.Stdin=bytes.NewReader(raw);cmd.Stdout=log;cmd.Stderr=log
  err=cmd.Start();log.Close();require.NoError(t,err)
  done:=make(chan error,1);go func(){done<-cmd.Wait()}()
  workers=append(workers,worker{cmd,done,sub,path})
 }
 read:=func(x worker,name string,v any){
  t.Helper()
  for{
   raw,err:=boundedReviewRead(reviewFile(x.spec,name),1024*1024)
   if err==nil{require.NoError(t,json.Unmarshal(raw,v));return}
   if !os.IsNotExist(err){require.NoError(t,err)}
   select{
   case err:=<-x.done:raw,_:=os.ReadFile(x.log);t.Fatalf("provider exited: %v\n%s",err,raw)
   case <-ctx.Done():t.Fatal(ctx.Err())
   case <-time.After(100*time.Millisecond):
   }
  }
 }
 witnesses:=[]nativeSyncWitness{};var reference nativeSyncProvider;var anchorPoint nativeDaemonPoint
 for i,x:=range workers{
  var o networkReviewObservation;read(x,"observation.json",&o)
  var p nativeSyncProvider;read(x,"snapshot.json",&p)
  var witness nativeSyncWitness;read(x,"sync-witness.json",&witness)
  require.Equal(t,spec.IDs[i],witness.NodeID);witnesses=append(witnesses,witness)
  if i==0{reference=p;anchorPoint=o.Point}else{require.Equal(t,reference,p);require.Equal(t,anchorPoint,o.Point)}
 }
 require.Equal(t,spec.SnapshotHeight,reference.Snapshot.Height);require.Equal(t,spec.SnapshotHeight+2,reference.After.Height)
 anchor,err:=nativeStateSyncAnchor(genesis,spec.GenesisPin,anchorPoint.Height+1,anchorPoint.FollowingBlockHash,witnesses,time.Now())
 require.NoError(t,err);require.Equal(t,anchorPoint.AppHash,anchor.AppHash)
 cfg:=reviewNodeConfig(filepath.Join(root,"follower"));cmtcfg.EnsureRoot(cfg.RootDir)
 require.NoError(t,os.WriteFile(cfg.GenesisFile(),genesis,0600))
 pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
 pub,err:=pv.GetPubKey();require.NoError(t,err);require.NotContains(t,spec.Addresses,hex.EncodeToString(pub.Address()))
 nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());require.NoError(t,err);require.NotContains(t,spec.IDs,string(nk.ID()))
 cfg.P2P.AllowDuplicateIP=true;cfg.P2P.AddrBookStrict=false
 peers:=[]string{};for i,id:=range spec.IDs{peers=append(peers,fmt.Sprintf("%s@127.0.0.1:%d",id,spec.Ports[i]))}
 cfg.P2P.PersistentPeers=strings.Join(peers,",")
 cfg.StateSync.Enable=true;cfg.StateSync.TrustHeight=anchor.TrustHeight;cfg.StateSync.TrustHash=anchor.TrustHash
 cfg.StateSync.TrustPeriod=time.Hour;cfg.StateSync.DiscoveryTime=5*time.Second;cfg.StateSync.MaxSnapshotChunks=64
 cfg.StateSync.RPCServers=[]string{fmt.Sprintf("http://127.0.0.1:%d",spec.SyncRPCPorts[0]),fmt.Sprintf("http://127.0.0.1:%d",spec.SyncRPCPorts[1])}
 require.NoError(t,cfg.ValidateBasic())
 db,err:=dbm.NewGoLevelDB("application",filepath.Join(cfg.RootDir,"data"),nil);require.NoError(t,err);defer db.Close()
 n,err:=newNativeReleaseOptions(cfg.RootDir);require.NoError(t,err)
 saved,err:=cmttypes.GenesisDocFromJSON(genesis);require.NoError(t,err);n.genesisPin=reviewSHA(saved.AppState)
 expected,err:=hex.DecodeString(reference.Snapshot.AppHash);require.NoError(t,err)
 var count uint32;var earliest int64
 require.NoError(t,withNativeReviewOptions(n,db,func(a *App)(retErr error){
  defer a.SnapshotManager().Close()
  require.Zero(t,a.LastBlockHeight())
  app:=&nativeFollowerABCI{Application:server.NewCometABCIWrapper(a),height:spec.SnapshotHeight,root:expected}
  node,err:=cmtnode.NewNodeWithContext(ctx,cfg,pv,nk,proxy.NewLocalClientCreator(app),
   cmtnode.DefaultGenesisDocProviderFunc(cfg),cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewNopLogger())
  if err!=nil{return err};if err=node.Start();err!=nil{return err}
  defer func(){if e:=node.Stop();retErr==nil&&e!=nil{retErr=e}}()
  rpc:=cmtlocal.New(node)
  if err=waitNativeHeight(ctx,rpc,reference.After.Height+2);err!=nil{return err}
  require.True(t,app.restored.Load(),"real P2P snapshot application not observed")
  count=app.chunks.Load();require.Positive(t,count)
  status,err:=rpc.Status(ctx);if err!=nil{return err}
  require.Zero(t,status.ValidatorInfo.VotingPower);earliest=status.SyncInfo.EarliestBlockHeight;require.Greater(t,earliest,int64(1))
  point,err:=daemonPoint(ctx,a,rpc,reference.After.Height,cmttypes.NewValidatorSet(list));if err!=nil{return err}
  require.Equal(t,reference.After,point,"post-snapshot native state differs")
  return nil
 },networkSnapshotOption(t,cfg.RootDir)))
 require.Zero(t,privval.LoadFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile()).LastSignState.Height)
 for _,x:=range workers{require.NoError(t,os.WriteFile(reviewFile(x.spec,"stop"),[]byte("stop"),0600))}
 for _,x:=range workers{
  select{case err:=<-x.done:require.NoError(t,err);case <-ctx.Done():t.Fatal(ctx.Err())}
 }
 report:=map[string]any{"schema":"inpinity.native-p2p-state-sync.review.v1","anchor":anchor,"snapshot":reference.Snapshot,
  "post_snapshot":reference.After,"accepted_chunks":count,"earliest_block":earliest,
  "follower_voting_power":0,"p2p_state_sync_verified":true,"independent_operators_authenticated":false,"production_authorized":false}
 raw,err:=json.Marshal(report);require.NoError(t,err);t.Log(string(raw))
}
