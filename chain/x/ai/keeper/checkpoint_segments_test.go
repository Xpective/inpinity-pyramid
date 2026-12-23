//go:build ai_knowledge_tx

package keeper

import (
 "encoding/binary"
 "encoding/json"
 "errors"
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestCheckpointSegmentTransport(t *testing.T){
 raw,pin:=privateArchiveFixture(t)
 k,ctx,_,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(400)
 require.NoError(t,k.InitPrivateGenomeGenesis(ctx,raw,pin))
 files:=map[string][]byte{}
 manifest,mp,err:=k.ExportCheckpointSegments(ctx,1,func(p string,b []byte)error{
  require.NotContains(t,files,p);files[p]=append([]byte(nil),b...);return nil
 })
 require.NoError(t,err)
 require.Len(t,files,4)
 m,err:=k.readSegmentManifest(manifest,mp);require.NoError(t,err)
 require.Len(t,m.Public,2);require.Len(t,m.Private,2)
 require.Equal(t,uint64(300),m.Private[1].Last.Window)
 require.Equal(t,m.Private[0].Last,m.Private[1].Before)
 for _,kind:=range []string{"public","private"}{
  entries:=m.Public;if kind=="private"{entries=m.Private}
  for i,d:=range entries{
   require.NoError(t,k.VerifyCheckpointSegment(manifest,mp,kind,i,files[d.SHA256]))
   var seg checkpointSegment
   require.NoError(t,json.Unmarshal(files[d.SHA256],&seg))
   require.Len(t,seg.Records,1)
   var expected []byte
   if kind=="public"{expected,err=k.checkpoints.Get(ctx,d.FirstWindow)}else{expected,err=k.privateGenomes.Get(ctx,d.FirstWindow)}
   require.NoError(t,err)
   require.Equal(t,expected,[]byte(seg.Records[0]))
  }
 }
 reads:=[]string{}
 fetch:=func(p string)([]byte,error){reads=append(reads,p);b,ok:=files[p];if !ok{return nil,errors.New("missing segment")};return b,nil}
 require.NoError(t,k.VerifyCheckpointSegments(manifest,mp,fetch))
 require.Equal(t,[]string{m.Public[0].SHA256,m.Public[1].SHA256,m.Private[0].SHA256,m.Private[1].SHA256},reads)
 // Selected segment remains independently verifiable even if another
 // file is missing, but complete archive verification must fail.
 delete(files,m.Public[0].SHA256)
 require.NoError(t,k.VerifyCheckpointSegment(manifest,mp,"private",1,files[m.Private[1].SHA256]))
 require.Error(t,k.VerifyCheckpointSegments(manifest,mp,fetch))
 d:=m.Private[1]
 require.ErrorIs(t,k.VerifyCheckpointSegment(manifest,strings.Repeat("0",64),"private",1,files[d.SHA256]),types.ErrInvalidGenesis)
 require.ErrorIs(t,k.VerifyCheckpointSegment(manifest,mp,"public",1,files[d.SHA256]),types.ErrInvalidGenesis)
 require.ErrorIs(t,k.VerifyCheckpointSegment(manifest,mp,"private",2,files[d.SHA256]),types.ErrInvalidGenesis)
 require.ErrorIs(t,k.VerifyCheckpointSegment(manifest,mp,"private",1,append(append([]byte(nil),files[d.SHA256]...),'\n')),types.ErrInvalidGenesis)
 // Even a rehashed invalid descriptor or record lineage must fail.
 bad:=m;bad.Private=append([]SegmentDescriptor(nil),m.Private...);bad.Private[1].Before=SegmentCursor{}
 forged,err:=json.Marshal(bad);require.NoError(t,err)
 require.ErrorIs(t,k.VerifyCheckpointSegment(forged,manifestPin(forged),"private",1,files[d.SHA256]),types.ErrInvalidGenesis)
 var seg checkpointSegment;require.NoError(t,json.Unmarshal(files[d.SHA256],&seg))
 var r PrivateGenomeRecord;require.NoError(t,json.Unmarshal(seg.Records[0],&r))
 r.PreviousRecordSHA256=strings.Repeat("0",64);r.RecordSHA256=privateGenomeDigest(r)
 seg.Records[0],err=json.Marshal(r);require.NoError(t,err)
 altered,err:=json.Marshal(seg);require.NoError(t,err)
 bad=m;bad.Private=append([]SegmentDescriptor(nil),m.Private...)
 bad.Private[1].SHA256=segmentPin(altered);bad.Private[1].Last.RecordSHA256=r.RecordSHA256
 forged,err=json.Marshal(bad);require.NoError(t,err)
 require.ErrorIs(t,k.VerifyCheckpointSegment(forged,manifestPin(forged),"private",1,altered),types.ErrInvalidGenesis)
 // Export is read-only and reproducible, including the original legacy registry.
 again,againPin,err:=k.ExportCheckpointSegments(ctx,1,func(string,[]byte)error{return nil})
 require.NoError(t,err);require.Equal(t,manifest,again);require.Equal(t,mp,againPin)
 archive,archivePin,err:=k.ExportPrivateGenomeGenesis(ctx)
 require.NoError(t,err);require.Equal(t,raw,archive);require.Equal(t,pin,archivePin)
}

func TestCheckpointSegmentExportBoundaries(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("segments-study").WithBlockHeight(401)
 emit:=func(string,[]byte)error{return nil}
 raw,pin,err:=k.ExportCheckpointSegments(ctx,2,emit);require.NoError(t,err)
 require.NoError(t,k.VerifyCheckpointSegments(raw,pin,func(string)([]byte,error){t.Fatal("empty archive read");return nil,nil}))
 for _,n:=range []int{0,-1,MaxSegmentRows+1}{
  _,_,err=k.ExportCheckpointSegments(ctx,n,emit);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 }
 prev:=""
 for _,w:=range []uint64{100,200,400}{
  r,e:=k.submitPrivateGenome(ctx.WithBlockHeight(int64(w+1)),actor,w,prev,strings.Repeat("a",64))
  require.NoError(t,e);prev=r.RecordSHA256
 }
 raw,pin,err=k.ExportCheckpointSegments(ctx,2,emit);require.NoError(t,err)
 m,err:=k.readSegmentManifest(raw,pin);require.NoError(t,err)
 require.Empty(t,m.Public);require.Len(t,m.Private,2);require.Equal(t,2,m.Private[0].Count);require.Equal(t,1,m.Private[1].Count)
 failed:=errors.New("sink failure")
 raw,pin,err=k.ExportCheckpointSegments(ctx,2,func(string,[]byte)error{return failed})
 require.ErrorIs(t,err,failed);require.Nil(t,raw);require.Empty(t,pin)
 var pointer [8]byte;binary.BigEndian.PutUint64(pointer[:],200)
 require.NoError(t,k.privateGenomes.Set(ctx,0,pointer[:]))
 _,_,err=k.ExportCheckpointSegments(ctx,2,emit);require.ErrorIs(t,err,types.ErrInvalidGenesis)
}
