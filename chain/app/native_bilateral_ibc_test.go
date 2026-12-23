//go:build native_ibc_review

package app

import(
 "bytes"
 "context"
 "encoding/json"
 "encoding/hex"
 "math/rand"
 "os"
 "path/filepath"
 "testing"
 "time"

 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtcfg "github.com/cometbft/cometbft/config"
 cmtlog "github.com/cometbft/cometbft/libs/log"
 cmtnode "github.com/cometbft/cometbft/node"
 "github.com/cometbft/cometbft/p2p"
 "github.com/cometbft/cometbft/privval"
 "github.com/cometbft/cometbft/proxy"
 cmtlocal "github.com/cometbft/cometbft/rpc/client/local"
 cmttypes "github.com/cometbft/cometbft/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 "github.com/cosmos/cosmos-sdk/server"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 clienttypes "github.com/cosmos/ibc-go/v11/modules/core/02-client/types"
 commitmenttypes "github.com/cosmos/ibc-go/v11/modules/core/23-commitment/types"
 host "github.com/cosmos/ibc-go/v11/modules/core/24-host"
 ibcexported "github.com/cosmos/ibc-go/v11/modules/core/exported"
 ibctm "github.com/cosmos/ibc-go/v11/modules/light-clients/07-tendermint"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type liveIBCSide struct{
 network string
 config *cmtcfg.Config
 signer *privval.FilePV
 nodeKey *p2p.NodeKey
 owner *secp256k1.PrivKey
 vals *cmttypes.ValidatorSet
 options *nativeReleaseOptions
 app *App
 rpc *cmtlocal.Local
}

type liveIBCObservation struct{
 Source,Destination,ClientID string
 SourceHeight,DestinationHeight int64
 CreateTx,UpdateTx,SourceAppHash,DestinationAppHash string
 MembershipsVerified int
 InvalidUpdateRejected,ClientCommitted,DestinationMembershipVerified bool
}

// Two separate consensus engines, chain IDs, validator keys and persistent
// SDK databases; both nodes run in the same disposable test process.
// Initial trust is explicitly pinned to the generated Genesis validator
// set. Local RPC submits real signed SDK transactions, not direct handlers.
// No public endpoints, external relayer or independent operators.
// Construct both apps before starting either node because
// the review helpers temporarily set SDK process-global denomination units.
func TestNativeBilateralCommittedIBCClients(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),180*time.Second);defer cancel()
 prepare:=func(network string)*liveIBCSide{
  t.Helper()
  cfg:=reviewNodeConfig(t.TempDir());cmtcfg.EnsureRoot(cfg.RootDir)
  cfg.RPC.TimeoutBroadcastTxCommit=15*time.Second
  require.NoError(t,cfg.ValidateBasic())
  signer:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());signer.Save()
  pub,err:=signer.GetPubKey();require.NoError(t,err)
  nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());require.NoError(t,err)
  v:=cmttypes.GenesisValidator{Address:pub.Address(),PubKey:pub,Power:1}
  owner:=secp256k1.GenPrivKey()
  raw,err:=nativeDaemonGenesisWithOwner([]cmttypes.GenesisValidator{v},productionGenesisArtifactsDir(t),owner)
  require.NoError(t,err)
  doc:=cmttypes.GenesisDoc{GenesisTime:time.Now().UTC(),ChainID:network,InitialHeight:1,
   ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:[]cmttypes.GenesisValidator{v},AppState:raw}
  require.NoError(t,doc.ValidateAndComplete());require.NoError(t,doc.SaveAs(cfg.GenesisFile()))
  saved,err:=cmttypes.GenesisDocFromFile(cfg.GenesisFile());require.NoError(t,err)
  n,err:=newNativeReleaseOptions(cfg.RootDir);require.NoError(t,err)
  n.network=network;n.genesisPin=reviewSHA(saved.AppState)
  return &liveIBCSide{network:network,config:cfg,signer:signer,nodeKey:nk,owner:owner,
   vals:cmttypes.NewValidatorSet([]*cmttypes.Validator{cmttypes.NewValidator(pub,1)}),options:n}
 }
 a,b:=prepare(nativeReleaseNetwork),prepare("inpinity-ibc-review-destination-1")
 require.NotEqual(t,a.network,b.network);require.NotEqual(t,a.vals.Hash(),b.vals.Hash())
 require.NotEqual(t,a.nodeKey.ID(),b.nodeKey.ID());require.NotEqual(t,a.options.genesisPin,b.options.genesisPin)
 open:=func(s *liveIBCSide,fn func()error)error{
  db,err:=dbm.NewGoLevelDB("application",filepath.Join(s.config.RootDir,"data"),nil)
  if err!=nil{return err};defer db.Close()
  return withNativeReviewOptions(s.options,db,func(app *App)error{s.app=app;return fn()})
 }
 wait:=func(s *liveIBCSide,height int64){
  t.Helper()
  for{
   status,err:=s.rpc.Status(ctx);require.NoError(t,err);require.Equal(t,s.network,status.NodeInfo.Network)
   if status.SyncInfo.LatestBlockHeight>=height&&!status.SyncInfo.CatchingUp{return}
   select{case <-ctx.Done():t.Fatal(ctx.Err());case <-time.After(100*time.Millisecond):}
  }
 }
 run:=func(s *liveIBCSide)func(){
  t.Helper()
  node,err:=cmtnode.NewNodeWithContext(ctx,s.config,s.signer,s.nodeKey,
   proxy.NewLocalClientCreator(server.NewCometABCIWrapper(s.app)),cmtnode.DefaultGenesisDocProviderFunc(s.config),
   cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(s.config.Instrumentation),cmtlog.NewNopLogger())
  require.NoError(t,err);require.NoError(t,node.Start())
  s.rpc=cmtlocal.New(node)
  return func(){require.NoError(t,node.Stop())}
 }
 header:=func(s *liveIBCSide,h int64)*cmttypes.SignedHeader{
  t.Helper()
  r,err:=s.rpc.Commit(ctx,&h);require.NoError(t,err)
  sh:=r.SignedHeader
  require.NotNil(t,sh.Header);require.NotNil(t,sh.Commit)
  require.Equal(t,h,sh.Height);require.Equal(t,s.network,sh.ChainID)
  require.Equal(t,s.vals.Hash(),[]byte(sh.ValidatorsHash));require.Equal(t,s.vals.Hash(),[]byte(sh.NextValidatorsHash))
  require.Equal(t,[]byte(sh.Hash()),[]byte(sh.Commit.BlockID.Hash))
  require.NoError(t,s.vals.VerifyCommit(s.network,sh.Commit.BlockID,h,sh.Commit))
  return &sh
 }
 query:=func(s *liveIBCSide,h int64)sdk.Context{
  t.Helper()
  q,err:=s.app.CreateQueryContext(h,false);require.NoError(t,err)
  return q.WithChainID(s.network)
 }
 // All transaction bytes enter the real consensus engine via local RPC.
 // Account sequence comes from the last committed transaction of this
 // fixture's exclusive signer. RPC Status can expose a newly stored
 // consensus block before the application has committed that height.
 // Genesis funds are already available at height 2, and no other actor
 // sends transactions for either generated owner.
 lastReceipt:=map[*liveIBCSide]int64{a:2,b:2}
 send:=func(s *liveIBCSide,msg sdk.Msg,ok bool)(int64,string){
  t.Helper()
  owner:=sdk.AccAddress(s.owner.PubKey().Address())
  acc:=s.app.AuthKeeper.GetAccount(query(s,lastReceipt[s]),owner);require.NotNil(t,acc)
  fee:=sdk.NewCoins(sdk.NewCoin("uinpi",sdkmath.NewInt(10000000000000000)))
  tx,err:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(42)),s.app.TxConfig(),[]sdk.Msg{msg},fee,
   3000000,s.network,[]uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},s.owner)
  require.NoError(t,err);raw,err:=s.app.TxConfig().TxEncoder()(tx);require.NoError(t,err)
  receipt,err:=s.rpc.BroadcastTxCommit(ctx,cmttypes.Tx(raw));require.NoError(t,err)
  require.Equal(t,cmttypes.Tx(raw).Hash(),[]byte(receipt.Hash))
  if ok{
   require.Zero(t,receipt.CheckTx.Code,receipt.CheckTx.Log);require.Zero(t,receipt.TxResult.Code,receipt.TxResult.Log)
   require.Positive(t,receipt.Height)
  }else{require.True(t,receipt.CheckTx.Code!=0||receipt.TxResult.Code!=0,"invalid client update accepted")}
  if receipt.Height>0{
   require.GreaterOrEqual(t,receipt.Height,lastReceipt[s])
   wait(s,receipt.Height+1)
   // Even failed DeliverTx can charge fees and increment sequence.
   // CheckTx-only rejection has no committed height and changes nothing.
   lastReceipt[s]=receipt.Height
  }
  return receipt.Height,reviewSHA(raw)
 }
 proof:=func(s *liveIBCSide,h int64,store string,key []byte,root []byte)([]byte,[]byte){
  t.Helper()
  r,err:=s.app.Query(ctx,&abci.RequestQuery{Path:"/store/"+store+"/key",Height:h,Data:key,Prove:true})
  require.NoError(t,err);require.Zero(t,r.Code,r.Log);require.Equal(t,h,r.Height)
  require.Equal(t,key,r.Key);require.NotNil(t,r.ProofOps)
  require.Len(t,r.ProofOps.Ops,2)
  p,err:=commitmenttypes.ConvertProofs(r.ProofOps);require.NoError(t,err)
  path:=commitmenttypes.NewMerklePath([]byte(store),key)
  if len(r.Value)==0{
   require.NoError(t,p.VerifyNonMembership(commitmenttypes.GetSDKSpecs(),commitmenttypes.NewMerkleRoot(root),path))
  }else{
   require.NoError(t,p.VerifyMembership(commitmenttypes.GetSDKSpecs(),commitmenttypes.NewMerkleRoot(root),path,r.Value))
  }
  raw,err:=s.app.AppCodec().Marshal(&p);require.NoError(t,err)
  return r.Value,raw
 }
 relay:=func(src,dst *liveIBCSide)liveIBCObservation{
  t.Helper()
  const h=int64(2)
  first,next:=header(src,h),header(src,h+1)
  require.Equal(t,[]byte(first.Hash()),[]byte(next.LastBlockID.Hash))
  require.Len(t,next.AppHash,32);require.True(t,next.Time.After(first.Time))
  trusted:=clienttypes.NewHeight(clienttypes.ParseChainID(src.network),uint64(h))
  height:=clienttypes.NewHeight(trusted.RevisionNumber,uint64(h+1))
  owner:=sdk.AccAddress(dst.owner.PubKey().Address()).String()
  cs:=ibctm.NewClientState(src.network,ibctm.Fraction{Numerator:1,Denominator:3},
   time.Hour,24*time.Hour,time.Minute,trusted,commitmenttypes.GetSDKSpecs(),nil)
  cons:=ibctm.NewConsensusState(first.Time,commitmenttypes.NewMerkleRoot(first.AppHash),first.NextValidatorsHash)
  create,err:=clienttypes.NewMsgCreateClient(cs,cons,owner);require.NoError(t,err)
  createHeight,createHash:=send(dst,create,true)
  const id="07-tendermint-0" // fresh destination, first client
  ck:=dst.app.IBCKeeper.ClientKeeper
  require.Equal(t,trusted,ck.GetClientLatestHeight(query(dst,createHeight),id))
  pv,err:=src.vals.ToProto();require.NoError(t,err);pv.TotalVotingPower=src.vals.TotalVotingPower()
  update:=&ibctm.Header{SignedHeader:&cmtproto.SignedHeader{Header:next.Header.ToProto(),Commit:next.Commit.ToProto()},
   ValidatorSet:pv,TrustedHeight:trusted,TrustedValidators:pv}
  require.NoError(t,update.ValidateBasic())
  var bad ibctm.Header
  require.NoError(t,dst.app.AppCodec().Unmarshal(dst.app.AppCodec().MustMarshal(update),&bad))
  bad.Header.AppHash[0]^=1
  rejected,err:=clienttypes.NewMsgUpdateClient(id,&bad,owner);require.NoError(t,err)
  failedHeight,_:=send(dst,rejected,false)
  if failedHeight==0{failedHeight=createHeight}
  require.Equal(t,trusted,ck.GetClientLatestHeight(query(dst,failedHeight),id))
  valid,err:=clienttypes.NewMsgUpdateClient(id,update,owner);require.NoError(t,err)
  updateHeight,updateHash:=send(dst,valid,true)
  dq:=query(dst,updateHeight)
  require.Equal(t,height,ck.GetClientLatestHeight(dq,id))
  signedDest:=header(dst,updateHeight+1)
  dq=dq.WithBlockTime(signedDest.Time)
  lk,sk,rk,err:=money.NativeMonetaryProofKeys();require.NoError(t,err)
  for _,v:=range []struct{store string;key []byte}{{money.ModuleName,lk},{banktypes.StoreKey,sk},{banktypes.StoreKey,rk}}{
   value,p:=proof(src,h,v.store,v.key,next.AppHash)
   path:=commitmenttypes.NewMerklePath([]byte(v.store),v.key)
   require.NoError(t,ck.VerifyMembership(dq,id,height,0,0,p,path,value))
   wrong:=bytes.Clone(value);wrong[0]^=1
   require.Error(t,ck.VerifyMembership(dq,id,height,0,0,p,path,wrong))
  }
  // The destination client consensus state itself must be included in
  // a real destination commit, not merely visible in a working cache.
  key:=host.FullConsensusStateKey(id,height)
  value,_:=proof(dst,updateHeight,ibcexported.StoreKey,key,signedDest.AppHash)
  var stored ibctm.ConsensusState
  // Client consensus state is stored as protobuf Any by IBC's provider.
  decoded,err:=clienttypes.UnmarshalConsensusState(dst.app.AppCodec(),value);require.NoError(t,err)
  p,ok:=decoded.(*ibctm.ConsensusState);require.True(t,ok);stored=*p
  require.Equal(t,[]byte(next.AppHash),stored.Root.Hash)
  require.True(t,next.Time.Equal(stored.Timestamp))
  for _,s:=range []*liveIBCSide{src,dst}{
   k,err:=money.New(s.options.key,s.app.BankKeeper,s.options.monetaryConfig());require.NoError(t,err)
   report,err:=k.VerifyBlockSettlement(query(s,lastReceipt[s]));require.NoError(t,err)
   require.True(t,report.ExternalBurned.IsZero())
  }
  return liveIBCObservation{src.network,dst.network,id,h,updateHeight,createHash,updateHash,
   hex.EncodeToString(next.AppHash),hex.EncodeToString(signedDest.AppHash),3,true,true,true}
 }
 require.NoError(t,open(a,func()error{return open(b,func()error{
  stopA:=run(a);defer stopA()
  stopB:=run(b);defer stopB()
  wait(a,4);wait(b,4)
  ab:=relay(a,b);ba:=relay(b,a)
  require.NotEqual(t,ab.SourceAppHash,ba.SourceAppHash)
  handshake:=rehearseLiveIBCHandshake(t,a,b,send,wait,header,query,proof)
  binary,err:=executablePin();require.NoError(t,err)
  raw,err:=json.Marshal(map[string]any{"schema":"inpinity.native-bilateral-client-review.v1",
   "test_binary_sha256":binary,"genesis_root":money.GenesisRoot,
   "directions":[]liveIBCObservation{ab,ba},"handshake":handshake,"separate_consensus_engines":true,
   "separate_os_processes":false,"independent_operators_authenticated":false,
   "packet_relay_completed":handshake.PacketRelayCompleted,"production_authorized":false})
  require.NoError(t,err)
  if output:=os.Getenv("INPINITY_NATIVE_IBC_REPORT");output!=""{
   require.NoError(t,localExclusive(output,raw))
  }
  t.Log(string(raw));return nil
 })}))
}
