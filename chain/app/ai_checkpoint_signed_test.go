//go:build ai_knowledge_app && ai_knowledge_tx

package app

import (
 "bytes"
 "context"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/stateproof"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/authority"
 "crypto/sha256"
 "encoding/json"
 "encoding/hex"
 "math/rand"
 "os"
 "path/filepath"
 "testing"
 "time"

 "cosmossdk.io/log/v2"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// Only the dedicated temporary app overlay is configured with this publicly
// known fixture key. Never use it for production funds or authority.
func TestKnowledgeCheckpointSignedABCI(t *testing.T){
 dir:=os.Getenv("INPINITY_AI_SIGNED_FIXTURE")
 if dir==""{t.Skip("requires dedicated signed app overlay and Python witness")}
 proof,err:=os.ReadFile(filepath.Join(dir,"index_proof.json"));require.NoError(t,err)
 raw,err:=os.ReadFile(filepath.Join(dir,"index_expected.json"));require.NoError(t,err)
 var expected map[string]any
 require.NoError(t,json.Unmarshal(raw,&expected))
 index:=expected["index_sha256"].(string)
 key:=&secp256k1.PrivKey{Key:append(make([]byte,31),1)}
 peer:=secp256k1.GenPrivKey()
 owner:=sdk.AccAddress(key.PubKey().Address())
 other:=sdk.AccAddress(peer.PubKey().Address())
 require.Equal(t,"751e76e8199196d454941c45d1b3a323f1433bd6",hex.EncodeToString(owner))
 db:=dbm.NewMemDB();defer db.Close()
 open:=func(d dbm.DB)*App{
  return New(log.NewNopLogger(),d,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain))
 }
 a:=open(db)
 config:=simtestutil.DefaultStartUpConfig();defer config.DB.Close()
 validators,err:=config.ValidatorSet();require.NoError(t,err)
 funds:=sdk.NewCoins(sdk.NewInt64Coin(sdk.DefaultBondDenom,10000000))
 state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),validators,
  []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,key.PubKey(),0,0),authtypes.NewBaseAccount(other,peer.PubKey(),1,0)},
  banktypes.Balance{Address:owner.String(),Coins:funds},banktypes.Balance{Address:other.String(),Coins:funds})
 require.NoError(t,err)
 genesis,_:=loadProductionGenesis(t)
 state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,err=json.Marshal(state);require.NoError(t,err)
 start:=time.Unix(1700000000,0).UTC()
 params:=*simtestutil.DefaultConsensusParams
 _,err=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params})
 require.NoError(t,err)
 step:=func(instance *App,h int64,txs ...[]byte)[]*abci.ExecTxResult{
  t.Helper()
  res,e:=instance.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:start.Add(time.Duration(h)*time.Second),NextValidatorsHash:validators.Hash(),Txs:txs})
  require.NoError(t,e)
  _,e=instance.Commit();require.NoError(t,e)
  require.Equal(t,h,instance.LastBlockHeight())
  require.Equal(t,res.AppHash,instance.LastCommitID().Hash)
  require.Len(t,res.TxResults,len(txs))
  return res.TxResults
 }
 view:=func(instance *App)sdk.Context{return instance.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:instance.LastBlockHeight()})}
 sign:=func(priv *secp256k1.PrivKey,chain string,gas uint64,msgs ...sdk.Msg)[]byte{
  t.Helper()
  acc:=a.AuthKeeper.GetAccount(view(a),sdk.AccAddress(priv.PubKey().Address()))
  require.NotNil(t,acc)
  tx,e:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(2)),a.TxConfig(),msgs,
    sdk.NewCoins(sdk.NewInt64Coin(sdk.DefaultBondDenom,1)),gas,chain,[]uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},priv)
  require.NoError(t,e)
  wire,e:=a.TxConfig().TxEncoder()(tx);require.NoError(t,e);return wire
 }
 query:=func(instance *App)(types.QueryKnowledgeCheckpointResponse,error){
  var out types.QueryKnowledgeCheckpointResponse
  route:=instance.GRPCQueryRouter().Route("/inpinity.ai.v1.KnowledgeQuery/Checkpoint")
  require.NotNil(t,route)
  res,e:=route(view(instance),&abci.RequestQuery{Data:instance.AppCodec().MustMarshal(&types.QueryKnowledgeCheckpointRequest{WindowEnd:100})})
  if e!=nil{return out,e}
  e=instance.AppCodec().Unmarshal(res.Value,&out);return out,e
 }
 // IAVL cannot prove absence in an entirely empty tree on every
 // supported backend. Seed the existing, separate legacy receipt by
 // a valid signed transaction; do not insert a checkpoint sentinel.
 step(a,1)
 legacy,err:=os.ReadFile("../cmd/knowledgeverify/testdata/00000001.json");require.NoError(t,err)
 registered:=step(a,2,sign(key,restoreChain,2000000,&types.MsgRegisterKnowledge{Authority:owner.String(),Receipt:legacy}))[0]
 require.Zero(t,registered.Code,registered.Log)
 for h:=int64(3);h<=99;h++{step(a,h)}
 msg:=&types.MsgSubmitKnowledgeCheckpoint{Authority:owner.String(),WindowEnd:100,IndexSha256:index,Proof:proof}
 const gas uint64=2000000
 reject:=func(h int64,wire []byte){
  t.Helper()
  res:=step(a,h,wire)[0];require.NotZero(t,res.Code,res.Log)
  _,e:=query(a);require.Error(t,e)
 }
 // Same-window/future admission, wrong chain sign bytes, wrong authority,
 // insufficient gas, and failed multi-message atomicity.
 reject(100,sign(key,restoreChain,gas,msg))
 reject(101,sign(key,"wrong-chain",gas,msg))
 foreign:=*msg;foreign.Authority=other.String()
 reject(102,sign(peer,restoreChain,gas,&foreign))
 reject(103,sign(key,restoreChain,1,msg))
 reject(104,sign(key,restoreChain,gas,msg,msg))
 // Prove the whole namespace empty after the failed double-message
 // transaction. The old receipt makes the AI IAVL store provable.
 root104:=bytes.Clone(a.LastCommitID().Hash)
 prefix:=stateproof.EmptyPrefixKey()
 require.Equal(t,[]byte{7},prefix)
 emptyResponse,err:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/ai/key",Data:prefix,Height:104,Prove:true})
 require.NoError(t,err);require.Zero(t,emptyResponse.Code,emptyResponse.Log)
 require.Equal(t,int64(104),emptyResponse.Height)
 empty:=stateproof.Evidence{Key:emptyResponse.Key,Value:emptyResponse.Value,Proof:emptyResponse.ProofOps}
 require.NoError(t,stateproof.VerifyEmpty(root104,104,empty))
 invalidEmpty:=empty;invalidEmpty.Proof=nil
 require.Error(t,stateproof.VerifyEmpty(root104,104,invalidEmpty))
 invalidEmpty=empty;invalidEmpty.Value=[]byte{0}
 require.Error(t,stateproof.VerifyEmpty(root104,104,invalidEmpty))
 invalidEmpty=empty;invalidEmpty.Key=[]byte{6}
 require.Error(t,stateproof.VerifyEmpty(root104,104,invalidEmpty))
 require.Error(t,stateproof.VerifyEmpty(make([]byte,32),104,empty))
 t.Log("PASS checkpoint namespace nonmembership after atomic rollback at 104")
 sequence:=a.AuthKeeper.GetAccount(view(a),owner).GetSequence()
 balance:=a.BankKeeper.GetBalance(view(a),owner,sdk.DefaultBondDenom)
 wire:=sign(key,restoreChain,gas,msg)
 res:=step(a,105,wire)[0];require.Zero(t,res.Code,res.Log)
 require.Positive(t,res.GasUsed)
 require.Equal(t,sequence+1,a.AuthKeeper.GetAccount(view(a),owner).GetSequence())
 require.Equal(t,balance.Sub(sdk.NewInt64Coin(sdk.DefaultBondDenom,1)),a.BankKeeper.GetBalance(view(a),owner,sdk.DefaultBondDenom))
 got,err:=query(a);require.NoError(t,err)
 require.Equal(t,uint64(105),got.IncludedHeight)
 var record map[string]any
 require.NoError(t,json.Unmarshal(got.Record,&record))
 require.Equal(t,expected["passport_sha256"],record["PassportSHA256"])
 require.Equal(t,expected["content_sha256"],record["ContentSHA256"])
 require.Equal(t,index,record["IndexSHA256"])
 require.Equal(t,got.RecordSha256,record["RecordSHA256"])
 // Obtain actual IAVL + multistore membership from the committed app.
 // The local commit root is retained independently from the proof response.
 root105:=bytes.Clone(a.LastCommitID().Hash)
 stateKey,err:=stateproof.Key(100);require.NoError(t,err)
 require.Equal(t, "070000000000000064",hex.EncodeToString(stateKey))
 queryKey:=func(instance *App,height int64,key []byte)(stateproof.Evidence,error){
  response,e:=instance.Query(context.Background(),&abci.RequestQuery{
   Path:"/store/ai/key",Data:key,Height:height,Prove:true})
  if e!=nil{return stateproof.Evidence{},e}
  require.Zero(t,response.Code,response.Log)
  require.Equal(t,height,response.Height)
  return stateproof.Evidence{Key:response.Key,Value:response.Value,Proof:response.ProofOps},nil
 }
 stateQuery:=func(instance *App,height int64)(stateproof.Evidence,error){return queryKey(instance,height,stateKey)}
 evidence,err:=stateQuery(a,105);require.NoError(t,err)
 require.Equal(t,got.Record,evidence.Value)
 identity:=stateproof.Identity{Network:restoreChain,GenesisRoot:"ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356",
  Authority:owner.String(),IndexSHA256:index,RecordSHA256:got.RecordSha256,WindowEnd:100,IncludedHeight:105}
 stored,err:=stateproof.Verify(root105,105,identity,evidence,proof);require.NoError(t,err)
 require.Equal(t,got.RecordSha256,stored.RecordSHA256)
 bad:=evidence;bad.Value=bytes.Clone(evidence.Value);bad.Value[0]^=1
 _,err=stateproof.Verify(root105,105,identity,bad,proof);require.Error(t,err)
 bad=evidence;bad.Key=bytes.Clone(evidence.Key);bad.Key[0]^=1
 _,err=stateproof.Verify(root105,105,identity,bad,proof);require.Error(t,err)
 bad=evidence;bad.Proof=nil
 _,err=stateproof.Verify(root105,105,identity,bad,proof);require.Error(t,err)
 _,err=stateproof.Verify(make([]byte,32),105,identity,evidence,proof);require.Error(t,err)
 _,err=stateproof.Verify(root105,104,identity,evidence,proof);require.Error(t,err)
 changed:=identity;changed.Authority=other.String()
 _,err=stateproof.Verify(root105,105,changed,evidence,proof);require.Error(t,err)
 changed=identity;changed.WindowEnd=200
 _,err=stateproof.Verify(root105,105,changed,evidence,proof);require.Error(t,err)
 _,err=stateproof.Verify(root105,105,identity,evidence,[]byte("{}"));require.Error(t,err)
 t.Log("PASS checkpoint IAVL/multistore proof relative to retained app root at actual inclusion height 105")
 require.NotZero(t,step(a,106,wire)[0].Code)
 require.Equal(t,sequence+1,a.AuthKeeper.GetAccount(view(a),owner).GetSequence())
 require.NotZero(t,step(a,107,sign(key,restoreChain,gas,msg))[0].Code)
 again,err:=query(a);require.NoError(t,err);require.Equal(t,got.Record,again.Record)
 // Verify the head at a later committed root, not just at admission.
 root107:=bytes.Clone(a.LastCommitID().Hash)
 headKey,err:=stateproof.HeadKey();require.NoError(t,err)
 require.Equal(t,"070000000000000000",hex.EncodeToString(headKey))
 head,err:=queryKey(a,107,headKey);require.NoError(t,err)
 latest,err:=stateQuery(a,107);require.NoError(t,err)
 observed,err:=stateproof.VerifyHead(root107,107,restoreChain,identity.GenesisRoot,owner.String(),head,latest,proof)
 require.NoError(t,err);require.Equal(t,uint64(105),observed.IncludedHeight)
 require.Equal(t,got.RecordSha256,observed.RecordSHA256)
 _,err=stateproof.VerifyHead(root107,107,restoreChain,identity.GenesisRoot,owner.String(),head,evidence,proof);require.Error(t,err)
 badHead:=head;badHead.Value=bytes.Clone(head.Value);badHead.Value[7]^=1
 _,err=stateproof.VerifyHead(root107,107,restoreChain,identity.GenesisRoot,owner.String(),badHead,latest,proof);require.Error(t,err)
 _,err=stateproof.VerifyHead(root107,107,restoreChain,identity.GenesisRoot,owner.String(),latest,latest,proof);require.Error(t,err)
 _,err=stateproof.VerifyHead(root107,104,restoreChain,identity.GenesisRoot,owner.String(),head,latest,proof);require.Error(t,err)
 // A missing bare prefix is still provable even in a populated
 // namespace. The right neighbor check MUST reject this valid
 // single-key absence proof as an empty-namespace certificate.
 populatedPrefix,err:=queryKey(a,107,prefix);require.NoError(t,err)
 require.Empty(t,populatedPrefix.Value)
 require.NotNil(t,populatedPrefix.Proof)
 require.Error(t,stateproof.VerifyEmpty(root107,107,populatedPrefix))
 require.Error(t,stateproof.VerifyEmpty(root107,107,empty))
 require.Error(t,stateproof.VerifyEmpty(root107,107,head))
 t.Log("PASS nonempty knowledge head and selected record share retained AppHash at 107")
 image:=recoveryImage(t,db)
 fresh,err:=restoreImage(image,sha256.Sum256(image));require.NoError(t,err);defer fresh.Close()
 restored:=open(fresh)
 require.Equal(t,a.LastCommitID(),restored.LastCommitID())
 restoredRecord,err:=query(restored);require.NoError(t,err);require.Equal(t,got.Record,restoredRecord.Record)
 restoredEmpty,err:=queryKey(restored,104,prefix);require.NoError(t,err)
 require.NoError(t,stateproof.VerifyEmpty(root104,104,restoredEmpty))
 restoredEvidence,err:=stateQuery(restored,105);require.NoError(t,err)
 _,err=stateproof.Verify(root105,105,identity,restoredEvidence,proof);require.NoError(t,err)
 step(a,108);step(restored,108)
 require.True(t,bytes.Equal(a.LastCommitID().Hash,restored.LastCommitID().Hash))
 assertBankSupply(t,a);assertBankSupply(t,restored)
 t.Logf("PASS signed checkpoint ABCI admission at 105, gas=%d, fee, replay, rollback, cold restore and matching AppHash",res.GasUsed)
 // Both instances now share the same committed public history at 108.
 // Exercise actual SDK ante authentication and atomic private admission
 // on both, never use a real wallet or a private opening in this fixture.
 privateQuery:=func(instance *App,window uint64)(types.QueryPrivateGenomeResponse,error){
  var out types.QueryPrivateGenomeResponse
  route:=instance.GRPCQueryRouter().Route("/inpinity.ai.v1.KnowledgeQuery/PrivateGenome")
  require.NotNil(t,route)
  result,e:=route(view(instance),&abci.RequestQuery{Data:instance.AppCodec().MustMarshal(&types.QueryPrivateGenomeRequest{WindowEnd:window})})
  if e!=nil{return out,e}
  e=instance.AppCodec().Unmarshal(result.Value,&out);return out,e
 }
 privateHead:=func(instance *App)types.QueryPrivateGenomeHeadResponse{
  var out types.QueryPrivateGenomeHeadResponse
  route:=instance.GRPCQueryRouter().Route("/inpinity.ai.v1.KnowledgeQuery/PrivateGenomeHead")
  require.NotNil(t,route)
  result,e:=route(view(instance),&abci.RequestQuery{Data:instance.AppCodec().MustMarshal(&types.QueryPrivateGenomeHeadRequest{})})
  require.NoError(t,e);require.NoError(t,instance.AppCodec().Unmarshal(result.Value,&out))
  return out
 }
 require.False(t,privateHead(a).Exists)
 private:=&types.MsgSubmitPrivateGenome{Authority:owner.String(),WindowEnd:100,CommitmentSha256:index}
 signers,_,err:=a.AppCodec().GetMsgV1Signers(private)
 require.NoError(t,err);require.Equal(t,[][]byte{[]byte(owner)},signers)
 both:=func(h int64,wire []byte,success bool){
  t.Helper()
  x,y:=step(a,h,wire)[0],step(restored,h,wire)[0]
  require.Equal(t,x.Code,y.Code);require.Equal(t,x.GasUsed,y.GasUsed)
  if success{require.Zero(t,x.Code,x.Log)}else{require.NotZero(t,x.Code,x.Log)}
  require.Equal(t,a.LastCommitID().Hash,restored.LastCommitID().Hash)
 }
 rejectPrivate:=func(h int64,wire []byte){
  both(h,wire,false)
  _,e:=privateQuery(a,100);require.Error(t,e)
  require.False(t,privateHead(a).Exists)
 }
 rejectPrivate(109,sign(key,"wrong-chain",gas,private))
 untrusted:=*private;untrusted.Authority=other.String()
 rejectPrivate(110,sign(peer,restoreChain,gas,&untrusted))
 invalidWindow:=*private;invalidWindow.WindowEnd=200
 rejectPrivate(111,sign(key,restoreChain,gas,&invalidWindow))
 rejectPrivate(112,sign(key,restoreChain,1,private))
 rejectPrivate(113,sign(key,restoreChain,gas,private,private))
 privatePrefix:=stateproof.PrivateEmptyPrefixKey()
 require.Equal(t,[]byte{8},privatePrefix)
 root113:=bytes.Clone(a.LastCommitID().Hash)
 privateEmpty,err:=queryKey(a,113,privatePrefix);require.NoError(t,err)
 require.NoError(t,stateproof.VerifyPrivateEmpty(root113,113,privateEmpty))
 require.Error(t,stateproof.VerifyEmpty(root113,113,privateEmpty))
 require.Error(t,stateproof.VerifyPrivateEmpty(root113,113,empty))
 require.Error(t,stateproof.VerifyPrivateEmpty(root113,113,stateproof.Evidence{Key:privatePrefix}))
 privateSeq:=a.AuthKeeper.GetAccount(view(a),owner).GetSequence()
 privateBalance:=a.BankKeeper.GetBalance(view(a),owner,sdk.DefaultBondDenom)
 privateWire:=sign(key,restoreChain,gas,private)
 both(114,privateWire,true)
 require.Equal(t,privateSeq+1,a.AuthKeeper.GetAccount(view(a),owner).GetSequence())
 require.Equal(t,privateBalance.Sub(sdk.NewInt64Coin(sdk.DefaultBondDenom,1)),a.BankKeeper.GetBalance(view(a),owner,sdk.DefaultBondDenom))
 first,err:=privateQuery(a,100);require.NoError(t,err)
 require.Equal(t,uint64(114),first.IncludedHeight)
 var privateRecord map[string]any
 require.NoError(t,json.Unmarshal(first.Record,&privateRecord))
 require.Equal(t,index,privateRecord["CommitmentSHA256"])
 require.Equal(t,first.RecordSha256,privateRecord["RecordSHA256"])
 require.Len(t,privateRecord,11)
 require.Equal(t,first.Record,privateHead(a).Checkpoint.Record)
 root114:=bytes.Clone(a.LastCommitID().Hash)
 privateKey,err:=stateproof.PrivateKey(100);require.NoError(t,err)
 require.Equal(t,"080000000000000064",hex.EncodeToString(privateKey))
 privateEvidence,err:=queryKey(a,114,privateKey);require.NoError(t,err)
 require.Equal(t,first.Record,privateEvidence.Value)
 privateIdentity:=stateproof.PrivateIdentity{Network:restoreChain,GenesisRoot:identity.GenesisRoot,
  Authority:owner.String(),WindowEnd:100,IncludedHeight:114,CommitmentSHA256:index,RecordSHA256:first.RecordSha256}
 provedPrivate,err:=stateproof.VerifyPrivateRecord(root114,114,privateIdentity,privateEvidence)
 require.NoError(t,err);require.Equal(t,first.RecordSha256,provedPrivate.RecordSHA256)
 badPrivate:=privateEvidence;badPrivate.Value=bytes.Clone(privateEvidence.Value);badPrivate.Value[0]^=1
 _,err=stateproof.VerifyPrivateRecord(root114,114,privateIdentity,badPrivate);require.Error(t,err)
 badPrivate=privateEvidence;badPrivate.Proof=nil
 _,err=stateproof.VerifyPrivateRecord(root114,114,privateIdentity,badPrivate);require.Error(t,err)
 _,err=stateproof.VerifyPrivateRecord(root114,114,privateIdentity,evidence);require.Error(t,err)
 _,err=stateproof.VerifyPrivateRecord(make([]byte,32),114,privateIdentity,privateEvidence);require.Error(t,err)
 _,err=stateproof.VerifyPrivateRecord(root114,113,privateIdentity,privateEvidence);require.Error(t,err)
 wrongPrivate:=privateIdentity;wrongPrivate.CommitmentSHA256=first.RecordSha256
 _,err=stateproof.VerifyPrivateRecord(root114,114,wrongPrivate,privateEvidence);require.Error(t,err)
 wrongPrivate=privateIdentity;wrongPrivate.Authority=other.String()
 _,err=stateproof.VerifyPrivateRecord(root114,114,wrongPrivate,privateEvidence);require.Error(t,err)
 populatedPrivate,err:=queryKey(a,114,privatePrefix);require.NoError(t,err)
 require.Empty(t,populatedPrivate.Value)
 require.Error(t,stateproof.VerifyPrivateEmpty(root114,114,populatedPrivate))
 require.Error(t,stateproof.VerifyPrivateEmpty(root114,114,privateEmpty))
 both(115,privateWire,false)
 both(116,sign(key,restoreChain,gas,private),false)
 againPrivate,err:=privateQuery(restored,100);require.NoError(t,err)
 require.Equal(t,first.Record,againPrivate.Record)
 // A second independent window, with the original predecessor.
 for h:=int64(117);h<=200;h++{
  step(a,h);step(restored,h)
 }
 nextPrivate:=&types.MsgSubmitPrivateGenome{Authority:owner.String(),WindowEnd:200,
  ExpectedPreviousRecordSha256:first.RecordSha256,CommitmentSha256:first.RecordSha256}
 stale:=*nextPrivate;stale.ExpectedPreviousRecordSha256=""
 both(201,sign(key,restoreChain,gas,&stale),false)
 both(202,sign(key,restoreChain,gas,nextPrivate),true)
 second,err:=privateQuery(a,200);require.NoError(t,err)
 require.Equal(t,uint64(202),second.IncludedHeight)
 require.Equal(t,second.Record,privateHead(restored).Checkpoint.Record)
 root202:=bytes.Clone(a.LastCommitID().Hash)
 privateHeadKey,err:=stateproof.PrivateHeadKey();require.NoError(t,err)
 require.Equal(t,"080000000000000000",hex.EncodeToString(privateHeadKey))
 secondKey,err:=stateproof.PrivateKey(200);require.NoError(t,err)
 privateHeadEvidence,err:=queryKey(a,202,privateHeadKey);require.NoError(t,err)
 secondEvidence,err:=queryKey(a,202,secondKey);require.NoError(t,err)
 selected,err:=stateproof.VerifyPrivateHead(root202,202,restoreChain,identity.GenesisRoot,owner.String(),privateHeadEvidence,secondEvidence)
 require.NoError(t,err);require.Equal(t,second.RecordSha256,selected.RecordSHA256)
 require.Equal(t,first.RecordSha256,selected.PreviousRecordSHA256)
 oldAt202,err:=queryKey(a,202,privateKey);require.NoError(t,err)
 _,err=stateproof.VerifyPrivateHead(root202,202,restoreChain,identity.GenesisRoot,owner.String(),privateHeadEvidence,oldAt202);require.Error(t,err)
 _,err=stateproof.VerifyPrivateHead(root202,202,restoreChain,identity.GenesisRoot,owner.String(),privateHeadEvidence,privateEvidence);require.Error(t,err)
 badPrivateHead:=privateHeadEvidence;badPrivateHead.Value=bytes.Clone(privateHeadEvidence.Value);badPrivateHead.Value[7]^=1
 _,err=stateproof.VerifyPrivateHead(root202,202,restoreChain,identity.GenesisRoot,owner.String(),badPrivateHead,secondEvidence);require.Error(t,err)
 // A second cold recovery now includes actual private records.
 privateImage:=recoveryImage(t,db)
 privateDB,err:=restoreImage(privateImage,sha256.Sum256(privateImage));require.NoError(t,err);defer privateDB.Close()
 recoveredPrivate:=open(privateDB)
 require.Equal(t,a.LastCommitID(),recoveredPrivate.LastCommitID())
 restoredPrivateHead,err:=queryKey(recoveredPrivate,202,privateHeadKey);require.NoError(t,err)
 restoredSecond,err:=queryKey(recoveredPrivate,202,secondKey);require.NoError(t,err)
 _,err=stateproof.VerifyPrivateHead(root202,202,restoreChain,identity.GenesisRoot,owner.String(),restoredPrivateHead,restoredSecond);require.NoError(t,err)
 oldPrivateEmpty,err:=queryKey(recoveredPrivate,113,privatePrefix);require.NoError(t,err)
 require.NoError(t,stateproof.VerifyPrivateEmpty(root113,113,oldPrivateEmpty))
 oldPrivateRecord,err:=queryKey(recoveredPrivate,114,privateKey);require.NoError(t,err)
 _,err=stateproof.VerifyPrivateRecord(root114,114,privateIdentity,oldPrivateRecord);require.NoError(t,err)
 step(a,203);step(restored,203);step(recoveredPrivate,203)
 require.Equal(t,a.LastCommitID().Hash,recoveredPrivate.LastCommitID().Hash)
 require.Equal(t,a.LastCommitID().Hash,restored.LastCommitID().Hash)
 t.Log("PASS private prefix absence, record membership, same-root head and cold proof recovery")
 publicAfter,err:=query(a);require.NoError(t,err);require.Equal(t,got.Record,publicAfter.Record)
 assertBankSupply(t,a);assertBankSupply(t,restored)
 t.Log("PASS isolated private SDK admission, signer/fee/rollback/replay, two windows and matching restored app hashes")
 // Actual signed policy transactions through SDK ante on two app copies.
 initPolicy:=&types.MsgInitAdmissionPolicy{Authority:owner.String()}
 foreignInit:=&types.MsgInitAdmissionPolicy{Authority:other.String()}
 both(204,sign(peer,restoreChain,gas,foreignInit),false)
 policyRoot204:=bytes.Clone(a.LastCommitID().Hash)
 both(205,sign(key,restoreChain,gas,initPolicy),true)
 policyRoot205:=bytes.Clone(a.LastCommitID().Hash)
 blocked:=&types.MsgSubmitPrivateGenome{Authority:owner.String(),WindowEnd:200,
  ExpectedPreviousRecordSha256:second.RecordSha256,CommitmentSha256:index}
 both(206,sign(key,restoreChain,gas,blocked),false)
 grant:=&types.MsgUpdateAdmissionPolicy{Authority:owner.String(),ExpectedRevision:1,
  Operator:other.String(),Scope:2,WindowEnd:300,FromHeight:301,ThroughHeight:304}
 both(207,sign(key,restoreChain,gas,grant),true)
 policyRoot207:=bytes.Clone(a.LastCommitID().Hash)
 wrongUpdate:=*grant;wrongUpdate.Authority=other.String();wrongUpdate.ExpectedRevision=2
 both(208,sign(peer,restoreChain,gas,&wrongUpdate),false)
 scoped:=&types.MsgSubmitScopedPrivateGenome{Signer:other.String(),ExpectedRevision:2,WindowEnd:300,
  ExpectedPreviousRecordSha256:second.RecordSha256,CommitmentSha256:index}
 signers,_,err=a.AppCodec().GetMsgV1Signers(scoped)
 require.NoError(t,err);require.Equal(t,[][]byte{[]byte(other)},signers)
 both(209,sign(peer,restoreChain,gas,scoped),false)
 for h:=int64(210);h<=300;h++{step(a,h);step(restored,h)}
 // Wrong predecessor and wrong chain signatures cannot admit state.
 badScoped:=*scoped;badScoped.ExpectedPreviousRecordSha256=""
 both(301,sign(peer,restoreChain,gas,&badScoped),false)
 both(302,sign(peer,"wrong-chain",gas,scoped),false)
 both(303,sign(peer,restoreChain,gas,scoped),true)
 third,err:=privateQuery(a,300);require.NoError(t,err)
 require.Equal(t,uint64(303),third.IncludedHeight)
 var thirdRecord map[string]any
 require.NoError(t,json.Unmarshal(third.Record,&thirdRecord))
 require.Equal(t,owner.String(),thirdRecord["Authority"])
 require.Equal(t,second.RecordSha256,thirdRecord["PreviousRecordSHA256"])
 both(304,sign(peer,restoreChain,gas,scoped),false)
 both(305,sign(peer,restoreChain,gas,scoped),false)
 pause:=&types.MsgUpdateAdmissionPolicy{Authority:owner.String(),ExpectedRevision:2,Paused:true}
 both(306,sign(key,restoreChain,gas,pause),true)
 policyRoot306:=bytes.Clone(a.LastCommitID().Hash)
 direct:=*scoped;direct.Signer=owner.String();direct.ExpectedRevision=3
 both(307,sign(key,restoreChain,gas,&direct),false)
 unpause:=&types.MsgUpdateAdmissionPolicy{Authority:owner.String(),ExpectedRevision:3}
 both(308,sign(key,restoreChain,gas,unpause),true)
 staleScoped:=*scoped;staleScoped.ExpectedRevision=4
 both(309,sign(peer,restoreChain,gas,&staleScoped),false)
 old,err:=privateQuery(a,100);require.NoError(t,err);require.Equal(t,first.Record,old.Record)
 require.Equal(t,third.Record,privateHead(restored).Checkpoint.Record)
 assertBankSupply(t,a);assertBankSupply(t,restored)
 t.Log("PASS signed revision-bound policy initialization, scoped operator admission, pause, revocation and matching restored AppHashes")
 // Proofs from actual committed state, using independently retained roots
 // at each transition. Historical grants are not current permissions.
 policyID:=authority.Identity{ChainID:restoreChain,GenesisRoot:identity.GenesisRoot,Principal:hex.EncodeToString(owner)}
 policyPointer,err:=stateproof.PolicyHeadKey();require.NoError(t,err)
 require.Equal(t,"090000000000000000",hex.EncodeToString(policyPointer))
 policyKey:=func(rev uint64)[]byte{k,e:=stateproof.PolicyRevisionKey(rev);require.NoError(t,e);return k}
 require.Equal(t,"090000000000000002",hex.EncodeToString(policyKey(2)))
 policyEmpty:=stateproof.PolicyEmptyPrefixKey()
 // Historical roots are obtained from the independently retained app DB,
 // not from the untrusted proof response.
 proofAt:=func(h int64,k []byte)stateproof.Evidence{
  e,er:=queryKey(a,h,k);require.NoError(t,er);return e
 }
 // Current root is 309; verify the revision 4 unpause and its immediate
 // predecessor. The previously revoked operator cannot submit again.
 policyRoot:=bytes.Clone(a.LastCommitID().Hash)
 policyHead:=proofAt(309,policyPointer)
 policyCurrent:=proofAt(309,policyKey(4))
 policyPrevious:=proofAt(309,policyKey(3))
 policyRecord,err:=stateproof.VerifyPolicyHead(policyRoot,309,policyID,policyHead,policyCurrent,&policyPrevious)
 require.NoError(t,err);require.Equal(t,uint64(4),policyRecord.State.Revision)
 require.False(t,policyRecord.State.Paused);require.Equal(t,authority.Grant{},policyRecord.State.Grant)
 _,err=authority.Evaluate(policyRecord.State,authority.Request{Identity:policyID,
  Signer:hex.EncodeToString(other),Scope:authority.Private,Window:300,Height:310,ExpectedRevision:4})
 require.ErrorIs(t,err,authority.ErrScope)
 _,err=stateproof.VerifyPolicyHead(policyRoot,309,policyID,policyHead,policyCurrent,nil);require.Error(t,err)
 wrongPolicy:=policyID;wrongPolicy.Principal=hex.EncodeToString(other)
 _,err=stateproof.VerifyPolicyHead(policyRoot,309,wrongPolicy,policyHead,policyCurrent,&policyPrevious);require.Error(t,err)
 wrongPolicy=policyID;wrongPolicy.ChainID="other"
 _,err=stateproof.VerifyPolicyHead(policyRoot,309,wrongPolicy,policyHead,policyCurrent,&policyPrevious);require.Error(t,err)
 _,err=stateproof.VerifyPolicyHead(make([]byte,32),309,policyID,policyHead,policyCurrent,&policyPrevious);require.Error(t,err)
 badPolicy:=policyCurrent;badPolicy.Value=bytes.Clone(badPolicy.Value);badPolicy.Value[0]^=1
 _,err=stateproof.VerifyPolicyHead(policyRoot,309,policyID,policyHead,badPolicy,&policyPrevious);require.Error(t,err)
 oldPolicy:=proofAt(309,policyKey(2))
 _,err=stateproof.VerifyPolicyHead(policyRoot,309,policyID,policyHead,oldPolicy,&policyPrevious);require.Error(t,err)
 oldPolicy=proofAt(207,policyKey(2))
 _,err=stateproof.VerifyPolicyHead(policyRoot,309,policyID,policyHead,policyCurrent,&oldPolicy);require.Error(t,err)
 require.Error(t,stateproof.VerifyPolicyEmpty(policyRoot,309,proofAt(309,policyEmpty)))
 // Committed state roots captured during execution, before moving on.
 emptyPolicy:=proofAt(204,policyEmpty)
 require.NoError(t,stateproof.VerifyPolicyEmpty(policyRoot204,204,emptyPolicy))
 require.Error(t,stateproof.VerifyPolicyEmpty(policyRoot,309,emptyPolicy))
 initialPolicy,err:=stateproof.VerifyPolicyHead(policyRoot205,205,policyID,proofAt(205,policyPointer),proofAt(205,policyKey(1)),nil)
 require.NoError(t,err);require.True(t,initialPolicy.State.Paused)
 prevAt207:=proofAt(207,policyKey(1))
 grantedPolicy,err:=stateproof.VerifyPolicyHead(policyRoot207,207,policyID,proofAt(207,policyPointer),proofAt(207,policyKey(2)),&prevAt207)
 require.NoError(t,err);require.Equal(t,hex.EncodeToString(other),grantedPolicy.State.Grant.Operator)
 _,err=authority.Evaluate(grantedPolicy.State,authority.Request{Identity:policyID,Signer:hex.EncodeToString(other),Scope:authority.Private,Window:300,Height:301,ExpectedRevision:2});require.NoError(t,err)
 prevAt306:=proofAt(306,policyKey(2))
 pausedPolicy,err:=stateproof.VerifyPolicyHead(policyRoot306,306,policyID,proofAt(306,policyPointer),proofAt(306,policyKey(3)),&prevAt306)
 require.NoError(t,err);require.True(t,pausedPolicy.State.Paused)
 t.Log("PASS actual policy prefix absence, same-root head/predecessor, grant, pause, unpause and stale proof rejection")


}
