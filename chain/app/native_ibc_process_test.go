//go:build native_ibc_process_review

package app

import(
 "bytes"
 "context"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "math/rand"
 "net"
 "net/http"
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
 cmtclient "github.com/cometbft/cometbft/rpc/client"
 cmthttp "github.com/cometbft/cometbft/rpc/client/http"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmttypes "github.com/cometbft/cometbft/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 "github.com/cosmos/cosmos-sdk/server"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
 commitmenttypes "github.com/cosmos/ibc-go/v11/modules/core/23-commitment/types"
 host "github.com/cosmos/ibc-go/v11/modules/core/24-host"
 ibcexported "github.com/cosmos/ibc-go/v11/modules/core/exported"
 ibctm "github.com/cosmos/ibc-go/v11/modules/light-clients/07-tendermint"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const ibcProcessEnv="INPINITY_DISPOSABLE_IBC_PROCESS"
const ibcProcessPrefix="inpinity-ibc-process-review-"
const ibcProcessDestination="inpinity-ibc-review-destination-1"

type ibcProcessSpec struct{
 Root,Network,GenesisPin,NodeID,ValidatorAddress string
 Index,Port int
}

func ibcProcessConfig(s ibcProcessSpec)(*cmtcfg.Config,error){
 temp,err:=filepath.EvalSymlinks(os.TempDir());if err!=nil{return nil,err}
 real,err:=filepath.EvalSymlinks(s.Root);if err!=nil{return nil,err}
 if real!=s.Root||filepath.Dir(real)!=temp||!strings.HasPrefix(filepath.Base(real),ibcProcessPrefix){
  return nil,fmt.Errorf("private disposable IBC root required")
 }
 info,err:=os.Stat(real);if err!=nil{return nil,err}
 if !info.IsDir()||info.Mode().Perm()!=0700||s.Index<0||s.Index>1||s.Port<1024||s.Port>65535{
  return nil,fmt.Errorf("invalid IBC worker scope")
 }
 expected:=[]string{nativeReleaseNetwork,ibcProcessDestination}
 if s.Network!=expected[s.Index]||!localPinPattern.MatchString(s.GenesisPin){
  return nil,fmt.Errorf("invalid IBC worker network or genesis pin")
 }
 for _,v:=range []string{s.NodeID,s.ValidatorAddress}{
  raw,err:=hex.DecodeString(v)
  if err!=nil||len(raw)!=20||hex.EncodeToString(raw)!=v{return nil,fmt.Errorf("invalid worker identity")}
 }
 home:=filepath.Join(real,fmt.Sprintf("node%d",s.Index))
 for _,path:=range []string{home,filepath.Join(home,"config"),filepath.Join(home,"data")}{
  resolved,err:=filepath.EvalSymlinks(path)
  if err!=nil||resolved!=path{return nil,fmt.Errorf("invalid worker path")}
  if err=localCheckPath(path,true);err!=nil{return nil,err}
 }
 cfg:=reviewNodeConfig(home)
 cfg.RPC.ListenAddress=fmt.Sprintf("tcp://127.0.0.1:%d",s.Port)
 cfg.RPC.TimeoutBroadcastTxCommit=15*time.Second
 // Only this disposable worker indexes transactions for crash recovery.
 cfg.TxIndex.Indexer="kv"
 return cfg,cfg.ValidateBasic()
}

// The child owns exactly one freshly generated private consensus home.
// It receives no funded account signing key and exposes no public RPC.
// All node lifecycle controls are fixture-only, not ordinary daemon flags.
func TestNativeIBCProcessWorker(t *testing.T){
 if os.Getenv(ibcProcessEnv)!="1"{t.Skip("only disposable IBC child")}
 raw,err:=io.ReadAll(io.LimitReader(os.Stdin,8193));require.NoError(t,err);require.LessOrEqual(t,len(raw),8192)
 var s ibcProcessSpec
 require.NoError(t,json.Unmarshal(raw,&s))
 cfg,err:=ibcProcessConfig(s);require.NoError(t,err)
 for _,p:=range []string{cfg.GenesisFile(),cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile(),cfg.NodeKeyFile()}{
  require.NoError(t,localCheckPath(p,false))
 }
 raw,err=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,err)
 require.Equal(t,s.GenesisPin,reviewSHA(raw))
 doc,err:=cmttypes.GenesisDocFromJSON(raw);require.NoError(t,err)
 require.Equal(t,s.Network,doc.ChainID);require.Equal(t,int64(1),doc.InitialHeight);require.Len(t,doc.Validators,1)
 v:=doc.Validators[0];require.Equal(t,int64(1),v.Power)
 require.Equal(t,s.ValidatorAddress,hex.EncodeToString(v.PubKey.Address()))
 signer:=privval.LoadFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile())
 pub,err:=signer.GetPubKey();require.NoError(t,err);require.Equal(t,s.ValidatorAddress,hex.EncodeToString(pub.Address()))
 nk,err:=p2p.LoadNodeKey(cfg.NodeKeyFile());require.NoError(t,err);require.Equal(t,s.NodeID,string(nk.ID()))
 db,err:=dbm.NewGoLevelDB("application",filepath.Join(cfg.RootDir,"data"),nil);require.NoError(t,err);defer db.Close()
 n,err:=newNativeReleaseOptions(cfg.RootDir);require.NoError(t,err)
 n.network=s.Network;n.genesisPin=reviewSHA(doc.AppState)
 require.NoError(t,withNativeReviewOptions(n,db,func(a *App)(retErr error){
  require.Zero(t,a.LastBlockHeight(),"fresh worker database required")
  ctx,cancel:=context.WithTimeout(context.Background(),420*time.Second);defer cancel()
  node,err:=cmtnode.NewNodeWithContext(ctx,cfg,signer,nk,
   proxy.NewLocalClientCreator(server.NewCometABCIWrapper(a)),cmtnode.DefaultGenesisDocProviderFunc(cfg),
   cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewNopLogger())
  if err!=nil{return err}
  if err=node.Start();err!=nil{return err}
  defer func(){if e:=node.Stop();retErr==nil&&e!=nil{retErr=e}}()
  ready,err:=json.Marshal(map[string]any{"pid":os.Getpid(),"network":s.Network,"node_id":s.NodeID,"genesis_sha256":s.GenesisPin})
  if err!=nil{return err}
  if err=localExclusive(filepath.Join(cfg.RootDir,"ready.json"),ready);err!=nil{return err}
  ticker:=time.NewTicker(100*time.Millisecond);defer ticker.Stop()
  for{
   _,err=os.Stat(filepath.Join(cfg.RootDir,"stop"))
   if err==nil{return nil}
   if !os.IsNotExist(err){return err}
   select{case <-ctx.Done():return ctx.Err();case <-ticker.C:}
  }
 }))
}

