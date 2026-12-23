//go:build native_range_review

package app

import(
 "context"
 "crypto/ed25519"
 "sort"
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
 "github.com/cosmos/cosmos-sdk/server"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rangestore"
)

// Private InitChain fixture: mount the existing range keeper in a
// regular native app and commit an externally selected canonical
// segment. No public admission Msg, reward, cursor or geometry change.
func TestRegularNativeRangeCommitment(t *testing.T){
 t.Run("genesis_fixture",func(t *testing.T){nativeRangeCommitment(t,false)})
 t.Run("scheduled_block_fixture",func(t *testing.T){nativeRangeCommitment(t,true)})
}
func nativeRangeCommitment(t *testing.T,scheduled bool){
 raw,err:=boundedReviewRead(os.Getenv("INPINITY_RANGE_VECTORS"),512*1024);require.NoError(t,err)
 var vector struct{Segment rangestore.Segment}
 require.NoError(t,json.Unmarshal(raw,&vector))
 seg:=vector.Segment
 approved:=os.Getenv("INPINITY_RANGE_REVIEW_PIN")
 require.True(t,localPinPattern.MatchString(approved));require.Equal(t,approved,seg.Pin)
 require.Equal(t,uint64(1000001),seg.Manifest.First);require.Equal(t,uint64(1004004),seg.Manifest.Last)
 home:=t.TempDir();cfg:=reviewNodeConfig(home);cmtcfg.EnsureRoot(home)
 pv:=privval.GenFilePV(cfg.PrivValidatorKeyFile(),cfg.PrivValidatorStateFile());pv.Save()
 pub,err:=pv.GetPubKey();require.NoError(t,err)
 nk,err:=p2p.LoadOrGenNodeKey(cfg.NodeKeyFile());require.NoError(t,err)
 val:=cmttypes.GenesisValidator{Address:pub.Address(),PubKey:pub,Power:1}
 state,err:=nativeDaemonGenesisSet([]cmttypes.GenesisValidator{val},productionGenesisArtifactsDir(t));require.NoError(t,err)
 doc:=cmttypes.GenesisDoc{GenesisTime:time.Now().UTC(),ChainID:nativeReleaseNetwork,InitialHeight:1,
  ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:[]cmttypes.GenesisValidator{val},AppState:state}
 require.NoError(t,doc.ValidateAndComplete());require.NoError(t,doc.SaveAs(cfg.GenesisFile()))
 genesis,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);require.NoError(t,err)
 saved,err:=cmttypes.GenesisDocFromJSON(genesis);require.NoError(t,err)
 vals:=cmttypes.NewValidatorSet([]*cmttypes.Validator{cmttypes.NewValidator(pub,1)})
 var point,prior nativeDaemonPoint
 var history rangestore.HistoryBundle
 // Test-only deterministic committee keys. This is not a real governance set.
 keys:=map[string]ed25519.PrivateKey{}
 authority:=rangestore.ReviewAuthority{Chain:nativeReleaseNetwork,GenesisSHA256:reviewSHA(genesis),Epoch:1,Threshold:2}
 for i:=byte(1);i<=3;i++{seed:=make([]byte,32);seed[0]=i;k:=ed25519.NewKeyFromSeed(seed);pub:=hex.EncodeToString(k.Public().(ed25519.PublicKey));keys[pub]=k;authority.Keys=append(authority.Keys,pub)}
 sort.Strings(authority.Keys)
 authorityPin,err:=authority.Pin();require.NoError(t,err)
 cert:=rangestore.ReviewCertificate{Approval:rangestore.ReviewApproval{Chain:nativeReleaseNetwork,GenesisSHA256:authority.GenesisSHA256,AuthorityPin:authorityPin,PriorHead:rangestore.Root,ManifestPin:approved,Epoch:1,First:seg.Manifest.First,Last:seg.Manifest.Last,NotBefore:3,Expires:3}}
 msg,err:=cert.Approval.SignBytes();require.NoError(t,err)
 for i:=0;i<2;i++{cert.Signatures=append(cert.Signatures,rangestore.ReviewSignature{KeyIndex:i,Signature:ed25519.Sign(keys[authority.Keys[i]],msg)})}
 height:=int64(2);if scheduled{height=3}
 open:=func(fresh bool,fn func(*App,rangestore.Keeper)error){
  db,err:=dbm.NewGoLevelDB("application",filepath.Join(home,"data"),nil);require.NoError(t,err);defer db.Close()
  n,err:=newNativeReleaseOptions(home);require.NoError(t,err);n.genesisPin=reviewSHA(saved.AppState)
  n.reviewRangeKey=storetypes.NewKVStoreKey("native_range_review")
  k,err:=rangestore.New(n.reviewRangeKey,nativeReleaseNetwork);require.NoError(t,err)
  admit:=func(ctx sdk.Context)error{
   ctx=ctx.WithChainID(nativeReleaseNetwork)
   if err:=k.Append(ctx,rangestore.Root,rangestore.Root,seg);err==nil{return fmt.Errorf("wrong approval accepted")}
   c,err:=k.Cursor(ctx);if err!=nil{return err};if c.Last!=1000000||c.Segments!=0{return fmt.Errorf("failed admission mutated cursor")}
   if scheduled{
    bad:=cert;bad.Signatures=cert.Signatures[:1]
    if err=k.AppendReviewed(ctx,authority,authorityPin,bad,seg);err==nil{return fmt.Errorf("minority approval accepted")}
    if err=k.ExecuteReviewProposal(ctx,seg);err!=nil{return err}
    if err=k.ExecuteReviewProposal(ctx,seg);err==nil{return fmt.Errorf("certificate replay accepted")}
   }else{
    if err=k.Append(ctx,rangestore.Root,approved,seg);err!=nil{return err}
    if err=k.Append(ctx,rangestore.Root,approved,seg);err==nil{return fmt.Errorf("replay accepted")}
   }
   return nil
  }
  n.reviewInitHook=func(ctx sdk.Context)error{
   if !fresh{return fmt.Errorf("unexpected reinitialization")}
   if scheduled{return nil}
   return admit(ctx)
  }
  if scheduled{
   n.reviewRangeBlockHook=func(ctx sdk.Context)error{
    if ctx.BlockHeight()==height-1{
     if err:=k.BootstrapReviewAuthority(ctx,authority,authorityPin,reviewSHA(genesis));err!=nil{return err}
     return k.StageReviewProposal(ctx,cert)
    }
    if ctx.BlockHeight()!=height{return nil}
    return admit(ctx)
   }
  }
  require.NoError(t,withNativeReviewOptions(n,db,func(a *App)error{return fn(a,k)}))
 }
 verify:=func(a *App,k rangestore.Keeper){
  t.Helper()
  root,err:=hex.DecodeString(point.AppHash);require.NoError(t,err)
  q,err:=a.CreateQueryContext(height,false);require.NoError(t,err);q=q.WithChainID(nativeReleaseNetwork)
  read:=func(key string)rangestore.StateValue{
   r,err:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/native_range_review/key",Data:[]byte(key),Height:height,Prove:true})
   require.NoError(t,err);require.Zero(t,r.Code,r.Log);require.Equal(t,height,r.Height)
   return rangestore.StateValue{Key:r.Key,Value:r.Value,Proof:r.ProofOps}
  }
  c,err:=rangestore.VerifyCommittedPrefix(root,"native_range_review",[]rangestore.Segment{seg},approved,read("cursor/v1"))
  require.NoError(t,err);require.Equal(t,rangestore.Cursor{Last:1004004,Head:approved,Segments:1},c)
  for _,slot:=range []uint64{1000001,1002001,1002002,1004004}{
   p,err:=k.Proof(q,slot);require.NoError(t,err);require.NoError(t,rangestore.VerifyProof(p,approved))
   row:=uint64(1001);if slot>1002001{row=1002}
   _,err=rangestore.VerifyStateRange(root,"native_range_review",slot,read(fmt.Sprintf("row/%020d",row)),read(fmt.Sprintf("segment/%020d",seg.Manifest.First)))
   require.NoError(t,err)
  }
  _,err=k.Score(q,1004005);require.Error(t,err)
  require.Equal(t,rangestore.Root,point.GenesisRoot);require.Equal(t,uint64(height-1),point.Settlement.Ordinal)
  if scheduled{
   receipt,err:=k.ReadReviewAdmission(q,approved,authorityPin);require.NoError(t,err);require.Equal(t,height,receipt.Height)
   score,err:=k.ReviewRarityAt(q,1000001,authorityPin);require.NoError(t,err);require.False(t,score.EconomicRights);require.Equal(t,"future_candidate_no_entitlement",score.Status)
   _,status,err:=k.ReviewProposal(q,approved,authorityPin);require.NoError(t,err);require.Equal(t,"executed",status)
   index,value,admission:=read("row/00000000000000001001"),read(fmt.Sprintf("segment/%020d",seg.Manifest.First)),read("review-admission/v1/"+approved)
   verified,err:=rangestore.VerifyHistoricalReview(root,"native_range_review",nativeReleaseNetwork,reviewSHA(genesis),authorityPin,height,1000001,index,value,admission)
   require.NoError(t,err);require.Equal(t,score,verified)
   lineage:=rangestore.AuthorityLineageProof{Active:read("review-authority/v1/active"),History:[]rangestore.StateValue{read("review-authority/v1/history/"+authorityPin)}}
   full,err:=rangestore.VerifyHistoricalReviewWithLineage(root,"native_range_review",nativeReleaseNetwork,reviewSHA(genesis),authorityPin,height,1000001,index,value,admission,lineage);require.NoError(t,err);require.Equal(t,score,full)
   history=rangestore.HistoryBundle{Schema:"inpinity.native-range-history.bundle.v1",Chain:nativeReleaseNetwork,GenesisSHA256:reviewSHA(genesis),AppHash:point.AppHash,BootstrapPin:authorityPin,Height:height,Lineage:lineage}
   for _,slot:=range []uint64{1000001,1002001,1002002,1004004}{
    row:=uint64(1001);if slot>1002001{row=1002}
    history.Slots=append(history.Slots,rangestore.HistorySlotProof{Slot:slot,Index:read(fmt.Sprintf("row/%020d",row)),Segment:value,Admission:admission})
   }
   summary,err:=rangestore.VerifyHistoryBundle(history,history.Chain,history.GenesisSHA256,history.AppHash,authorityPin,height);require.NoError(t,err);require.Len(t,summary.Slots,4)
   _,err=rangestore.VerifyHistoryBundle(history,history.Chain,history.GenesisSHA256,history.AppHash,rangestore.Root,height);require.Error(t,err)
   _,err=rangestore.VerifyHistoricalReview(root,"native_range_review",nativeReleaseNetwork,reviewSHA(genesis),rangestore.Root,height,1000001,index,value,admission);require.Error(t,err)
   admission.Value=append(admission.Value,' ')
   _,err=rangestore.VerifyHistoricalReview(root,"native_range_review",nativeReleaseNetwork,reviewSHA(genesis),authorityPin,height,1000001,index,value,admission);require.Error(t,err)
   before,err:=a.CreateQueryContext(height-1,false);require.NoError(t,err);before=before.WithChainID(nativeReleaseNetwork)
   cursor,err:=k.Cursor(before);require.NoError(t,err);require.Equal(t,rangestore.Cursor{Last:1000000,Head:rangestore.Root},cursor)
   _,err=k.Score(before,1000001);require.Error(t,err)
   _,err=k.ReadReviewAdmission(before,approved,authorityPin);require.Error(t,err)
   _,status,err=k.ReviewProposal(before,approved,authorityPin);require.NoError(t,err);require.Equal(t,"pending",status)
   require.Equal(t,"100000000000000000000",point.Settlement.Gross.Sub(prior.Settlement.Gross).String())
   require.Equal(t,"90000000000000000000",point.Settlement.Net.Sub(prior.Settlement.Net).String())
  }
 }
 open(true,func(a *App,k rangestore.Keeper)(retErr error){
  ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
  node,err:=cmtnode.NewNodeWithContext(ctx,cfg,pv,nk,proxy.NewLocalClientCreator(server.NewCometABCIWrapper(a)),
   cmtnode.DefaultGenesisDocProviderFunc(cfg),cmtcfg.DefaultDBProvider,cmtnode.DefaultMetricsProvider(cfg.Instrumentation),cmtlog.NewNopLogger())
  if err!=nil{return err};if err=node.Start();err!=nil{return err}
  defer func(){if e:=node.Stop();retErr==nil&&e!=nil{retErr=e}}()
  rpc:=cmtlocal.New(node);if err=waitNativeHeight(ctx,rpc,height+2);err!=nil{return err}
  if scheduled{prior,err=daemonPoint(ctx,a,rpc,height-1,vals);if err!=nil{return err}}
  point,err=daemonPoint(ctx,a,rpc,height,vals);if err!=nil{return err}
  verify(a,k);return nil
 })
 open(false,func(a *App,k rangestore.Keeper)error{verify(a,k);return nil})
 if path:=os.Getenv("INPINITY_RANGE_HISTORY_OUTPUT");scheduled&&path!=""{raw,err:=json.Marshal(history);require.NoError(t,err);require.NoError(t,localExclusive(path,raw))}
 t.Logf("range review: signed AppHash %s, committed frontier 1004004, approved manifest %s; no economic rights or public admission",point.AppHash,approved)
}
