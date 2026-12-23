//go:build native_snapshot_review

package app

import (
 "bytes"
 "context"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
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
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type nativeSnapshotChunk struct{ Index uint32; Bytes int; SHA256 string }
type nativeSnapshotManifest struct{
 Schema,Network,GenesisSHA256,GenesisRoot,AppHash,FollowingBlockHash,ArchivePin,SDKSnapshotHash,MetadataSHA256 string
 Height uint64
 Format uint32
 Chunks []nativeSnapshotChunk
}

// The signed successor AppHash is the trust anchor. The manifest binds
// transport bytes only; it is not itself a consensus signature.
func nativeSnapshotInventory(s *abci.Snapshot,chunks [][]byte,p nativeDaemonPoint,genesis string)(nativeSnapshotManifest,error){
 var out nativeSnapshotManifest
 if s==nil||p.Height<2||s.Height!=uint64(p.Height)||s.Format==0||
  s.Chunks==0||s.Chunks>64||len(chunks)!=int(s.Chunks)||len(s.Hash)!=32||
  len(s.Metadata)==0||len(s.Metadata)>65536||!localPinPattern.MatchString(genesis)||
  p.GenesisRoot!=money.GenesisRoot||!localPinPattern.MatchString(p.AppHash)||
  !localPinPattern.MatchString(p.FollowingBlockHash)||!localPinPattern.MatchString(p.ArchivePin){
  return out,fmt.Errorf("native snapshot identity")
 }
 out=nativeSnapshotManifest{Schema:"inpinity.native-sdk-snapshot-review.v1",Network:nativeReleaseNetwork,
  GenesisSHA256:genesis,GenesisRoot:p.GenesisRoot,AppHash:p.AppHash,FollowingBlockHash:p.FollowingBlockHash,
  ArchivePin:p.ArchivePin,SDKSnapshotHash:hex.EncodeToString(s.Hash),MetadataSHA256:reviewSHA(s.Metadata),
  Height:s.Height,Format:s.Format}
 total:=0
 for i,b:=range chunks{
  if len(b)==0||len(b)>16*1024*1024{return nativeSnapshotManifest{},fmt.Errorf("native snapshot chunk size")}
  total+=len(b);if total>64*1024*1024{return nativeSnapshotManifest{},fmt.Errorf("native snapshot byte budget")}
  out.Chunks=append(out.Chunks,nativeSnapshotChunk{uint32(i),len(b),reviewSHA(b)})
 }
 return out,nil
}
func nativeSnapshotPin(m nativeSnapshotManifest)(string,error){
 raw,err:=json.Marshal(m);if err!=nil{return "",err}
 return reviewSHA(append([]byte("inpinity.native-sdk-snapshot-review.v1\x00"),raw...)),nil
}

// Real SDK snapshot transfer through ABCI into a new application DB.
// No CometBFT network state sync, imported signing key, or operator home.
func TestRegularNativeSDKSnapshotRestore(t *testing.T){
 source:=t.TempDir();target:=t.TempDir()
 cfg:=reviewNodeConfig(source);cmtcfg.EnsureRoot(source)
 pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
 pub,err:=pv.GetPubKey();require.NoError(t,err)
 nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());require.NoError(t,err)
 val:=cmttypes.GenesisValidator{Address:pub.Address(),PubKey:pub,Power:1}
 raw,err:=nativeDaemonGenesisSet([]cmttypes.GenesisValidator{val},productionGenesisArtifactsDir(t));require.NoError(t,err)
 doc:=cmttypes.GenesisDoc{GenesisTime:time.Now().UTC(),ChainID:nativeReleaseNetwork,InitialHeight:1,
  ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:[]cmttypes.GenesisValidator{val},AppState:raw}
 require.NoError(t,doc.ValidateAndComplete());require.NoError(t,doc.SaveAs(cfg.GenesisFile()))
 genesis,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,err)
 saved,err:=cmttypes.GenesisDocFromJSON(genesis);require.NoError(t,err)
 pin:=reviewSHA(genesis)
 vals:=cmttypes.NewValidatorSet([]*cmttypes.Validator{cmttypes.NewValidator(pub,1)})
 const height int64=4
 var point nativeDaemonPoint
 var descriptor *abci.Snapshot
 var chunks [][]byte
 var manifest nativeSnapshotManifest
 open:=func(home string,withSnapshots bool,fn func(*App)error){
  t.Helper()
  db,err:=dbm.NewGoLevelDB("application",home,nil);require.NoError(t,err);defer db.Close()
  n,err:=newNativeReleaseOptions(home);require.NoError(t,err);n.genesisPin=reviewSHA(saved.AppState)
  var options []func(*baseapp.BaseApp)
  if withSnapshots{
   dir:=filepath.Join(home,"review-snapshots")
   require.NoError(t,os.MkdirAll(dir,0700))
   meta,err:=dbm.NewGoLevelDB("metadata",dir,nil);require.NoError(t,err)
   store,err:=snapshots.NewStore(meta,dir);require.NoError(t,err)
   // Explicit snapshot height only; no automatic snapshot worker races.
   options=append(options,baseapp.SetSnapshot(store,snapshottypes.NewSnapshotOptions(0,0)))
  }
  require.NoError(t,withNativeReviewOptions(n,db,func(a *App)error{
   if withSnapshots{defer a.SnapshotManager().Close()}
   return fn(a)
  },options...))
 }
 open(source,true,func(a *App)(retErr error){
  ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
  node,err:=cmtnode.NewNodeWithContext(ctx,cfg,pv,nk,proxy.NewLocalClientCreator(server.NewCometABCIWrapper(a)),
   cmtnode.DefaultGenesisDocProviderFunc(cfg),cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewNopLogger())
  if err!=nil{return err}
  if err=node.Start();err!=nil{return err}
  defer func(){if e:=node.Stop();retErr==nil&&e!=nil{retErr=e}}()
  rpc:=cmtlocal.New(node)
  if err=waitNativeHeight(ctx,rpc,height+2);err!=nil{return err}
  point,err=daemonPoint(ctx,a,rpc,height,vals);if err!=nil{return err}
  _,err=a.SnapshotManager().Create(uint64(height));if err!=nil{return err}
  list,err:=a.ListSnapshots(&abci.RequestListSnapshots{});if err!=nil{return err}
  require.Len(t,list.Snapshots,1);descriptor=list.Snapshots[0]
  require.Equal(t,uint64(height),descriptor.Height);require.LessOrEqual(t,descriptor.Chunks,uint32(64))
  for i:=uint32(0);i<descriptor.Chunks;i++{
   r,err:=a.LoadSnapshotChunk(&abci.RequestLoadSnapshotChunk{Height:descriptor.Height,Format:descriptor.Format,Chunk:i})
   if err!=nil{return err};chunks=append(chunks,bytes.Clone(r.Chunk))
  }
  manifest,err=nativeSnapshotInventory(descriptor,chunks,point,pin);return err
 })
 expected,err:=nativeSnapshotPin(manifest);require.NoError(t,err)
 root,err:=hex.DecodeString(point.AppHash);require.NoError(t,err)
 verifyInventory:=func(parts [][]byte)error{
  candidate,err:=nativeSnapshotInventory(descriptor,parts,point,pin);if err!=nil{return err}
  got,err:=nativeSnapshotPin(candidate);if err!=nil{return err}
  if got!=expected{return fmt.Errorf("snapshot manifest pin mismatch")};return nil
 }
 require.NoError(t,verifyInventory(chunks))
 changed:=append([][]byte(nil),chunks...);changed[0]=bytes.Clone(changed[0]);changed[0][0]^=1
 require.Error(t,verifyInventory(changed))
 require.Error(t,verifyInventory(chunks[:len(chunks)-1]))
 // Separate local replicas: manifest-only A, corrupted B, valid
 // manifest-less C/D with alternating fragments. No source DB copy.
 replicas:=[]string{t.TempDir(),t.TempDir(),t.TempDir(),t.TempDir()}
 for i,p:=range replicas{replicas[i],err=filepath.EvalSymlinks(p);require.NoError(t,err)}
 rawManifest,err:=json.Marshal(manifest);require.NoError(t,err)
 require.NoError(t,os.WriteFile(filepath.Join(replicas[0],"manifest.json"),rawManifest,0600))
 require.NoError(t,os.WriteFile(filepath.Join(replicas[1],"0000.part"),changed[0],0600))
 for i,b:=range chunks{
  require.NoError(t,os.WriteFile(filepath.Join(replicas[2+i%2],fmt.Sprintf("%04d.part",i)),b,0600))
 }
 recovered,selected,err:=recoverNativeSnapshot(replicas,expected,descriptor,point,pin)
 require.NoError(t,err);require.Equal(t,chunks,recovered)
 for i,k:=range selected{require.Equal(t,2+i%2,k)}
 _,_,err=recoverNativeSnapshot(replicas[:2],expected,descriptor,point,pin);require.Error(t,err)
 _,_,err=recoverNativeSnapshot(replicas,"0000000000000000000000000000000000000000000000000000000000000000",descriptor,point,pin);require.Error(t,err)
 require.NoError(t,os.Remove(filepath.Join(replicas[2],"0000.part")))
 _,_,err=recoverNativeSnapshot(replicas,expected,descriptor,point,pin);require.Error(t,err)
 // Restore from the reconstructed bytes, not original in-memory source.
 chunks=recovered
 verifyRestored:=func(a *App){
  t.Helper()
  info,err:=a.Info(&abci.RequestInfo{});require.NoError(t,err)
  require.Equal(t,height,info.LastBlockHeight);require.Equal(t,root,info.LastBlockAppHash)
  q,err:=a.CreateQueryContext(height,false);require.NoError(t,err);q=q.WithChainID(nativeReleaseNetwork)
  k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
  s,err:=k.VerifyBlockSettlement(q);require.NoError(t,err);require.Equal(t,point.Settlement,s)
  _,archive,err:=k.ExportStore(q);require.NoError(t,err);require.Equal(t,point.ArchivePin,archive)
  p,err:=a.PyramidKeeper.ReadSlotSnapshot(q);require.NoError(t,err);require.Equal(t,point.GenesisRoot,hex.EncodeToString(p.Root[:]))
  lk,sk,rk,err:=money.NativeMonetaryProofKeys();require.NoError(t,err)
  read:=func(store string,key []byte)money.MonetaryStateValue{
   r,err:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+store+"/key",Data:key,Height:height,Prove:true})
   require.NoError(t,err);require.Zero(t,r.Code,r.Log);require.Equal(t,height,r.Height)
   return money.MonetaryStateValue{Key:r.Key,Value:r.Value,Proof:r.ProofOps}
  }
  proofs:=money.MonetaryStateProof{Ledger:read(money.ModuleName,lk),Supply:read(banktypes.StoreKey,sk),Rarity:read(banktypes.StoreKey,rk)}
  verified,err:=money.VerifyNativeMonetaryMemberships(root,a.nativeRelease.monetaryConfig(),height,proofs)
  require.NoError(t,err);require.Equal(t,s.Net,verified.Net);require.Equal(t,s.RarityReserve,verified.RarityReserve)
 }
 open(target,true,func(a *App)error{
  require.Zero(t,a.LastBlockHeight())
  offer,err:=a.OfferSnapshot(&abci.RequestOfferSnapshot{Snapshot:descriptor,AppHash:root});require.NoError(t,err)
  require.Equal(t,abci.ResponseOfferSnapshot_ACCEPT,offer.Result)
  retry,err:=a.ApplySnapshotChunk(&abci.RequestApplySnapshotChunk{Index:0,Chunk:changed[0],Sender:"corrupt-fixture"})
  require.NoError(t,err);require.Equal(t,abci.ResponseApplySnapshotChunk_RETRY,retry.Result)
  require.Equal(t,[]uint32{0},retry.RefetchChunks)
  for i,b:=range chunks{
   r,err:=a.ApplySnapshotChunk(&abci.RequestApplySnapshotChunk{Index:uint32(i),Chunk:b,Sender:"valid-fixture"})
   require.NoError(t,err);require.Equal(t,abci.ResponseApplySnapshotChunk_ACCEPT,r.Result)
  }
  verifyRestored(a);return nil
 })
 open(target,false,func(a *App)error{verifyRestored(a);return nil})
 // The target has never initialized consensus or possessed a signing key.
 _,err=os.Stat(filepath.Join(target,"config","priv_validator_key.json"));require.True(t,os.IsNotExist(err))
 report:=map[string]any{"manifest":manifest,"manifest_sha256":expected,"restored_app_hash":point.AppHash,
  "sdk_restore_verified":true,"archive_reconstructed":true,"selected_replica_indices":selected,"corrupt_chunk_retried":true,"reopened":true,"target_signer_created":false,
  "p2p_state_sync_verified":false,"production_authorized":false}
 encoded,err:=json.Marshal(report);require.NoError(t,err);t.Log(string(encoded))
}