type ibcRemoteSide struct{
 spec ibcProcessSpec
 home string
 owner *secp256k1.PrivKey
 vals *cmttypes.ValidatorSet
 rpc *cmthttp.HTTP
 pid int
 last int64
}

type ibcProcessDirection struct{
 Source,Destination,CreateTx,UpdateTx,SourceAppHash,DestinationAppHash string
 SourceHeight,DestinationHeight int64
 MembershipsVerified int
 InvalidUpdateRejected,CommittedClientProofVerified bool
}

// This independent regression crosses the process boundary for the
// bilateral signed clients, handshake, packet settlement and refunds.
// The existing same-process HTTP regression remains independently tested.
// Parent's SDK app is only an empty codec/signing context, never a
// connected node or a reader of worker databases.
func TestNativeIBCTwoProcessClients(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),390*time.Second);defer cancel()
 root,err:=os.MkdirTemp("",ibcProcessPrefix);require.NoError(t,err)
 t.Cleanup(func(){_ = os.RemoveAll(root)})
 root,err=filepath.EvalSymlinks(root);require.NoError(t,err)
 exe,err:=os.Executable();require.NoError(t,err)
 prepare:=func(i int,network string)(*ibcRemoteSide,net.Listener){
  t.Helper()
  home:=filepath.Join(root,fmt.Sprintf("node%d",i))
  cfg:=reviewNodeConfig(home);cmtcfg.EnsureRoot(home)
  listener,err:=net.Listen("tcp4","127.0.0.1:0");require.NoError(t,err);t.Cleanup(func(){_ = listener.Close()})
  signer:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());signer.Save()
  pub,err:=signer.GetPubKey();require.NoError(t,err)
  nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());require.NoError(t,err)
  v:=cmttypes.GenesisValidator{Address:pub.Address(),PubKey:pub,Power:1}
  owner:=secp256k1.GenPrivKey()
  raw,err:=nativeDaemonGenesisWithOwner([]cmttypes.GenesisValidator{v},productionGenesisArtifactsDir(t),owner);require.NoError(t,err)
  doc:=cmttypes.GenesisDoc{GenesisTime:time.Now().UTC(),ChainID:network,InitialHeight:1,
   ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:[]cmttypes.GenesisValidator{v},AppState:raw}
  require.NoError(t,doc.ValidateAndComplete());require.NoError(t,doc.SaveAs(cfg.GenesisFile()))
  raw,err=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,err)
  spec:=ibcProcessSpec{root,network,reviewSHA(raw),string(nk.ID()),hex.EncodeToString(pub.Address()),i,listener.Addr().(*net.TCPAddr).Port}
  _,err=ibcProcessConfig(spec);require.NoError(t,err)
  return &ibcRemoteSide{spec:spec,home:home,owner:owner,vals:cmttypes.NewValidatorSet([]*cmttypes.Validator{cmttypes.NewValidator(pub,1)}),last:2},listener
 }
 a,la:=prepare(0,nativeReleaseNetwork);b,lb:=prepare(1,ibcProcessDestination)
 require.NotEqual(t,a.spec.Port,b.spec.Port);require.NotEqual(t,a.spec.GenesisPin,b.spec.GenesisPin)
 require.NotEqual(t,a.spec.NodeID,b.spec.NodeID);require.NotEqual(t,a.spec.ValidatorAddress,b.spec.ValidatorAddress)
 require.NotEqual(t,a.owner.PubKey().Address(),b.owner.PubKey().Address())
 start:=func(s *ibcRemoteSide,reservation net.Listener){
  t.Helper()
  raw,err:=json.Marshal(s.spec);require.NoError(t,err)
  logs,err:=os.OpenFile(filepath.Join(s.home,"worker.log"),os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);require.NoError(t,err)
  cmd:=exec.Command(exe,"-test.run=^TestNativeIBCProcessWorker$","-test.v","-test.timeout=8m")
  cmd.Env=append(os.Environ(),ibcProcessEnv+"=1")
  cmd.Stdin=bytes.NewReader(raw);cmd.Stdout=logs;cmd.Stderr=logs
  require.NoError(t,reservation.Close())
  err=cmd.Start();_ = logs.Close();require.NoError(t,err)
  s.pid=cmd.Process.Pid
  done:=make(chan error,1);go func(){done<-cmd.Wait()}()
  t.Cleanup(func(){
   _ = localExclusive(filepath.Join(s.home,"stop"),nil)
   select{
   case err:=<-done:
    if err!=nil{raw,_:=boundedReviewRead(filepath.Join(s.home,"worker.log"),256*1024);t.Errorf("IBC worker %d: %v\n%s",s.pid,err,raw)}
   case <-time.After(15*time.Second):
    _=cmd.Process.Kill();<-done;t.Errorf("IBC worker %d shutdown timeout",s.pid)
   }
  })
  address:=fmt.Sprintf("127.0.0.1:%d",s.spec.Port)
  dial:=&net.Dialer{Timeout:2*time.Second}
  transport:=&http.Transport{DialContext:func(ctx context.Context,network,addr string)(net.Conn,error){
   if addr!=address{return nil,fmt.Errorf("non-fixture RPC destination")}
   return dial.DialContext(ctx,"tcp4",addr)
  },MaxIdleConnsPerHost:2,IdleConnTimeout:5*time.Second}
  t.Cleanup(transport.CloseIdleConnections)
  s.rpc,err=cmthttp.NewWithClient("http://"+address,"/websocket",&http.Client{Transport:transport,Timeout:20*time.Second,
   CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}})
  require.NoError(t,err)
 }
 start(a,la);start(b,lb)
 require.NotEqual(t,a.pid,b.pid);require.NotEqual(t,a.pid,os.Getpid());require.NotEqual(t,b.pid,os.Getpid())
 wait:=func(s *ibcRemoteSide,height int64){
  t.Helper()
  for{
   status,err:=s.rpc.Status(ctx)
   if err==nil{
    require.Equal(t,s.spec.Network,status.NodeInfo.Network);require.Equal(t,s.spec.NodeID,string(status.NodeInfo.ID()))
    info,err:=s.rpc.ABCIInfo(ctx)
    if err==nil&&status.SyncInfo.LatestBlockHeight>=height&&info.Response.LastBlockHeight>=height&&!status.SyncInfo.CatchingUp{return}
   }
   select{case <-ctx.Done():t.Fatal(ctx.Err());case <-time.After(100*time.Millisecond):}
  }
 }
 for _,s:=range []*ibcRemoteSide{a,b}{
  wait(s,4)
  raw,err:=boundedReviewRead(filepath.Join(s.home,"ready.json"),8192);require.NoError(t,err)
  var ready struct{PID int;Network string;NodeID string `json:"node_id"`;Genesis string `json:"genesis_sha256"`}
  require.NoError(t,json.Unmarshal(raw,&ready));require.Equal(t,s.pid,ready.PID)
  require.Equal(t,s.spec.Network,ready.Network);require.Equal(t,s.spec.NodeID,ready.NodeID);require.Equal(t,s.spec.GenesisPin,ready.Genesis)
 }
 header:=func(s *ibcRemoteSide,h int64)*cmttypes.SignedHeader{
  t.Helper()
  result,err:=s.rpc.Commit(ctx,&h);require.NoError(t,err)
  sh:=result.SignedHeader
  require.NotNil(t,sh.Header);require.NotNil(t,sh.Commit)
  require.Equal(t,h,sh.Height);require.Equal(t,s.spec.Network,sh.ChainID)
  require.Equal(t,s.vals.Hash(),[]byte(sh.ValidatorsHash));require.Equal(t,s.vals.Hash(),[]byte(sh.NextValidatorsHash))
  require.Equal(t,[]byte(sh.Hash()),[]byte(sh.Commit.BlockID.Hash))
  require.NoError(t,s.vals.VerifyCommit(s.spec.Network,sh.Commit.BlockID,h,sh.Commit))
  return &sh
 }
 require.NoError(t,withNativeRelease(func(codec *App)error{
  require.Zero(t,codec.LastBlockHeight())
  cdc:=codec.AppCodec()
  capture:=func(s *ibcRemoteSide,h int64,store string,key,root []byte)(money.MonetaryStateValue,[]byte){
   t.Helper()
   result,err:=s.rpc.ABCIQueryWithOptions(ctx,"/store/"+store+"/key",key,cmtclient.ABCIQueryOptions{Height:h,Prove:true})
   require.NoError(t,err);require.NotNil(t,result)
   q:=result.Response;require.Zero(t,q.Code,q.Log);require.Equal(t,h,q.Height)
   require.Equal(t,key,q.Key);require.NotNil(t,q.ProofOps);require.Len(t,q.ProofOps.Ops,2)
   require.LessOrEqual(t,len(q.Value),4096)
   mp,err:=commitmenttypes.ConvertProofs(q.ProofOps);require.NoError(t,err)
   path:=commitmenttypes.NewMerklePath([]byte(store),key)
   if len(q.Value)==0{
    require.NoError(t,mp.VerifyNonMembership(commitmenttypes.GetSDKSpecs(),commitmenttypes.NewMerkleRoot(root),path))
    require.Error(t,mp.VerifyMembership(commitmenttypes.GetSDKSpecs(),commitmenttypes.NewMerkleRoot(root),path,[]byte{1}))
   }else{
    require.NoError(t,mp.VerifyMembership(commitmenttypes.GetSDKSpecs(),commitmenttypes.NewMerkleRoot(root),path,q.Value))
    bad:=bytes.Clone(q.Value);bad[0]^=1
    require.Error(t,mp.VerifyMembership(commitmenttypes.GetSDKSpecs(),commitmenttypes.NewMerkleRoot(root),path,bad))
   }
   raw,err:=cdc.Marshal(&mp);require.NoError(t,err)
   require.NotEmpty(t,raw);require.LessOrEqual(t,len(raw),1024*1024)
   return money.MonetaryStateValue{Key:q.Key,Value:q.Value,Proof:q.ProofOps},raw
  }
  proof:=func(s *ibcRemoteSide,h int64,store string,key,root []byte)[]byte{
   v,_:=capture(s,h,store,key,root);require.NotEmpty(t,v.Value);return v.Value
  }
  var beforeBroadcast func(string)
  var interruptions []ibcBroadcastInterruption
  preparedCount:=0
  arm:=func(f func(string)){
   require.Nil(t,beforeBroadcast,"unconsumed preparation hook")
   require.NotNil(t,f);beforeBroadcast=f
  }
  send:=func(s *ibcRemoteSide,msg sdk.Msg,ok bool)(int64,string){
   t.Helper()
   address:=sdk.AccAddress(s.owner.PubKey().Address())
   req,err:=cdc.Marshal(&authtypes.QueryAccountRequest{Address:address.String()});require.NoError(t,err)
   response,err:=s.rpc.ABCIQueryWithOptions(ctx,"/cosmos.auth.v1beta1.Query/Account",req,cmtclient.ABCIQueryOptions{Height:s.last})
   require.NoError(t,err);require.Zero(t,response.Response.Code,response.Response.Log);require.Equal(t,s.last,response.Response.Height)
   var account authtypes.QueryAccountResponse
   require.NoError(t,cdc.Unmarshal(response.Response.Value,&account));require.NotNil(t,account.Account)
   var acc sdk.AccountI
   require.NoError(t,cdc.UnpackAny(account.Account,&acc));require.NotNil(t,acc);require.Equal(t,address,acc.GetAddress())
   fee:=sdk.NewCoins(sdk.NewCoin("uinpi",sdkmath.NewInt(10000000000000000)))
   tx,err:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(42)),codec.TxConfig(),[]sdk.Msg{msg},fee,
    3000000,s.spec.Network,[]uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},s.owner)
   require.NoError(t,err);raw,err:=codec.TxConfig().TxEncoder()(tx);require.NoError(t,err)
   if beforeBroadcast!=nil{
    require.True(t,ok,"prepared transaction must be the intended success path")
    f:=beforeBroadcast;beforeBroadcast=nil
    f(reviewSHA(raw))
    preparedCount++
    // Exercise two distinct prepared packets/operations. The child
    // receives exactly these signed bytes, never the owner's key.
    if preparedCount==1{
     evidence:=interruptIBCFixtureBroadcast(t,ctx,s,raw,"before")
     interruptions=append(interruptions,evidence)
     // Known pre-submission test exit, not an ambiguous RPC timeout.
     // Explicitly submit the original signed bytes once below.
    }
    if preparedCount==2{
     evidence:=interruptIBCFixtureBroadcast(t,ctx,s,raw,"after")
     // Child returned no receipt. Recover the exact committed tx;
     // never re-submit it or create a replacement transaction.
     recovered:=recoverIBCFixtureBroadcast(t,ctx,s,raw,wait,header)
     evidence.Height=recovered
     evidence.InclusionVerified=true;evidence.ResultVerified=true
     interruptions=append(interruptions,evidence)
     require.GreaterOrEqual(t,recovered,s.last);s.last=recovered
     return recovered,reviewSHA(raw)
    }
   }
   receipt,err:=s.rpc.BroadcastTxCommit(ctx,cmttypes.Tx(raw));require.NoError(t,err)
   require.Equal(t,cmttypes.Tx(raw).Hash(),[]byte(receipt.Hash))
   if ok{
    require.Zero(t,receipt.CheckTx.Code,receipt.CheckTx.Log);require.Zero(t,receipt.TxResult.Code,receipt.TxResult.Log);require.Positive(t,receipt.Height)
   }else{require.True(t,receipt.CheckTx.Code!=0||receipt.TxResult.Code!=0)}
   if receipt.Height>0{require.GreaterOrEqual(t,receipt.Height,s.last);wait(s,receipt.Height+2);s.last=receipt.Height}
   if len(interruptions)==1&&interruptions[0].Height==0{
    require.True(t,ok);require.Equal(t,"before",interruptions[0].Phase)
    require.Positive(t,receipt.Height)
    interruptions[0].Height=receipt.Height
    // Confirm inclusion and successful deterministic result for the
    // one explicit submission after the known pre-submission exit.
    require.Equal(t,receipt.Height,recoverIBCFixtureBroadcast(t,ctx,s,raw,wait,header))
    interruptions[0].InclusionVerified=true;interruptions[0].ResultVerified=true
   }
   return receipt.Height,reviewSHA(raw)
  }
  relay:=func(src,dst *ibcRemoteSide)ibcProcessDirection{
   t.Helper()
   const h=int64(2)
   first,next:=header(src,h),header(src,h+1)
   require.Equal(t,[]byte(first.Hash()),[]byte(next.LastBlockID.Hash));require.Len(t,next.AppHash,32)
   trusted:=clienttypes.NewHeight(clienttypes.ParseChainID(src.spec.Network),uint64(h))
   height:=clienttypes.NewHeight(trusted.RevisionNumber,uint64(h+1))
   signer:=sdk.AccAddress(dst.owner.PubKey().Address()).String()
   cs:=ibctm.NewClientState(src.spec.Network,ibctm.Fraction{Numerator:1,Denominator:3},time.Hour,24*time.Hour,time.Minute,trusted,commitmenttypes.GetSDKSpecs(),nil)
   cons:=ibctm.NewConsensusState(first.Time,commitmenttypes.NewMerkleRoot(first.AppHash),first.NextValidatorsHash)
   create,err:=clienttypes.NewMsgCreateClient(cs,cons,signer);require.NoError(t,err)
   ch,ct:=send(dst,create,true)
   const id="07-tendermint-0"
   readClient:=func(at int64,expected clienttypes.Height){
    t.Helper()
    sh:=header(dst,at+1)
    raw:=proof(dst,at,ibcexported.StoreKey,host.FullClientStateKey(id),sh.AppHash)
    state,err:=clienttypes.UnmarshalClientState(cdc,raw);require.NoError(t,err)
    tm,ok:=state.(*ibctm.ClientState);require.True(t,ok,"unexpected client type")
    require.NotNil(t,tm);require.Equal(t,src.spec.Network,tm.ChainId)
    require.NoError(t,tm.Validate())
    require.Equal(t,expected,tm.LatestHeight)
   }
   readClient(ch,trusted)
   pv,err:=src.vals.ToProto();require.NoError(t,err);pv.TotalVotingPower=src.vals.TotalVotingPower()
   update:=&ibctm.Header{SignedHeader:&cmtproto.SignedHeader{Header:next.Header.ToProto(),Commit:next.Commit.ToProto()},
    ValidatorSet:pv,TrustedHeight:trusted,TrustedValidators:pv}
   require.NoError(t,update.ValidateBasic())
   var altered ibctm.Header
   require.NoError(t,cdc.Unmarshal(cdc.MustMarshal(update),&altered));altered.Header.AppHash[0]^=1
   bad,err:=clienttypes.NewMsgUpdateClient(id,&altered,signer);require.NoError(t,err)
   bh,_:=send(dst,bad,false);if bh==0{bh=ch}
   readClient(bh,trusted)
   msg,err:=clienttypes.NewMsgUpdateClient(id,update,signer);require.NoError(t,err)
   uh,ut:=send(dst,msg,true)
   readClient(uh,height)
   dest:=header(dst,uh+1)
   raw:=proof(dst,uh,ibcexported.StoreKey,host.FullConsensusStateKey(id,height),dest.AppHash)
   decoded,err:=clienttypes.UnmarshalConsensusState(cdc,raw);require.NoError(t,err)
   stored,ok:=decoded.(*ibctm.ConsensusState);require.True(t,ok)
   require.Equal(t,[]byte(next.AppHash),stored.Root.Hash);require.True(t,next.Time.Equal(stored.Timestamp))
   lk,sk,rk,err:=money.NativeMonetaryProofKeys();require.NoError(t,err)
   for _,v:=range []struct{store string;key []byte}{{money.ModuleName,lk},{banktypes.StoreKey,sk},{banktypes.StoreKey,rk}}{
    proof(src,h,v.store,v.key,stored.Root.Hash)
   }
   return ibcProcessDirection{src.spec.Network,dst.spec.Network,ct,ut,hex.EncodeToString(next.AppHash),hex.EncodeToString(dest.AppHash),h,uh,3,true,true}
  }
  ab,ba:=relay(a,b),relay(b,a);require.NotEqual(t,ab.SourceAppHash,ba.SourceAppHash)
  handshake:=rehearseIBCProcessHandshake(t,codec,a,b,send,wait,header,capture,arm)
  require.Nil(t,beforeBroadcast)
  require.Len(t,interruptions,2);require.Equal(t,12,preparedCount)
  require.NotEqual(t,interruptions[0].WorkerPID,interruptions[1].WorkerPID)
  require.NotEqual(t,interruptions[0].TxSHA256,interruptions[1].TxSHA256)
  require.Zero(t,codec.LastBlockHeight())
  binary,err:=executablePin();require.NoError(t,err)
  raw,err:=json.Marshal(map[string]any{"schema":"inpinity.native-ibc-process-review.v1","test_binary_sha256":binary,"genesis_root":money.GenesisRoot,
   "worker_pids":[]int{a.pid,b.pid},"controller_pid":os.Getpid(),"genesis_sha256":[]string{a.spec.GenesisPin,b.spec.GenesisPin},
   "directions":[]ibcProcessDirection{ab,ba},"handshake":handshake,"separate_os_processes":true,"relay_transport":"loopback_http_jsonrpc",
   "public_rpc_enabled":false,"packet_relay_completed":handshake.PacketRelayCompleted,
   "broadcast_interruptions":interruptions,"external_relayer":false,"independent_operators_authenticated":false,"production_authorized":false})
  require.NoError(t,err)
  if output:=os.Getenv("INPINITY_NATIVE_IBC_PROCESS_REPORT");output!=""{require.NoError(t,localExclusive(output,raw))}
  if output:=os.Getenv("INPINITY_NATIVE_IBC_TRUST_ANCHOR");output!=""{
   anchors:=[]map[string]any{}
   for _,side:=range []*ibcRemoteSide{a,b}{
    _,v:=side.vals.GetByIndex(0);require.NotNil(t,v)
    require.Equal(t,int64(1),v.VotingPower);require.Equal(t,"ed25519",v.PubKey.Type())
    anchors=append(anchors,map[string]any{"network":side.spec.Network,"genesis_sha256":side.spec.GenesisPin,
     "validator_pubkey_hex":hex.EncodeToString(v.PubKey.Bytes()),"validator_set_hash":hex.EncodeToString(side.vals.Hash())})
   }
   anchor,err:=json.Marshal(map[string]any{"schema":"inpinity.relay-fixture-anchor.v1","networks":anchors})
   require.NoError(t,err);require.NoError(t,localExclusive(output,anchor))
  }
  t.Logf("separate process evidence: %d bytes sha256=%s",len(raw),reviewSHA(raw));return nil
 }))
}
