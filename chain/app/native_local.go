// Local single-validator development chain. Never a production startup path.
package app

import (
 "bytes"
 "context"
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "sync/atomic"
 "syscall"
 "time"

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
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const localNativeDir=".inpinity-native-local-v1"
const localNativeAddress="127.0.0.1:27658"
var localNetworkPattern=regexp.MustCompile("^inpinity-local-[a-f0-9]{24}$")
var localPinPattern=regexp.MustCompile("^[a-f0-9]{64}$")
type LocalNativeIdentity struct{
 Schema,Network,GenesisSHA256,AppStateSHA256,BinarySHA256,ValidatorAddress,NodeID string
}
type LocalNativeObservation struct{
 Schema,Network,GenesisSHA256,ObservedAt string
 Point nativeDaemonPoint
 CandidateRow,CandidatePosition uint64
 GeometryStatus string
 LocalSingleValidator,ProductionAuthorized,PublicRPCEnabled bool
 Proof money.LocalNativeProof
}

func localNativeHome()(string,error){
 home,err:=os.UserHomeDir();if err!=nil{return "",err}
 home,err=filepath.EvalSymlinks(home);if err!=nil{return "",err}
 if !filepath.IsAbs(home)||home=="/"{return "",fmt.Errorf("private user home required")}
 return filepath.Join(home,localNativeDir),nil
}
func executablePin()(string,error){
 p,err:=os.Executable();if err!=nil{return "",err}
 f,err:=os.Open(p);if err!=nil{return "",err};defer f.Close()
 h:=sha256.New();if _,err=io.Copy(h,f);err!=nil{return "",err}
 return hex.EncodeToString(h.Sum(nil)),nil
}
func localNativeConfig(home string)*cmtcfg.Config{
 cfg:=reviewNodeConfig(home);cfg.Moniker="isolated-local-native"
 cfg.Consensus.TimeoutCommit=2*time.Second
 return cfg
}
func localExclusive(path string,raw []byte)error{
 f,err:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if err!=nil{return err}
 defer f.Close()
 if _,err=f.Write(raw);err!=nil{return err};return f.Sync()
}
// InitLocalNative creates only a new fixed home. No reset or imported keys.
func InitLocalNative()(LocalNativeIdentity,error){
 var id LocalNativeIdentity
 home,err:=localNativeHome();if err!=nil{return id,err}
 if err=os.Mkdir(home,0700);err!=nil{return id,fmt.Errorf("native home must not exist: %w",err)}
 // A partial initialization is left for explicit operator inspection.
 // Never remove an existing or partially populated signing directory.
 cfg:=localNativeConfig(home);cmtcfg.EnsureRoot(home)
 if err=cfg.ValidateBasic();err!=nil{return id,err}
 pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
 pub,err:=pv.GetPubKey();if err!=nil{return id,err}
 nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());if err!=nil{return id,err}
 seed:=make([]byte,12);if _,err=rand.Read(seed);err!=nil{return id,err}
 network:="inpinity-local-"+hex.EncodeToString(seed)
 val:=cmttypes.GenesisValidator{Address:pub.Address(),PubKey:pub,Power:1}
 raw,err:=nativeDaemonGenesis(val);if err!=nil{return id,err}
 doc:=cmttypes.GenesisDoc{GenesisTime:time.Now().UTC(),ChainID:network,InitialHeight:1,
 ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:[]cmttypes.GenesisValidator{val},AppState:raw}
 if err=doc.ValidateAndComplete();err!=nil{return id,err}
 if err=doc.SaveAs(cfg.GenesisFile());err!=nil{return id,err}
 if err=os.Chmod(cfg.GenesisFile(),0600);err!=nil{return id,err}
 raw,err=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);if err!=nil{return id,err}
 saved,err:=cmttypes.GenesisDocFromJSON(raw);if err!=nil{return id,err}
 binary,err:=executablePin();if err!=nil{return id,err}
 id=LocalNativeIdentity{"inpinity.local-native-home.v1",network,reviewSHA(raw),reviewSHA(saved.AppState),binary,
 hex.EncodeToString(pub.Address()),string(nk.ID())}
 if err=localExclusive(filepath.Join(home,"run.lock"),nil);err!=nil{return id,err}
 encoded,err:=json.Marshal(id);if err!=nil{return id,err}
 if err=localExclusive(filepath.Join(home,"identity.json"),encoded);err!=nil{return id,err}
 return id,nil
}

