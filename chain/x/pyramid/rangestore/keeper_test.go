package rangestore
import(
 "bytes"
 "context"
 "encoding/json"
 "net/http/httptest"
 "os"
 "strings"
 "testing"

 "cosmossdk.io/log/v2"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/store/v2"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)
func open(t *testing.T,db dbm.DB)(Keeper,sdk.Context,storetypes.CommitMultiStore){
 key:=storetypes.NewKVStoreKey("range_fixture")
 ms:=store.NewCommitMultiStore(db,log.NewNopLogger());ms.MountStoreWithDB(key,storetypes.StoreTypeIAVL,nil)
 require.NoError(t,ms.LoadLatestVersion());k,err:=New(key,"fixture");require.NoError(t,err)
 return k,sdk.NewContext(ms,cmtproto.Header{ChainID:"fixture"},false,log.NewNopLogger()),ms
}
func TestRangeReopenAndReject(t *testing.T){
 dir:=t.TempDir();db,err:=dbm.NewGoLevelDB("fixture",dir,nil);require.NoError(t,err)
 k,ctx,ms:=open(t,db)
 pi:=strings.Repeat("1",2001)
 m,err:=Build(1000001,1002001,pi,pi,Root,strings.Repeat("a",64));require.NoError(t,err)
 s:=Segment{m,pi,pi,m.Pin()}
 bad:=s;bad.Pi="2"+pi[1:]
 require.Error(t,k.Append(ctx,Root,s.Pin,bad))
 require.NoError(t,k.Append(ctx,Root,s.Pin,s));require.Error(t,k.Append(ctx,Root,s.Pin,s))
 score,err:=k.Score(ctx,1000002);require.NoError(t,err);require.Equal(t,uint32(195),score)
 _,err=k.Score(ctx,1002002);require.Error(t,err)
 id:=ms.Commit();require.NoError(t,db.Close())
 db,err=dbm.NewGoLevelDB("fixture",dir,nil);require.NoError(t,err);defer db.Close()
 k,ctx,ms=open(t,db);require.Equal(t,id,ms.LastCommitID())
 got,err:=k.Row(ctx,1001);require.NoError(t,err);require.Equal(t,s,got)
 require.Error(t,k.Append(ctx,Root,s.Pin,s))
 proof,err:=k.Proof(ctx,1000002);require.NoError(t,err)
 require.NoError(t,VerifyProof(proof,s.Pin))
 proof.Pi=2;require.Error(t,VerifyProof(proof,s.Pin))
}
func TestCanonicalExtensionVector(t *testing.T){
 path:=os.Getenv("INPINITY_RANGE_VECTORS");if path==""{t.Skip("real Python vectors not supplied")}
 raw,err:=os.ReadFile(path);require.NoError(t,err)
 var vector struct{Segment Segment;Scores map[uint32]uint64;Qualifying []uint64}
 require.NoError(t,json.Unmarshal(raw,&vector))
 db:=dbm.NewMemDB();defer db.Close();k,ctx,ms:=open(t,db)
 s:=vector.Segment
 require.Equal(t,uint64(1000001),s.Manifest.First);require.Equal(t,uint64(1004004),s.Manifest.Last)
 require.NoError(t,k.Append(ctx,Root,s.Pin,s))
 scores:=map[uint32]uint64{};qualifying:=[]uint64{}
 for row:=s.Manifest.FirstRow;row<=s.Manifest.LastRow;row++{
  segment,err:=k.Row(ctx,row);require.NoError(t,err)
  first:=(row-1)*(row-1)+1;width,_:=geometry.PositionCount(row);offset:=first-s.Manifest.First
  pi,phi:=[]byte(segment.Pi[offset:offset+width]),[]byte(segment.Phi[offset:offset+width])
  for pos:=uint64(1);pos<=width;pos++{
   result,err:=rarity.AnalyzeCompleteRowV1(row,pos,pi,phi);require.NoError(t,err)
   scores[result.Score]++;if result.Score>190{qualifying=append(qualifying,first+pos-1)}
  }
 }
 require.Equal(t,vector.Scores,scores);require.Equal(t,vector.Qualifying,qualifying)
 // The real two-implementation Python digits must also reconstruct
 // the committed contiguous prefix, not merely match a score census.
 id:=ms.Commit()
 q:=ms.(storetypes.Queryable)
 key:=[]byte("cursor/v1")
 r,err:=q.Query(&storetypes.RequestQuery{Path:"/range_fixture/key",Data:key,Height:id.Version,Prove:true})
 require.NoError(t,err)
 value:=StateValue{Key:key,Value:r.Value,Proof:r.ProofOps}
 frontier,err:=VerifyCommittedPrefix(id.Hash,"range_fixture",[]Segment{s},s.Pin,value)
 require.NoError(t,err);require.Equal(t,Cursor{1004004,s.Pin,1},frontier)
 for _,slot:=range []uint64{1000001,1001001,1002001,1002002,1004004}{
  proof,err:=k.Proof(ctx,slot);require.NoError(t,err);require.NoError(t,VerifyProof(proof,s.Pin))
 }
 bad:=s;bad.Phi=string('0'+(s.Phi[0]-'0'+1)%10)+s.Phi[1:]
 _,err=VerifyCommittedPrefix(id.Hash,"range_fixture",[]Segment{bad},s.Pin,value);require.Error(t,err)
 t.Logf("PASS real range %s, %d qualifying slots",s.Manifest.RangeRoot,len(qualifying))
}

func TestProofHandlerReadOnly(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close();k,ctx,_:=open(t,db)
 pi:=strings.Repeat("1",2001)
 m,err:=Build(1000001,1002001,pi,pi,Root,strings.Repeat("a",64));require.NoError(t,err)
 require.NoError(t,k.Append(ctx,Root,m.Pin(),Segment{m,pi,pi,m.Pin()}))
 handler:=ProofHandler(func(_ context.Context,s uint64)(SlotProof,error){return k.Proof(ctx,s)})
 for _,tc:=range []struct{method,path string;status int}{
  {"GET","/?slot=1000002",200},{"POST","/?slot=1000002",405},
  {"GET","/?slot=1000002&slot=1000003",400},{"GET","/?slot=1000000",400},
  {"GET","/?slot=1000002&x=%ZZ",400},{"GET","/?slot=1002002",503},
 }{
  w:=httptest.NewRecorder();handler.ServeHTTP(w,httptest.NewRequest(tc.method,tc.path,nil))
  require.Equal(t,tc.status,w.Code)
  if tc.status==200{
   var v struct{Manifest map[string]string;ManifestPin string `json:"manifest_pin"`;ScoreAuthenticated bool `json:"score_authenticated_by_path"`}
   require.NoError(t,json.Unmarshal(w.Body.Bytes(),&v));require.Equal(t,m.Pin(),v.ManifestPin)
   require.Equal(t,manifestWire(m),v.Manifest);require.False(t,v.ScoreAuthenticated)
  }
 }
}

func TestFullRangeStateMembership(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close();k,ctx,ms:=open(t,db)
 pi:=strings.Repeat("1",2001);m,err:=Build(1000001,1002001,pi,pi,Root,strings.Repeat("a",64));require.NoError(t,err)
 require.NoError(t,k.Append(ctx,Root,m.Pin(),Segment{m,pi,pi,m.Pin()}))
 id:=ms.Commit()
 queryable,ok:=ms.(storetypes.Queryable);require.True(t,ok)
 query:=func(key []byte)StateValue{
  res,err:=queryable.Query(&storetypes.RequestQuery{Path:"/range_fixture/key",Data:key,Height:id.Version,Prove:true})
  require.NoError(t,err);require.NotNil(t,res.ProofOps)
  return StateValue{Key:key,Value:res.Value,Proof:res.ProofOps}
 }
 index,value:=query(rowKey(1001)),query(segKey(1000001))
 result,err:=VerifyStateRange(id.Hash,"range_fixture",1000002,index,value)
 require.NoError(t,err);require.Equal(t,uint32(195),result.Score)
 _,err=VerifyStateRange(make([]byte,32),"range_fixture",1000002,index,value);require.Error(t,err)
 _,err=VerifyStateRange(id.Hash,"foreign_store",1000002,index,value);require.Error(t,err)
 value.Value=append(bytes.Clone(value.Value),' ')
 _,err=VerifyStateRange(id.Hash,"range_fixture",1000002,index,value);require.Error(t,err)
}

func TestCommittedContiguousPrefix(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close();k,ctx,ms:=open(t,db)
 prior:=Root;segments:=[]Segment{}
 for _,row:=range []uint64{1001,1002}{
  pi:=strings.Repeat("1",int(2*row-1));phi:=strings.Repeat("2",int(2*row-1))
  m,err:=Build((row-1)*(row-1)+1,row*row,pi,phi,prior,strings.Repeat("a",64));require.NoError(t,err)
  s:=Segment{m,pi,phi,m.Pin()};require.NoError(t,k.Append(ctx,prior,s.Pin,s))
  segments=append(segments,s);prior=s.Pin
 }
 id:=ms.Commit()
 q:=ms.(storetypes.Queryable)
 key:=[]byte("cursor/v1")
 r,err:=q.Query(&storetypes.RequestQuery{Path:"/range_fixture/key",Data:key,Height:id.Version,Prove:true})
 require.NoError(t,err)
 v:=StateValue{Key:key,Value:r.Value,Proof:r.ProofOps}
 c,err:=VerifyCommittedPrefix(id.Hash,"range_fixture",segments,prior,v)
 require.NoError(t,err);require.Equal(t,Cursor{1004004,prior,2},c)
 for _,bad:=range [][]Segment{segments[1:],segments[:1],{segments[1],segments[0]},{segments[0],segments[0]}}{
  _,err=VerifyCommittedPrefix(id.Hash,"range_fixture",bad,prior,v);require.Error(t,err)
 }
 _,err=VerifyCommittedPrefix(id.Hash,"range_fixture",segments[:1],segments[0].Pin,v);require.Error(t,err)
 changed:=append([]Segment(nil),segments...);changed[1].Phi="3"+changed[1].Phi[1:]
 _,err=VerifyPrefix(changed,prior);require.Error(t,err)
 _,err=VerifyCommittedPrefix(make([]byte,32),"range_fixture",segments,prior,v);require.Error(t,err)
 _,err=VerifyCommittedPrefix(id.Hash,"foreign_store",segments,prior,v);require.Error(t,err)
 v.Value=append(bytes.Clone(v.Value),' ')
 _,err=VerifyCommittedPrefix(id.Hash,"range_fixture",segments,prior,v);require.Error(t,err)
}
