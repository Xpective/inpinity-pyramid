//go:build inpinity_evm_candidate && native_network_review

package app

import (
 "bytes"
 "context"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "math/big"
 "math/rand"
 "net"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "testing"
 "time"

 "cosmossdk.io/log/v2"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 cmtcfg "github.com/cometbft/cometbft/config"
 cmtjson "github.com/cometbft/cometbft/libs/json"
 cmtlog "github.com/cometbft/cometbft/libs/log"
 cmtnode "github.com/cometbft/cometbft/node"
 "github.com/cometbft/cometbft/p2p"
 "github.com/cometbft/cometbft/privval"
 "github.com/cometbft/cometbft/proxy"
 cmtclient "github.com/cometbft/cometbft/rpc/client"
 cmthttp "github.com/cometbft/cometbft/rpc/client/http"
 cmttypes "github.com/cometbft/cometbft/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 "github.com/cosmos/cosmos-sdk/server"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
 slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
 "github.com/ethereum/go-ethereum/common"
 ethtypes "github.com/ethereum/go-ethereum/core/types"
 "github.com/ethereum/go-ethereum/crypto"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const evmNetworkWorkerEnv="INPINITY_DISPOSABLE_EVM_NETWORK_WORKER"

type evmNetworkSpec struct {
 Network networkReviewSpec
 RPCPorts []int
 Restart bool
}

func evmNetworkConfig(s evmNetworkSpec)(*cmtcfg.Config,error){
 n:=s.Network
 if n.Network!=""||n.Phase!=1||n.Target!=2||n.SnapshotHeight!=0||len(n.SyncRPCPorts)!=0||len(s.RPCPorts)!=4{return nil,fmt.Errorf("EVM disposable network scope")}
 cfg,e:=workerConfig(n);if e!=nil{return nil,e}
 ports:=map[int]bool{}
 for _,p:=range n.Ports{ports[p]=true}
 for _,p:=range s.RPCPorts{if p<1024||p>65535||ports[p]{return nil,fmt.Errorf("EVM RPC port inventory")};ports[p]=true}
 cfg.RPC.ListenAddress=fmt.Sprintf("tcp://127.0.0.1:%d",s.RPCPorts[n.Index])
 cfg.RPC.TimeoutBroadcastTxCommit=20*time.Second
 cfg.TxIndex.Indexer="kv"
 return cfg,cfg.ValidateBasic()
}

func candidateStoreEmpty(ctx sdk.Context,key *storetypes.KVStoreKey)(bool,error){
 it:=ctx.KVStore(key).Iterator(nil,nil)
 empty:=!it.Valid()
 return empty,it.Close()
}

// Lazy fixture block roll-forward within the same message cache. Empty
// heights carry zero candidate gas. This is not a consensus BeginBlock
// hook or total SDK gas meter; stale/corrupt state and large gaps fail.
func prepareEVMNetworkBlock(ctx sdk.Context,key *storetypes.KVStoreKey)error{
 h:=ctx.BlockHeight()
 if ctx.ChainID()!=restoreChain||h<2{return fmt.Errorf("EVM network block scope")}
 kv:=ctx.KVStore(key)
 raw:=kv.Get([]byte{3})
 if raw==nil{
  empty,e:=candidateStoreEmpty(ctx,key);if e!=nil{return e}
  if !empty{return fmt.Errorf("EVM partial initial store")}
  parent:=binary.BigEndian.AppendUint64(nil,uint64(h-1))
  for _,v:=range []uint64{1,0,1000000}{parent=binary.BigEndian.AppendUint64(parent,v)}
  kv.Set([]byte{0},parent)
  writeCandidateBlockGas(ctx,key,monetary.EVMBlockGas{Height:h,Limit:1000000})
  return nil
 }
 if len(raw)!=24{return fmt.Errorf("EVM network gas record")}
 old:=int64(binary.BigEndian.Uint64(raw[:8]))
 if old<2||old>h||h-old>128{return fmt.Errorf("EVM network gas height")}
 at:=ctx.WithBlockHeight(old)
 for old<h{
  var e error
  at,e=advanceCandidateGasBlock(at,key);if e!=nil{return e}
  old=at.BlockHeight()
 }
 _,e:=readCandidateBlockGas(ctx,key)
 return e
}

// Only the tagged disposable test executable can register this runtime.
// The normal chaind, release network and external homes remain excluded.
func TestNativeEVMNetworkWorker(t *testing.T){
 if os.Getenv(evmNetworkWorkerEnv)!="1"{t.Skip("only disposable EVM child")}
 raw,e:=io.ReadAll(io.LimitReader(os.Stdin,65537));require.NoError(t,e);require.LessOrEqual(t,len(raw),65536)
 var s evmNetworkSpec;require.NoError(t,json.Unmarshal(raw,&s))
 cfg,e:=evmNetworkConfig(s);require.NoError(t,e)
 for _,p:=range []string{cfg.GenesisFile(),cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile(),cfg.NodeKeyFile()}{require.NoError(t,localCheckPath(p,false))}
 genesis,e:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,e);require.Equal(t,s.Network.GenesisPin,reviewSHA(genesis))
 doc,e:=cmttypes.GenesisDocFromJSON(genesis);require.NoError(t,e)
 require.Equal(t,restoreChain,doc.ChainID);require.Equal(t,int64(1),doc.InitialHeight);require.Len(t,doc.Validators,4)
 seen:=map[string]bool{}
 for _,v:=range doc.Validators{
  require.Equal(t,int64(1),v.Power);require.NotNil(t,v.PubKey)
  addr:=hex.EncodeToString(v.PubKey.Address());require.Contains(t,s.Network.Addresses,addr);require.False(t,seen[addr]);seen[addr]=true
 }
 signer:=privval.LoadFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile())
 pub,e:=signer.GetPubKey();require.NoError(t,e);require.Equal(t,s.Network.Addresses[s.Network.Index],hex.EncodeToString(pub.Address()))
 nk,e:=p2p.LoadNodeKey(cfg.NodeKeyFile());require.NoError(t,e);require.Equal(t,s.Network.IDs[s.Network.Index],string(nk.ID()))
 db,e:=dbm.NewGoLevelDB("application",filepath.Join(cfg.RootDir,"data"),nil);require.NoError(t,e);defer db.Close()
 key:=storetypes.NewKVStoreKey(money.EVMReceiptFixtureStore)
 citizen:=storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
 a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:cfg.RootDir},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(citizen,key)})
 if s.Restart{require.Positive(t,a.LastBlockHeight())}else{require.Zero(t,a.LastBlockHeight())}
 k,e:=escrow.NewNativeFixture(citizen,a.BankKeeper,restoreChain);require.NoError(t,e)
 handler,e:=bindCandidateDelivery(a,k,key);require.NoError(t,e)
 fixtureServer{deposits:k}.registerWithEVM(a,nil,nil,nil,nil,func(c sdk.Context,relay sdk.AccAddress,raw string)error{
  if c.ChainID()!=restoreChain||c.ExecMode()!=sdk.ExecModeFinalize{return fmt.Errorf("EVM worker delivery scope")}
  child,write:=c.CacheContext()
  empty,e:=candidateStoreEmpty(child,citizen);if e!=nil{return e}
  if empty{if e=k.InitNativeFixture(child);e!=nil{return e}}
  if e=prepareEVMNetworkBlock(child,key);e!=nil{return e}
  if e=handler(child,relay,raw);e!=nil{return e}
  write();return nil
 })
 // Bootstrap does not authorize direct custody transfers. After profile
 // initialization the existing Citizen hook is the sole fixture policy.
 a.BankKeeper.AppendSendRestriction(func(c context.Context,from,to sdk.AccAddress,coins sdk.Coins)(sdk.AccAddress,error){
  ctx:=sdk.UnwrapSDKContext(c)
  empty,e:=candidateStoreEmpty(ctx,citizen);if e!=nil{return nil,e}
  if !empty{return k.Observe(c,from,to,coins)}
  if len(from)==32||(len(from)==20&&to.Equals(escrow.NativeVault(from))){return nil,fmt.Errorf("uninitialized Citizen custody")}
  return to,nil
 })
 ctx,cancel:=context.WithTimeout(context.Background(),240*time.Second);defer cancel()
 node,e:=cmtnode.NewNodeWithContext(ctx,cfg,signer,nk,proxy.NewLocalClientCreator(server.NewCometABCIWrapper(a)),cmtnode.DefaultGenesisDocProviderFunc(cfg),cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewTMLogger(cmtlog.NewSyncWriter(os.Stdout)))
 require.NoError(t,e);require.NoError(t,node.Start())
 defer func(){require.NoError(t,node.Stop())}()
 ticker:=time.NewTicker(100*time.Millisecond);defer ticker.Stop()
 for{
  _,e=os.Stat(filepath.Join(cfg.RootDir,"stop"))
  if e==nil{return}
  require.True(t,os.IsNotExist(e))
  select{case <-ctx.Done():t.Fatal(ctx.Err());case <-ticker.C:}
 }
}