func localCheckPath(path string,dir bool)error{
 info,err:=os.Lstat(path);if err!=nil{return err}
 if dir&&!info.IsDir()||!dir&&!info.Mode().IsRegular(){return fmt.Errorf("unexpected native home entry: %s",path)}
 return nil
}
func localLock(home string)(*os.File,error){
 if err:=localCheckPath(home,true);err!=nil{return nil,err}
 info,err:=os.Stat(home);if err!=nil{return nil,err}
 if info.Mode().Perm()!=0700{return nil,fmt.Errorf("native home must be private")}
 path:=filepath.Join(home,"run.lock")
 if err=localCheckPath(path,false);err!=nil{return nil,err}
 f,err:=os.OpenFile(path,os.O_RDWR,0600);if err!=nil{return nil,err}
 if err=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);err!=nil{f.Close();return nil,fmt.Errorf("native home already locked")}
 return f,nil
}
// RunLocalNative is an explicit single-node local development operation.
// Fixed ports, no external configuration, no raw RPC, no Rarity Msg service,
// no upgrade or migration. The exact initialized executable is required.
func RunLocalNative(ctx context.Context,expectedPin string)error{
 if !localPinPattern.MatchString(expectedPin){return fmt.Errorf("explicit Genesis SHA256 required")}
 home,err:=localNativeHome();if err!=nil{return err}
 lock,err:=localLock(home);if err!=nil{return err};defer lock.Close()
 cfg:=localNativeConfig(home)
 for _,p:=range []string{filepath.Join(home,"config"),filepath.Join(home,"data")}{if err=localCheckPath(p,true);err!=nil{return err}}
 for _,p:=range []string{filepath.Join(home,"identity.json"),cfg.GenesisFile(),cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile(),cfg.NodeKeyFile()}{if err=localCheckPath(p,false);err!=nil{return err}}
 raw,err:=boundedReviewRead(filepath.Join(home,"identity.json"),8192);if err!=nil{return err}
 var id LocalNativeIdentity
 if err=json.Unmarshal(raw,&id);err!=nil{return err}
 if id.Schema!="inpinity.local-native-home.v1"||!localNetworkPattern.MatchString(id.Network)||id.GenesisSHA256!=expectedPin{return fmt.Errorf("native home identity mismatch")}
 binary,err:=executablePin();if err!=nil{return err}
 if binary!=id.BinarySHA256{return fmt.Errorf("native binary changed: no implicit upgrade")}
 raw,err=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);if err!=nil{return err}
 if reviewSHA(raw)!=expectedPin{return fmt.Errorf("Genesis changed")}
 doc,err:=cmttypes.GenesisDocFromJSON(raw);if err!=nil{return err}
 if doc.ChainID!=id.Network||doc.InitialHeight!=1||reviewSHA(doc.AppState)!=id.AppStateSHA256||len(doc.Validators)!=1||doc.Validators[0].Power!=1{return fmt.Errorf("native Genesis identity mismatch")}
 signer:=privval.LoadFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile())
 pub,err:=signer.GetPubKey();if err!=nil{return err}
 if !bytes.Equal(pub.Address(),doc.Validators[0].PubKey.Address())||hex.EncodeToString(pub.Address())!=id.ValidatorAddress{return fmt.Errorf("native signer changed")}
 nk,err:=p2p.LoadNodeKey(cfg.NodeKeyFile());if err!=nil{return err}
 if string(nk.ID())!=id.NodeID{return fmt.Errorf("native node key changed")}
 for _,name:=range []string{"application.db","blockstore.db","state.db","evidence.db","tx_index.db","cs.wal"}{
  p:=filepath.Join(home,"data",name);info,e:=os.Lstat(p);if e==nil&&!info.IsDir(){return fmt.Errorf("unexpected native database path")};if e!=nil&&!os.IsNotExist(e){return e}
 }
 listener,err:=net.Listen("tcp",localNativeAddress);if err!=nil{return err};defer listener.Close()
 db,err:=dbm.NewGoLevelDB("application",filepath.Join(home,"data"),nil);if err!=nil{return err};defer db.Close()
 n,err:=newNativeReleaseOptions(home);if err!=nil{return err};n.network=id.Network;n.genesisPin=id.AppStateSHA256
 return withNativeReviewOptions(n,db,func(a *App)(retErr error){
  node,err:=cmtnode.NewNodeWithContext(ctx,cfg,signer,nk,proxy.NewLocalClientCreator(server.NewCometABCIWrapper(a)),
   cmtnode.DefaultGenesisDocProviderFunc(cfg),cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewNopLogger())
  if err!=nil{return err}
  if err=node.Start();err!=nil{return err}
  defer func(){if e:=node.Stop();retErr==nil&&e!=nil{retErr=e}}()
  rpc:=cmtlocal.New(node)
  vals:=cmttypes.NewValidatorSet([]*cmttypes.Validator{cmttypes.NewValidator(pub,1)})
  var cache atomic.Pointer[LocalNativeObservation]
  srv:=&http.Server{ReadHeaderTimeout:2*time.Second,ReadTimeout:3*time.Second,WriteTimeout:3*time.Second,IdleTimeout:5*time.Second,MaxHeaderBytes:8192,
   Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
    if r.Host!=localNativeAddress||r.Method!="GET"||r.RequestURI!="/v1/monetary"{http.Error(w,"not allowed",http.StatusForbidden);return}
    v:=cache.Load()
    if v==nil{http.Error(w,"proof unavailable",http.StatusServiceUnavailable);return}
    observed,e:=time.Parse(time.RFC3339Nano,v.ObservedAt)
    if e!=nil||time.Since(observed)>15*time.Second{http.Error(w,"proof stale",http.StatusServiceUnavailable);return}
    w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(v)
   })}
  serverErr:=make(chan error,1)
  go func(){serverErr<-srv.Serve(listener)}()
  defer func(){shutdown,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel();_ = srv.Shutdown(shutdown)}()
  ticker:=time.NewTicker(time.Second);defer ticker.Stop()
  for{
   select{
   case <-ctx.Done():return nil
   case err:=<-serverErr:if err==http.ErrServerClosed{return nil};return err
   case <-ticker.C:
    status,e:=rpc.Status(ctx)
    if e!=nil||status.NodeInfo.Network!=id.Network||status.SyncInfo.CatchingUp{cache.Store(nil);continue}
    h:=status.SyncInfo.LatestBlockHeight-2
    if h<2{cache.Store(nil);continue}
    if old:=cache.Load();old!=nil&&old.Point.Height==h{continue}
    bundle:=money.LocalNativeProof{GenesisSHA256:id.GenesisSHA256}
    point,e:=daemonPoint(ctx,a,rpc,h,vals,&bundle)
    if e!=nil{cache.Store(nil);fmt.Fprintf(os.Stderr,"native checkpoint %d unavailable: %v\n",h,e);continue}
    row,pos:=geometry.FromGlobalIndex(point.Settlement.Ordinal-1)
    scope:="genesis_reference";if point.Settlement.Ordinal>1000000{scope="extension_unverified"}
    cache.Store(&LocalNativeObservation{"inpinity.local-native-observation.v1",id.Network,id.GenesisSHA256,
     time.Now().UTC().Format(time.RFC3339Nano),point,row,pos,scope,true,false,false,bundle})
   }
  }
 })
}
