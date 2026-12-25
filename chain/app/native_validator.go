// Persistent four-slot native validator development profile; loopback or signed private topology.
package app

import(
 "context"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "strings"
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
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type LocalValidatorIdentity struct{
 Schema string
 Slot int
 ConsensusKey,ValidatorAddress,NodeID,BinarySHA256 string
}
type LocalValidatorBinding struct{
 Schema,Network,GenesisSHA256,AppStateSHA256,RosterSHA256 string
 Identity LocalValidatorIdentity
}
type LocalValidatorStatus struct{
 Schema,Network,GenesisSHA256,RosterSHA256,NodeID,ValidatorAddress,ObservedAt string
 Slot int
 LatestHeight int64
 CatchingUp,Running bool
 Point *nativeDaemonPoint
 Proof *money.LocalNativeProof
 PeerPolicySHA256 string
 PrivateTopology bool
 AuthenticatedPeers []ValidatorPeerObservation
 ProductionAuthorized,IndependentOperatorsAuthenticated,PublicRPCEnabled bool
}

func localValidatorHome(slot int)(string,error){
 if slot<1||slot>4{return "",fmt.Errorf("validator slot must be 1..4")}
 base,err:=localNativeHome();if err!=nil{return "",err}
 return filepath.Join(filepath.Dir(base),fmt.Sprintf(".inpinity-native-validator-v1-%d",slot)),nil
}
func validatorConfig(home string,slot int)*cmtcfg.Config{
 cfg:=reviewNodeConfig(home)
 cfg.Moniker=fmt.Sprintf("local-native-validator-%d",slot)
 cfg.P2P.ListenAddress=fmt.Sprintf("tcp://127.0.0.1:%d",27659+slot)
 cfg.P2P.AllowDuplicateIP=true;cfg.P2P.AddrBookStrict=false
 cfg.Consensus.TimeoutCommit=2*time.Second
 return cfg
}
func readValidatorJSON(path string,limit int64,out any)error{
 if err:=localCheckPath(path,false);err!=nil{return err}
 raw,err:=boundedReviewRead(path,limit);if err!=nil{return err}
 return json.Unmarshal(raw,out)
}
func InitLocalValidator(slot int)(LocalValidatorIdentity,error){
 var id LocalValidatorIdentity
 home,err:=localValidatorHome(slot);if err!=nil{return id,err}
 if err=os.Mkdir(home,0700);err!=nil{return id,err}
 cfg:=validatorConfig(home,slot);cmtcfg.EnsureRoot(home)
 if err=cfg.ValidateBasic();err!=nil{return id,err}
 pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
 pub,err:=pv.GetPubKey();if err!=nil{return id,err}
 nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());if err!=nil{return id,err}
 binary,err:=executablePin();if err!=nil{return id,err}
 id=LocalValidatorIdentity{"inpinity.local-validator-identity.v1",slot,hex.EncodeToString(pub.Bytes()),hex.EncodeToString(pub.Address()),string(nk.ID()),binary}
 raw,err:=json.Marshal(id);if err!=nil{return id,err}
 if err=localExclusive(filepath.Join(home,"run.lock"),nil);err!=nil{return id,err}
 return id,localExclusive(filepath.Join(home,"identity.json"),raw)
}
func validatorIdentity(home string,slot int)(LocalValidatorIdentity,error){
 var id LocalValidatorIdentity
 if err:=readValidatorJSON(filepath.Join(home,"identity.json"),8192,&id);err!=nil{return id,err}
 binary,err:=executablePin();if err!=nil{return id,err}
 if id.Schema!="inpinity.local-validator-identity.v1"||id.Slot!=slot||id.BinarySHA256!=binary{return id,fmt.Errorf("validator identity or binary changed")}
 return id,nil
}
// Roster is a public JSON array, in slot order. Bind to exact bytes,
// not to a normalized re-serialization. No external P2P addresses.
func validatorInputs(raw,rosterRaw []byte,genesisPin,rosterPin string,id LocalValidatorIdentity)(*cmttypes.GenesisDoc,[]LocalValidatorIdentity,error){
 if !localPinPattern.MatchString(genesisPin)||!localPinPattern.MatchString(rosterPin)||reviewSHA(raw)!=genesisPin||reviewSHA(rosterRaw)!=rosterPin{return nil,nil,fmt.Errorf("explicit Genesis and roster pins required")}
 doc,err:=cmttypes.GenesisDocFromJSON(raw);if err!=nil{return nil,nil,err}
 if !nativeTestnetReviewPattern.MatchString(doc.ChainID)||doc.InitialHeight!=1||len(doc.Validators)!=4||len(doc.AppHash)!=0{return nil,nil,fmt.Errorf("fresh four-validator review Genesis required")}
 var roster []LocalValidatorIdentity
 if err=json.Unmarshal(rosterRaw,&roster);err!=nil{return nil,nil,err}
 if len(roster)!=4||roster[id.Slot-1]!=id{return nil,nil,fmt.Errorf("local validator not in roster")}
 genesis:=map[string]string{}
 for _,v:=range doc.Validators{
  if v.PubKey==nil||v.Power!=1{return nil,nil,fmt.Errorf("equal-power validator required")}
  addr:=hex.EncodeToString(v.PubKey.Address())
  if _,ok:=genesis[addr];ok{return nil,nil,fmt.Errorf("duplicate Genesis validator")}
  genesis[addr]=hex.EncodeToString(v.PubKey.Bytes())
 }
 seen:=map[string]bool{}
 for i,row:=range roster{
  node,e:=hex.DecodeString(row.NodeID)
  if e!=nil||len(node)!=20||hex.EncodeToString(node)!=row.NodeID||seen[row.NodeID]||row.Schema!=id.Schema||row.Slot!=i+1||
   row.BinarySHA256!=id.BinarySHA256||genesis[row.ValidatorAddress]!=row.ConsensusKey||!localPinPattern.MatchString(row.ConsensusKey){return nil,nil,fmt.Errorf("roster identity mismatch")}
  seen[row.NodeID]=true;delete(genesis,row.ValidatorAddress)
 }
 if len(genesis)!=0{return nil,nil,fmt.Errorf("incomplete Genesis roster")}
 return doc,roster,nil
}
func BindLocalValidator(slot int,genesis,rosterPath,genesisPin,rosterPin string)(LocalValidatorBinding,error){
 var binding LocalValidatorBinding
 home,err:=localValidatorHome(slot);if err!=nil{return binding,err}
 lock,err:=localLock(home);if err!=nil{return binding,err};defer lock.Close()
 id,err:=validatorIdentity(home,slot);if err!=nil{return binding,err}
 raw,err:=boundedReviewRead(genesis,64*1024*1024);if err!=nil{return binding,err}
 roster,err:=boundedReviewRead(rosterPath,65536);if err!=nil{return binding,err}
 doc,_,err:=validatorInputs(raw,roster,genesisPin,rosterPin,id);if err!=nil{return binding,err}
 report,err:=InspectNativeGenesisAccounts(raw);if err!=nil{return binding,err}
 if report.Supply!="44000000000000000000"||report.Bonded!="4000000000000000000"||report.Accounts!=4||report.Delegations!=4{return binding,fmt.Errorf("fixed local review allocation required")}
 cfg:=validatorConfig(home,slot)
 for _,p:=range []string{filepath.Join(home,"config"),filepath.Join(home,"data")}{if err=localCheckPath(p,true);err!=nil{return binding,err}}
 // Fresh-only binding. Partial failure is left for inspection, not reset.
 for _,p:=range []string{cfg.GenesisFile(),filepath.Join(home,"roster.json"),filepath.Join(home,"binding.json")}{if _,e:=os.Lstat(p);!os.IsNotExist(e){return binding,fmt.Errorf("validator already or partially bound")}}
 if err=localExclusive(cfg.GenesisFile(),raw);err!=nil{return binding,err}
 if err=localExclusive(filepath.Join(home,"roster.json"),roster);err!=nil{return binding,err}
 binding=LocalValidatorBinding{"inpinity.local-validator-binding.v1",doc.ChainID,genesisPin,reviewSHA(doc.AppState),rosterPin,id}
 encoded,err:=json.Marshal(binding);if err!=nil{return binding,err}
 floor,err:=signerWatermark(cfg.PrivValidatorStateFile(),binding);if err!=nil{return binding,err}
 if floor.Height!=0{return binding,fmt.Errorf("fresh signer required")}
 watermark,err:=json.Marshal(floor);if err!=nil{return binding,err}
 if err=localExclusive(filepath.Join(home,"signer-watermark.json"),watermark);err!=nil{return binding,err}
 return binding,localExclusive(filepath.Join(home,"binding.json"),encoded)
}
func writeValidatorObservation(home string,v LocalValidatorStatus)error{
 raw,err:=json.Marshal(v);if err!=nil{return err}
 tmp,err:=os.CreateTemp(home,".observation-");if err!=nil{return err}
 defer os.Remove(tmp.Name())
 if _,err=tmp.Write(raw);err!=nil{tmp.Close();return err}
 if err=tmp.Close();err!=nil{return err}
 return os.Rename(tmp.Name(),filepath.Join(home,"observation.json"))
}
func RunLocalValidator(ctx context.Context,slot int,genesisPin,rosterPin string,start ValidatorRecoveryStart)error{
 home,err:=localValidatorHome(slot);if err!=nil{return err}
 lock,err:=localLock(home);if err!=nil{return err};defer lock.Close()
 cfg:=validatorConfig(home,slot)
 for _,p:=range []string{filepath.Join(home,"config"),filepath.Join(home,"data")}{if err=localCheckPath(p,true);err!=nil{return err}}
 for _,p:=range []string{cfg.GenesisFile(),cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile(),cfg.NodeKeyFile(),filepath.Join(home,"roster.json")}{if err=localCheckPath(p,false);err!=nil{return err}}
 id,err:=validatorIdentity(home,slot);if err!=nil{return err}
 var binding LocalValidatorBinding
 if err=readValidatorJSON(filepath.Join(home,"binding.json"),8192,&binding);err!=nil{return err}
 raw,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);if err!=nil{return err}
 rosterRaw,err:=boundedReviewRead(filepath.Join(home,"roster.json"),65536);if err!=nil{return err}
 doc,roster,err:=validatorInputs(raw,rosterRaw,genesisPin,rosterPin,id);if err!=nil{return err}
 if binding!=(LocalValidatorBinding{"inpinity.local-validator-binding.v1",doc.ChainID,genesisPin,reviewSHA(doc.AppState),rosterPin,id}){return fmt.Errorf("validator binding changed")}
 floor,err:=readSignerFloor(home,binding);if err!=nil{return err}
 // Validate topology and local interface before consuming first-start.
 peerPolicy,err:=configureValidatorPeers(home,cfg,binding,roster,start);if err!=nil{return err}
 if err=requireRecoveryStart(home,binding,floor,start);err!=nil{return err}
 signer:=privval.LoadFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile())
 pub,err:=signer.GetPubKey();if err!=nil{return err}
 if hex.EncodeToString(pub.Bytes())!=id.ConsensusKey||hex.EncodeToString(pub.Address())!=id.ValidatorAddress{return fmt.Errorf("validator signer changed")}
 nk,err:=p2p.LoadNodeKey(cfg.NodeKeyFile());if err!=nil{return err}
 if string(nk.ID())!=id.NodeID{return fmt.Errorf("validator node key changed")}
 peers:=[]string{}
 for _,row:=range roster{if row.Slot!=slot{peers=append(peers,fmt.Sprintf("%s@127.0.0.1:%d",row.NodeID,27659+row.Slot))}}
 if !peerPolicy.private{cfg.P2P.PersistentPeers=strings.Join(peers,",")}
 if err=cfg.ValidateBasic();err!=nil{return err}
 for _,name:=range []string{"application.db","blockstore.db","state.db","evidence.db","tx_index.db","cs.wal"}{
  p:=filepath.Join(home,"data",name);info,e:=os.Lstat(p);if e==nil&&!info.IsDir(){return fmt.Errorf("unexpected validator database path")};if e!=nil&&!os.IsNotExist(e){return e}
 }
 db,err:=dbm.NewGoLevelDB("application",filepath.Join(home,"data"),nil);if err!=nil{return err};defer db.Close()
 n,err:=newNativeReleaseOptions(home);if err!=nil{return err};n.network=doc.ChainID;n.genesisPin=binding.AppStateSHA256
 return withNativeReviewOptions(n,db,func(a *App)(retErr error){
  node,err:=cmtnode.NewNodeWithContext(ctx,cfg,signer,nk,proxy.NewLocalClientCreator(validatorFilteredABCI{server.NewCometABCIWrapper(a),peerPolicy}),cmtnode.DefaultGenesisDocProviderFunc(cfg),cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewNopLogger())
  if err!=nil{return err};if err=node.Start();err!=nil{return err}
  defer func(){
   if e:=node.Stop();e!=nil{if retErr==nil{retErr=e};return}
   // Stop consensus before reading the final signer state.
   node.Wait()
   floor,e:=readSignerFloor(home,binding);if e==nil{e=persistSignerFloor(home,floor)}
   if retErr==nil&&e!=nil{retErr=e}
  }()
  rpc:=cmtlocal.New(node)
  list:=[]*cmttypes.Validator{};for _,v:=range doc.Validators{list=append(list,cmttypes.NewValidator(v.PubKey,v.Power))}
  vals:=cmttypes.NewValidatorSet(list)
  obs:=LocalValidatorStatus{Schema:"inpinity.local-validator-observation.v1",Network:doc.ChainID,GenesisSHA256:genesisPin,RosterSHA256:rosterPin,NodeID:id.NodeID,ValidatorAddress:id.ValidatorAddress,Slot:slot,Running:true,CatchingUp:true,PeerPolicySHA256:peerPolicy.pin,PrivateTopology:peerPolicy.private,AuthenticatedPeers:[]ValidatorPeerObservation{}}
  defer func(){obs.Running=false;obs.ObservedAt=time.Now().UTC().Format(time.RFC3339Nano);if e:=writeValidatorObservation(home,obs);retErr==nil&&e!=nil{retErr=e}}()
  ticker:=time.NewTicker(time.Second);defer ticker.Stop()
  nextRepair:=time.Now().Add(5*time.Second)
  for{
   select{
   case <-ctx.Done():return nil
   case <-ticker.C:
    status,e:=rpc.Status(ctx)
    if ctx.Err()!=nil{return nil}
    if e!=nil||status.NodeInfo.Network!=doc.ChainID||string(status.NodeInfo.ID())!=id.NodeID{obs.CatchingUp=true;obs.Point=nil;obs.Proof=nil}else{
     obs.LatestHeight=status.SyncInfo.LatestBlockHeight;obs.CatchingUp=status.SyncInfo.CatchingUp
     h:=obs.LatestHeight-2
     if obs.CatchingUp||h<2{obs.Point=nil;obs.Proof=nil}else if obs.Point==nil||obs.Point.Height!=h{
      proof:=money.LocalNativeProof{GenesisSHA256:genesisPin}
      p,e:=daemonPoint(ctx,a,rpc,h,vals,&proof);if ctx.Err()!=nil{return nil};if e!=nil{obs.Point=nil;obs.Proof=nil}else{obs.Point=&p;obs.Proof=&proof}
     }
    }
    obs.AuthenticatedPeers=observeValidatorPeers(node.Switch(),peerPolicy)
    // Initial simultaneous dials can lose an edge during a handshake.
    // Retry only pinned missing edges, with one deterministic dial owner.
    // Comet's asynchronous dial retains its transport and ID filters.
    if time.Now().After(nextRepair){
     nextRepair=time.Now().Add(5*time.Second)
     targets:=missingValidatorRepairPeers(id.NodeID,cfg.P2P.PersistentPeers,peerPolicy,obs.AuthenticatedPeers)
     if len(targets)>0{
      if e:=node.Switch().DialPeersAsync(targets);e!=nil{return fmt.Errorf("validator pinned peer repair: %w",e)}
     }
    }
    obs.ObservedAt=time.Now().UTC().Format(time.RFC3339Nano)
    if err=writeValidatorObservation(home,obs);err!=nil{return err}
   }
  }
 })
}