// Four actual loopback CometBFT validator processes, fresh keys and
// identical pinned genesis. Coordinator never reads their application DB.
// Receipts are obtained via ABCI queries and authenticated to signed H/H+1
// and actual SDK envelope Merkle inclusion. One node is stopped/reopened
// using its own untouched consensus home. No external operator claim.
func TestNativeEVMFourProcessNetwork(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),210*time.Second);defer cancel()
 root,e:=os.MkdirTemp("","inpinity-native-network-review-");require.NoError(t,e)
 t.Cleanup(func(){_ = os.RemoveAll(root)})
 root,e=filepath.EvalSymlinks(root);require.NoError(t,e)
 spec:=evmNetworkSpec{Network:networkReviewSpec{Root:root,Phase:1,Target:2}}
 var listeners []net.Listener
 port:=func()int{
  l,e:=net.Listen("tcp4","127.0.0.1:0");require.NoError(t,e);listeners=append(listeners,l);t.Cleanup(func(){_ = l.Close()});return l.Addr().(*net.TCPAddr).Port
 }
 var validators []cmttypes.GenesisValidator
 var list []*cmttypes.Validator
 for i:=0;i<4;i++{
  spec.Network.Ports=append(spec.Network.Ports,port());spec.RPCPorts=append(spec.RPCPorts,port())
  cfg:=reviewNodeConfig(filepath.Join(root,fmt.Sprintf("node%d",i)));cmtcfg.EnsureRoot(cfg.RootDir)
  pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
  pub,e:=pv.GetPubKey();require.NoError(t,e)
  nk,e:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());require.NoError(t,e)
  validators=append(validators,cmttypes.GenesisValidator{Address:pub.Address(),PubKey:pub,Power:1})
  list=append(list,cmttypes.NewValidator(pub,1))
  spec.Network.IDs=append(spec.Network.IDs,string(nk.ID()));spec.Network.Addresses=append(spec.Network.Addresses,hex.EncodeToString(pub.Address()))
 }
 vals:=cmttypes.NewValidatorSet(list)
 relayKey:=secp256k1.GenPrivKey();relay:=sdk.AccAddress(relayKey.PubKey().Address())
 secret,e:=crypto.GenerateKey();require.NoError(t,e)
 eth:=crypto.PubkeyToAddress(secret.PublicKey);sender:=sdk.AccAddress(eth.Bytes())
 require.NotEqual(t,relay,sender)
 codecDB:=dbm.NewMemDB();defer codecDB.Close()
 codec:=New(log.NewNopLogger(),codecDB,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain))
 fixtureServer{}.registerWithEVM(codec,nil,nil,nil,nil,nil)
 cdc:=codec.AppCodec()
 state,e:=simtestutil.GenesisStateWithValSet(cdc,codec.DefaultGenesis(),vals,[]authtypes.GenesisAccount{authtypes.NewBaseAccount(relay,relayKey.PubKey(),0,0),authtypes.NewBaseAccount(sender,nil,1,0)},
  banktypes.Balance{Address:relay.String(),Coins:sdk.NewCoins(sdk.NewCoin(lock.NativeDenom,escrow.NativeDeposit().Amount.MulRaw(2)))},
  banktypes.Balance{Address:sender.String(),Coins:sdk.NewCoins(sdk.NewInt64Coin(lock.NativeDenom,10000000))})
 require.NoError(t,e)
 // SDK test helper credits one bonded amount to the bank pool while
 // total supply includes all validators; reconcile the actual four.
 var bank banktypes.GenesisState;require.NoError(t,cdc.UnmarshalJSON(state[banktypes.ModuleName],&bank))
 found:=false
 for i,b:=range bank.Balances{if b.Address==authtypes.NewModuleAddress(stakingtypes.BondedPoolName).String(){
  bank.Balances[i].Coins=sdk.NewCoins(sdk.NewCoin(sdk.DefaultBondDenom,sdk.DefaultPowerReduction.MulRaw(4)));found=true
 }}
 require.True(t,found);state[banktypes.ModuleName]=cdc.MustMarshalJSON(&bank)
 // Match the native review Genesis builder: imported bonded validators
 // require signing information before the real slashing BeginBlocker.
 var slash slashingtypes.GenesisState
 require.NoError(t,cdc.UnmarshalJSON(state[slashingtypes.ModuleName],&slash))
 slash.SigningInfos=nil
 for _,v:=range vals.Validators{
  cons:=sdk.ConsAddress(v.Address)
  slash.SigningInfos=append(slash.SigningInfos,slashingtypes.SigningInfo{Address:cons.String(),
   ValidatorSigningInfo:slashingtypes.NewValidatorSigningInfo(cons,1,0,time.Unix(0,0).UTC(),false,0)})
 }
 state[slashingtypes.ModuleName]=cdc.MustMarshalJSON(&slash)
 var mint minttypes.GenesisState
 require.NoError(t,cdc.UnmarshalJSON(state[minttypes.ModuleName],&mint))
 mint.Params.MintDenom=sdk.DefaultBondDenom
 state[minttypes.ModuleName]=cdc.MustMarshalJSON(&mint)
 g,_:=loadProductionGenesis(t);state["pyramid"]=cdc.MustMarshalJSON(g)
 appState,e:=json.Marshal(state);require.NoError(t,e)
 doc:=cmttypes.GenesisDoc{GenesisTime:time.Now().UTC(),ChainID:restoreChain,InitialHeight:1,ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:validators,AppState:appState}
 require.NoError(t,doc.ValidateAndComplete())
 // Exercise the same Genesis with actual decided votes before spawning
 // workers. The coordinator is disposable and never joins consensus.
 params:=doc.ConsensusParams.ToProto()
 _,e=codec.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:doc.GenesisTime,AppStateBytes:appState,ConsensusParams:&params})
 require.NoError(t,e)
 for h:=int64(1);h<=2;h++{
  req:=&abci.RequestFinalizeBlock{Height:h,Time:doc.GenesisTime.Add(time.Duration(h)*time.Second),NextValidatorsHash:vals.Hash(),ProposerAddress:vals.Validators[0].Address}
  if h==2{for _,v:=range vals.Validators{req.DecidedLastCommit.Votes=append(req.DecidedLastCommit.Votes,abci.VoteInfo{Validator:abci.Validator{Address:v.Address,Power:1},BlockIdFlag:cmtproto.BlockIDFlagCommit})}}
  _,e=codec.FinalizeBlock(req);require.NoError(t,e)
  _,e=codec.Commit();require.NoError(t,e)
 }
 t.Log("EVM network Genesis and decided-vote BeginBlock preflight passed")
 var genesis []byte
 for i:=0;i<4;i++{
  cfg:=reviewNodeConfig(filepath.Join(root,fmt.Sprintf("node%d",i)));require.NoError(t,doc.SaveAs(cfg.GenesisFile()))
  raw,e:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,e)
  if i==0{genesis=raw;spec.Network.GenesisPin=reviewSHA(raw)}else{require.Equal(t,genesis,raw)}
 }
 for _,l:=range listeners{require.NoError(t,l.Close())}
 exe,e:=os.Executable();require.NoError(t,e)
 type child struct{cmd *exec.Cmd;done chan error;rpc *cmthttp.HTTP;home,log string;active bool}
 children:=make([]*child,4)
 stop:=func(x *child){
  if x==nil||!x.active{return};x.active=false
  _=localExclusive(filepath.Join(x.home,"stop"),nil)
  select{
  case e:=<-x.done:
   if e!=nil{raw,_:=boundedReviewRead(x.log,256*1024);t.Errorf("EVM worker %d: %v\n%s",x.cmd.Process.Pid,e,raw)}
  case <-time.After(15*time.Second):_ = x.cmd.Process.Kill();<-x.done;t.Errorf("EVM worker shutdown timeout")
  }
 }
 defer func(){
  for _,x:=range children{stop(x)}
  if t.Failed(){for i,x:=range children{if x!=nil{t.Logf("worker %d final log tail:\n%s",i,evmWorkerLogTail(x.log))}}}
 }()
 start:=func(i int,restart bool)*child{
  t.Helper()
  sub:=spec;sub.Network.Index=i;sub.Restart=restart
  cfg,e:=evmNetworkConfig(sub);require.NoError(t,e)
  raw,e:=json.Marshal(sub);require.NoError(t,e)
  if restart{require.NoError(t,os.Remove(filepath.Join(cfg.RootDir,"stop")))}
  path:=filepath.Join(cfg.RootDir,fmt.Sprintf("worker-%t.log",restart))
  logFile,e:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);require.NoError(t,e)
  cmd:=exec.Command(exe,"-test.run=^TestNativeEVMNetworkWorker$","-test.v","-test.timeout=5m")
  cmd.Env=append(os.Environ(),evmNetworkWorkerEnv+"=1","GOMAXPROCS=2");cmd.Stdin=bytes.NewReader(raw);cmd.Stdout=logFile;cmd.Stderr=logFile
  e=cmd.Start();logFile.Close();require.NoError(t,e)
  x:=&child{cmd:cmd,done:make(chan error,1),home:cfg.RootDir,log:path,active:true};children[i]=x
  go func(){x.done<-cmd.Wait()}()
  address:=fmt.Sprintf("127.0.0.1:%d",sub.RPCPorts[i])
  dial:=&net.Dialer{Timeout:2*time.Second}
  transport:=&http.Transport{DialContext:func(c context.Context,network,addr string)(net.Conn,error){if addr!=address{return nil,fmt.Errorf("non-fixture RPC")};return dial.DialContext(c,"tcp4",addr)},MaxIdleConnsPerHost:2,IdleConnTimeout:5*time.Second}
  t.Cleanup(transport.CloseIdleConnections)
  x.rpc,e=cmthttp.NewWithClient("http://"+address,"/websocket",&http.Client{Transport:transport,Timeout:25*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}})
  require.NoError(t,e)
  return x
 }
 for i:=0;i<4;i++{start(i,false)}
 wait:=func(i int,h int64){
  t.Helper();x:=children[i]
  var lastHeight int64
  var lastError error
  for{
   select{
   case err:=<-x.done:
    x.active=false
    t.Fatalf("EVM worker %d exited before height %d: %v\n%s",i,h,err,evmWorkerLogTail(x.log))
   default:
   }
   status,e:=x.rpc.Status(ctx)
   lastError=e
   if e==nil{
    require.Equal(t,restoreChain,status.NodeInfo.Network);require.Equal(t,spec.Network.IDs[i],string(status.NodeInfo.ID()))
    lastHeight=status.SyncInfo.LatestBlockHeight
    info,e:=x.rpc.ABCIInfo(ctx);lastError=e
    if e==nil&&lastHeight>=h&&info.Response.LastBlockHeight>=h&&!status.SyncInfo.CatchingUp{return}
   }
   select{case <-ctx.Done():t.Fatalf("EVM worker %d at height %d, target %d, last RPC error %v: %v",i,lastHeight,h,lastError,ctx.Err());case <-time.After(100*time.Millisecond):}
  }
 }
 for i:=0;i<4;i++{wait(i,3)}
 account:=func(addr sdk.AccAddress)sdk.AccountI{
  req,e:=cdc.Marshal(&authtypes.QueryAccountRequest{Address:addr.String()});require.NoError(t,e)
  r,e:=children[0].rpc.ABCIQueryWithOptions(ctx,"/cosmos.auth.v1beta1.Query/Account",req,cmtclient.ABCIQueryOptions{});require.NoError(t,e);require.Zero(t,r.Response.Code,r.Response.Log)
  var response authtypes.QueryAccountResponse;require.NoError(t,cdc.Unmarshal(r.Response.Value,&response))
  var acc sdk.AccountI;require.NoError(t,cdc.UnpackAny(response.Account,&acc));require.NotNil(t,acc);require.Equal(t,addr,acc.GetAddress());return acc
 }
 send:=func(to *common.Address,data []byte,nonce uint64)(int64,string,[]byte){
  t.Helper()
  id:=big.NewInt(nativeEVMCandidateChainID)
  tx:=ethtypes.NewTx(&ethtypes.DynamicFeeTx{ChainID:id,Nonce:nonce,GasTipCap:big.NewInt(2),GasFeeCap:big.NewInt(5),Gas:150000,To:to,Data:data})
  signed,e:=ethtypes.SignTx(tx,ethtypes.LatestSignerForChainID(id),secret);require.NoError(t,e)
  raw,e:=signed.MarshalBinary();require.NoError(t,e)
  a:=account(relay)
  envelope,e:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(42)),codec.TxConfig(),[]sdk.Msg{&MsgEVMDeliveryFixture{Owner:relay.String(),Raw:hex.EncodeToString(raw)}},nil,8000000,restoreChain,[]uint64{a.GetAccountNumber()},[]uint64{a.GetSequence()},relayKey);require.NoError(t,e)
  txRaw,e:=codec.TxConfig().TxEncoder()(envelope);require.NoError(t,e)
  result,e:=children[0].rpc.BroadcastTxCommit(ctx,cmttypes.Tx(txRaw));require.NoError(t,e);require.Zero(t,result.CheckTx.Code,result.CheckTx.Log);require.Zero(t,result.TxResult.Code,result.TxResult.Log);require.Equal(t,cmttypes.Tx(txRaw).Hash(),[]byte(result.Hash));require.Positive(t,result.Height)
  wait(0,result.Height+2)
  return result.Height,hex.EncodeToString(signed.Hash().Bytes()),txRaw
 }
 nonce:=account(sender).GetSequence()
 addr:=crypto.CreateAddress(eth,nonce)
 _,_,_=send(nil,candidateInit(candidateRuntime(false)),nonce)
 h,txHash,txRaw:=send(&addr,nil,nonce+1)
 var chosen money.EVMReceiptProof
 var verified money.EVMReceiptVerified
 observe:=func(i int,h int64,txHash string,txRaw []byte,expectedNonce uint64)(money.EVMReceiptProof,money.EVMReceiptVerified){
  t.Helper();wait(i,h+2);rpc:=children[i].rpc
  first,e:=rpc.Commit(ctx,&h);require.NoError(t,e);require.True(t,first.CanonicalCommit)
  nextHeight:=h+1;next,e:=rpc.Commit(ctx,&nextHeight);require.NoError(t,e);require.True(t,next.CanonicalCommit)
  block,e:=rpc.Block(ctx,&h);require.NoError(t,e);require.Equal(t,first.SignedHeader.Hash(),block.Block.Hash())
  index:=block.Block.Data.Txs.Index(cmttypes.Tx(txRaw));require.GreaterOrEqual(t,index,0)
  firstRaw,e:=cmtjson.Marshal(first.SignedHeader);require.NoError(t,e)
  nextRaw,e:=cmtjson.Marshal(next.SignedHeader);require.NoError(t,e)
  txProof,e:=cmtjson.Marshal(block.Block.Data.Txs.Proof(index));require.NoError(t,e)
  hash,e:=hex.DecodeString(txHash);require.NoError(t,e)
  query,e:=rpc.ABCIQueryWithOptions(ctx,"/store/"+money.EVMReceiptFixtureStore+"/key",append([]byte{4},hash...),cmtclient.ABCIQueryOptions{Height:h,Prove:true});require.NoError(t,e);q:=query.Response;require.Zero(t,q.Code,q.Log);require.Equal(t,h,q.Height)
  proof:=money.EVMReceiptProof{Schema:"inpinity.evm-candidate-proof.v1",GenesisSHA256:spec.Network.GenesisPin,First:firstRaw,Following:nextRaw,EnvelopeProof:txProof,Key:q.Key,Value:q.Value,Proof:q.ProofOps}
  v,e:=money.VerifyEVMReceiptProof(genesis,spec.Network.GenesisPin,txHash,proof);require.NoError(t,e)
  require.Equal(t,"success",v.Receipt.Status);require.Equal(t,expectedNonce,v.Receipt.Nonce);require.Equal(t,hex.EncodeToString(addr.Bytes()),v.Receipt.Contract)
  require.Equal(t,hex.EncodeToString(common.BytesToHash([]byte{42}).Bytes()),v.Receipt.SlotAfter)
  slotKey:=candidateContractKey(2,addr)
  slot,e:=rpc.ABCIQueryWithOptions(ctx,"/store/"+money.EVMReceiptFixtureStore+"/key",slotKey,cmtclient.ABCIQueryOptions{Height:h,Prove:true});require.NoError(t,e);require.Zero(t,slot.Response.Code,slot.Response.Log);require.Equal(t,slotKey,slot.Response.Key)
  require.NoError(t,money.VerifyEVMFixtureMembership(next.SignedHeader.AppHash,money.EVMReceiptFixtureStore,slotKey,slot.Response.Value,slot.Response.ProofOps))
  require.Equal(t,v.Receipt.SlotAfter,hex.EncodeToString(slot.Response.Value))
  return proof,v
 }
 for i:=0;i<4;i++{
  proof,v:=observe(i,h,txHash,txRaw,nonce+1)
  if i==0{chosen,verified=proof,v}else{require.Equal(t,verified,v)}
 }
 bad:=chosen;bad.Value=bytes.Clone(chosen.Value);bad.Value[0]^=1
 _,e=money.VerifyEVMReceiptProof(genesis,spec.Network.GenesisPin,txHash,bad);require.Error(t,e)
 bad=chosen;bad.EnvelopeProof=bytes.Clone(chosen.First)
 _,e=money.VerifyEVMReceiptProof(genesis,spec.Network.GenesisPin,txHash,bad);require.Error(t,e)
 wrongPin:="0"+spec.Network.GenesisPin[1:]
 if wrongPin==spec.Network.GenesisPin{wrongPin="1"+wrongPin[1:]}
 _,e=money.VerifyEVMReceiptProof(genesis,wrongPin,txHash,chosen);require.Error(t,e)
 wrongTx:="0"+txHash[1:];if wrongTx==txHash{wrongTx="1"+wrongTx[1:]}
 _,e=money.VerifyEVMReceiptProof(genesis,spec.Network.GenesisPin,wrongTx,chosen);require.Error(t,e)
 // New signed execution under the remaining three-validator quorum.
 // Rejoin the stopped node from its own untouched consensus home,
 // then roll the other three. This is same-binary recovery, not an
 // upgrade handler or a production validator replacement.
 stop(children[3]);require.False(t,t.Failed())
 offlineHeight,offlineHash,offlineRaw:=send(&addr,nil,nonce+2)
 require.Greater(t,offlineHeight,h)
 _,offlineVerified:=observe(0,offlineHeight,offlineHash,offlineRaw,nonce+2)
 for i:=1;i<3;i++{_,v:=observe(i,offlineHeight,offlineHash,offlineRaw,nonce+2);require.Equal(t,offlineVerified,v)}
 start(3,true)
 _,after:=observe(3,h,txHash,txRaw,nonce+1);require.Equal(t,verified,after)
 _,after=observe(3,offlineHeight,offlineHash,offlineRaw,nonce+2);require.Equal(t,offlineVerified,after)
 wait(3,offlineHeight+2)
 for i:=0;i<3;i++{
  stop(children[i]);require.False(t,t.Failed())
  healthy:=(i+1)%4
  status,e:=children[healthy].rpc.Status(ctx);require.NoError(t,e)
  advanced:=status.SyncInfo.LatestBlockHeight+2
  wait(healthy,advanced)
  start(i,true)
  wait(i,advanced)
  _,again:=observe(i,offlineHeight,offlineHash,offlineRaw,nonce+2);require.Equal(t,offlineVerified,again)
 }
 require.Equal(t,nonce+3,account(sender).GetSequence())
 finalHeight,finalHash,finalRaw:=send(&addr,nil,nonce+3)
 require.Greater(t,finalHeight,offlineHeight)
 finalProof,finalVerified:=observe(0,finalHeight,finalHash,finalRaw,nonce+3)
 for i:=0;i<4;i++{
  _,old:=observe(i,h,txHash,txRaw,nonce+1);require.Equal(t,verified,old)
  _,mid:=observe(i,offlineHeight,offlineHash,offlineRaw,nonce+2);require.Equal(t,offlineVerified,mid)
  _,last:=observe(i,finalHeight,finalHash,finalRaw,nonce+3);require.Equal(t,finalVerified,last)
 }
 require.Equal(t,nonce+4,account(sender).GetSequence())
 require.NotEqual(t,verified.BlockHash,finalVerified.BlockHash)
 require.NotEqual(t,verified.AppHash,finalVerified.AppHash)
 t.Log("EVM receipt continuity: signed call under three-validator quorum and after all four same-binary restarts")
 if out:=os.Getenv("INPINITY_EVM_NETWORK_ARTIFACT_DIR");out!=""{
  require.NoError(t,os.MkdirAll(out,0700))
  proof,e:=json.Marshal(chosen);require.NoError(t,e)
  result,e:=json.Marshal(verified);require.NoError(t,e)
  for name,raw:=range map[string][]byte{"genesis.json":genesis,"receipt-proof.json":proof,"receipt-verified.json":result,"genesis.sha256":[]byte(spec.Network.GenesisPin+"\n"),"transaction.hash":[]byte(txHash+"\n")}{
   require.NoError(t,localExclusive(filepath.Join(out,name),raw))
  }
  post:=filepath.Join(out,"after-restarts");require.NoError(t,os.Mkdir(post,0700))
  proof,e=json.Marshal(finalProof);require.NoError(t,e)
  result,e=json.Marshal(finalVerified);require.NoError(t,e)
  for name,raw:=range map[string][]byte{"genesis.json":genesis,"receipt-proof.json":proof,"receipt-verified.json":result,"genesis.sha256":[]byte(spec.Network.GenesisPin+"\n"),"transaction.hash":[]byte(finalHash+"\n")}{
   require.NoError(t,localExclusive(filepath.Join(post,name),raw))
  }
 }
}

func evmWorkerLogTail(path string)string{
 f,e:=os.Open(path);if e!=nil{return e.Error()};defer f.Close()
 info,e:=f.Stat();if e!=nil{return e.Error()}
 offset:=info.Size()-32768;if offset<0{offset=0}
 if _,e=f.Seek(offset,io.SeekStart);e!=nil{return e.Error()}
 raw,e:=io.ReadAll(io.LimitReader(f,32768));if e!=nil{return e.Error()}
 return string(raw)
}
