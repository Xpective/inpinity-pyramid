//go:build native_network_review

package app

import (
 "bytes"
 "context"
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
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const networkWorkerEnv="INPINITY_DISPOSABLE_NATIVE_WORKER"

type networkReviewSpec struct{
 Root,GenesisPin string
 IDs,Addresses []string
 Ports []int
 Index,Phase int
 Target int64
 Prior *nativeDaemonPoint
}
type networkReviewObservation struct{
 NodeID,ValidatorAddress,GenesisPin string
 PID,Phase int
 Point nativeDaemonPoint
 PriorReverified bool
}
type networkReviewExit struct{ Height int64 }

// The worker exists only in this explicitly tagged test binary. It never
// accepts a user home, external network endpoints, or an imported signer.
func workerConfig(s networkReviewSpec)(*cmtcfg.Config,error){
 temp,err:=filepath.EvalSymlinks(os.TempDir());if err!=nil{return nil,err}
 real,err:=filepath.EvalSymlinks(s.Root)
 if err!=nil||real!=s.Root||filepath.Dir(real)!=temp||!strings.HasPrefix(filepath.Base(real),"inpinity-native-network-review-"){
  return nil,fmt.Errorf("disposable network root required")
 }
 info,err:=os.Stat(real);if err!=nil||!info.IsDir()||info.Mode().Perm()!=0700{return nil,fmt.Errorf("private network root required")}
 if len(s.IDs)!=4||len(s.Addresses)!=4||len(s.Ports)!=4||s.Index<0||s.Index>=4||
  (s.Phase!=1&&s.Phase!=2)||s.Target<2||s.Target>200||
  (s.Phase==1&&s.Prior!=nil)||(s.Phase==2&&(s.Prior==nil||s.Prior.Height>=s.Target)){
  return nil,fmt.Errorf("invalid network review inventory")
 }
 seenID,seenAddr,seenPort:=map[string]bool{},map[string]bool{},map[int]bool{}
 for i,id:=range s.IDs{
  raw,e:=hex.DecodeString(id);addr,e2:=hex.DecodeString(s.Addresses[i])
  if e!=nil||e2!=nil||len(raw)!=20||len(addr)!=20||hex.EncodeToString(raw)!=id||
   hex.EncodeToString(addr)!=s.Addresses[i]||seenID[id]||seenAddr[s.Addresses[i]]||
   s.Ports[i]<1024||s.Ports[i]>65535||seenPort[s.Ports[i]]{return nil,fmt.Errorf("invalid peer inventory")}
  seenID[id]=true;seenAddr[s.Addresses[i]]=true;seenPort[s.Ports[i]]=true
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
 require.Equal(t,nativeReleaseNetwork,doc.ChainID);require.Equal(t,int64(1),doc.InitialHeight);require.Len(t,doc.Validators,4)
 list:=[]*cmttypes.Validator{}
 for i,v:=range doc.Validators{
  require.Equal(t,int64(1),v.Power);require.Equal(t,s.Addresses[i],hex.EncodeToString(v.PubKey.Address()))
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
 n,err:=newNativeReleaseOptions(cfg.RootDir);require.NoError(t,err);n.genesisPin=reviewSHA(doc.AppState)
 require.NoError(t,withNativeReviewOptions(n,db,func(a *App)(retErr error){
  if s.Phase==1&&a.LastBlockHeight()!=0||s.Phase==2&&a.LastBlockHeight()<s.Prior.Height{
   return fmt.Errorf("unexpected worker database height")
  }
  ctx,cancel:=context.WithTimeout(context.Background(),100*time.Second);defer cancel()
  node,err:=cmtnode.NewNodeWithContext(ctx,cfg,signer,nk,
   proxy.NewLocalClientCreator(server.NewCometABCIWrapper(a)),cmtnode.DefaultGenesisDocProviderFunc(cfg),
   cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewNopLogger())
  if err!=nil{return err}
  if err=node.Start();err!=nil{return err}
  stopped:=false
  defer func(){if !stopped{if e:=node.Stop();retErr==nil&&e!=nil{retErr=e}}}()
  rpc:=cmtlocal.New(node)
  if err=waitNativeHeight(ctx,rpc,s.Target+2);err!=nil{return err}
  if s.Prior!=nil{
   prior,err:=daemonPoint(ctx,a,rpc,s.Prior.Height,vals);if err!=nil{return err}
   require.Equal(t,*s.Prior,prior,"historical state changed on process restart")
  }
  point,err:=daemonPoint(ctx,a,rpc,s.Target,vals);if err!=nil{return err}
  observation:=networkReviewObservation{s.IDs[s.Index],s.Addresses[s.Index],s.GenesisPin,os.Getpid(),s.Phase,point,s.Prior!=nil}
  if err=writeReviewFile(reviewFile(s,"observation.json"),observation);err!=nil{return err}
  ticker:=time.NewTicker(100*time.Millisecond);defer ticker.Stop()
  for{
   _,err=os.Stat(reviewFile(s,"stop"))
   if err==nil{break}
   if !os.IsNotExist(err){return err}
   select{case <-ctx.Done():return ctx.Err();case <-ticker.C:}
  }
  err=node.Stop();stopped=true;if err!=nil{return err}
  return writeReviewFile(reviewFile(s,"exit.json"),networkReviewExit{a.LastBlockHeight()})
 }))
}

func TestRegularNativeFourProcessNetwork(t *testing.T){
 root,err:=os.MkdirTemp("","inpinity-native-network-review-");require.NoError(t,err)
 t.Cleanup(func(){os.RemoveAll(root)})
 root,err=filepath.EvalSymlinks(root);require.NoError(t,err)
 specs:=networkReviewSpec{Root:root,Phase:1,Target:2}
 validators:=[]cmttypes.GenesisValidator{}
 listeners:=[]net.Listener{}
 for i:=0;i<4;i++{
  listener,err:=net.Listen("tcp","127.0.0.1:0");require.NoError(t,err);listeners=append(listeners,listener)
  t.Cleanup(func(){listener.Close()})
  specs.Ports=append(specs.Ports,listener.Addr().(*net.TCPAddr).Port)
  cfg:=reviewNodeConfig(filepath.Join(root,fmt.Sprintf("node%d",i)));cmtcfg.EnsureRoot(cfg.RootDir)
  pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
  pub,err:=pv.GetPubKey();require.NoError(t,err)
  nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());require.NoError(t,err)
  validators=append(validators,cmttypes.GenesisValidator{Address:pub.Address(),PubKey:pub,Power:1})
  specs.IDs=append(specs.IDs,string(nk.ID()));specs.Addresses=append(specs.Addresses,hex.EncodeToString(pub.Address()))
 }
 state,err:=nativeDaemonGenesisSet(validators,productionGenesisArtifactsDir(t));require.NoError(t,err)
 doc:=cmttypes.GenesisDoc{GenesisTime:time.Now().UTC(),ChainID:nativeReleaseNetwork,InitialHeight:1,
  ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:validators,AppState:state}
 require.NoError(t,doc.ValidateAndComplete())
 for i:=0;i<4;i++{
  cfg:=reviewNodeConfig(filepath.Join(root,fmt.Sprintf("node%d",i)))
  require.NoError(t,doc.SaveAs(cfg.GenesisFile()))
  raw,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,err)
  if i==0{specs.GenesisPin=reviewSHA(raw)}else{require.Equal(t,specs.GenesisPin,reviewSHA(raw))}
 }
 for _,l:=range listeners{require.NoError(t,l.Close())}
 exe,err:=os.Executable();require.NoError(t,err)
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
   cmd:=exec.CommandContext(ctx,exe,"-test.run=^TestNativeNetworkReviewWorker$","-test.v","-test.timeout=105s")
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
   require.Equal(t,s.Phase==2,o.PriorReverified)
   require.Equal(t,observations[0].Point,o.Point,"four peer historical observations diverged")
  }
  for _,c:=range children{require.NoError(t,os.WriteFile(reviewFile(c.spec,"stop"),[]byte("stop"),0600))}
  maxHeight:=int64(0)
  for _,c:=range children{
   select{case e:=<-c.done:if e!=nil{fail(c,e)};case <-ctx.Done():fail(c,ctx.Err())}
   raw,err:=os.ReadFile(reviewFile(c.spec,"exit.json"));require.NoError(t,err)
   var exit networkReviewExit;require.NoError(t,json.Unmarshal(raw,&exit))
   require.GreaterOrEqual(t,exit.Height,s.Target+2)
   if exit.Height>maxHeight{maxHeight=exit.Height}
  }
  return observations,maxHeight
 }
 before,last:=phase(specs)
 specs.Phase=2;specs.Target=last+3;specs.Prior=&before[0].Point
 after,_:=phase(specs)
 unit:=sdkmath.NewInt(1000000000000000000)
 delta:=specs.Target-before[0].Point.Height
 for i:=range before{
  require.NotEqual(t,before[i].PID,after[i].PID,"expected separate OS process")
  require.Equal(t,before[i].NodeID,after[i].NodeID)
  require.Equal(t,before[i].ValidatorAddress,after[i].ValidatorAddress)
 }
 p,q:=before[0].Point,after[0].Point
 require.Equal(t,money.GenesisRoot,p.GenesisRoot);require.Equal(t,p.GenesisRoot,q.GenesisRoot)
 require.Equal(t,uint64(p.Height-1),p.Settlement.Ordinal);require.Equal(t,uint64(q.Height-1),q.Settlement.Ordinal)
 require.Equal(t,unit.MulRaw(100*delta),q.Settlement.Gross.Sub(p.Settlement.Gross))
 require.Equal(t,unit.MulRaw(90*delta),q.Settlement.Net.Sub(p.Settlement.Net))
 require.Equal(t,unit.MulRaw(10*delta),q.Settlement.RegularBurned.Sub(p.Settlement.RegularBurned))
 require.Equal(t,unit.MulRaw(2*delta),q.Settlement.RarityReserve.Sub(p.Settlement.RarityReserve))
 require.True(t,q.Settlement.ExternalBurned.IsZero())
 report:=map[string]any{"schema":"inpinity.native-four-process-review.v1","genesis_sha256":specs.GenesisPin,
  "before":before,"after":after,"all_peers_agree":true,"all_processes_restarted":true,
  "independent_operators_authenticated":false,"public_daemon_started":false,"production_authorized":false}
 raw,err:=json.Marshal(report);require.NoError(t,err);t.Log(string(raw))
}
