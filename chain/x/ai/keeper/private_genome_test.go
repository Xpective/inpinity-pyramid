package keeper

import (
 "encoding/json"
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestPrivateGenomeCandidate(t *testing.T){
 k,ctx,actor,legacy:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(101)
 require.NoError(t,k.registerKnowledge(ctx,actor,0,legacy))
 publicPin,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 public,err:=k.submitCheckpoint(ctx,actor,100,"",publicPin,proof)
 require.NoError(t,err)
 opaque:=strings.Repeat("a",64)
 a,err:=k.submitPrivateGenome(ctx,actor,100,"",opaque)
 require.NoError(t,err)
 require.Equal(t,uint64(101),a.IncludedHeight)
 require.Equal(t,uint64(0),a.MissingWindows)
 require.Equal(t,opaque,a.CommitmentSHA256)
 require.Equal(t,privateGenomeDigest(a),a.RecordSHA256)
 got,err:=k.PrivateGenome(ctx,100);require.NoError(t,err);require.Equal(t,a,got)
 _,err=k.submitPrivateGenome(ctx,actor,100,a.RecordSHA256,opaque)
 require.ErrorIs(t,err,types.ErrVersionConflict)
 _,err=k.submitPrivateGenome(ctx.WithBlockHeight(301),actor,300,"",opaque)
 require.ErrorIs(t,err,types.ErrVersionConflict)
 b,err:=k.submitPrivateGenome(ctx.WithBlockHeight(301),actor,300,a.RecordSHA256,strings.Repeat("b",64))
 require.NoError(t,err)
 require.Equal(t,uint64(1),b.MissingWindows)
 require.Equal(t,a.RecordSHA256,b.PreviousRecordSHA256)
 require.Equal(t,uint64(100),b.PreviousWindow)
 head,err:=k.privateGenomeHead(ctx);require.NoError(t,err);require.Equal(t,b,head)
 got,err=k.PrivateGenome(ctx,100);require.NoError(t,err);require.Equal(t,a,got)
 _,err=k.PrivateGenome(ctx,200);require.Error(t,err)
 p,err:=k.Checkpoint(ctx,100);require.NoError(t,err);require.Equal(t,public,p)
 old,err:=k.KnowledgeReceipt(ctx,1);require.NoError(t,err);require.Equal(t,string(legacy),old.Receipt)
}

func TestPrivateGenomeRejectRollbackAndCorruption(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(101)
 opaque:=strings.Repeat("a",64)
 _,err:=k.submitPrivateGenome(ctx,"other",100,"",opaque);require.ErrorIs(t,err,types.ErrUnauthorized)
 for _,window:=range []uint64{0,99,200}{
  _,err=k.submitPrivateGenome(ctx,actor,window,"",opaque);require.ErrorIs(t,err,types.ErrInvalidInput)
 }
 for _,height:=range []int64{100,201,-1}{
  _,err=k.submitPrivateGenome(ctx.WithBlockHeight(height),actor,100,"",opaque);require.ErrorIs(t,err,types.ErrInvalidInput)
 }
 _,err=k.submitPrivateGenome(ctx,actor,100,"","private text");require.ErrorIs(t,err,types.ErrInvalidInput)
 _,err=k.submitPrivateGenome(ctx.WithChainID(""),actor,100,"",opaque);require.ErrorIs(t,err,types.ErrInvalidInput)
 outer,_:=ctx.CacheContext()
 _,err=k.submitPrivateGenome(outer,actor,100,"",opaque);require.NoError(t,err)
 _,err=k.PrivateGenome(ctx,100);require.Error(t,err)
 a,err:=k.submitPrivateGenome(ctx,actor,100,"",opaque);require.NoError(t,err)
 _,err=k.submitPrivateGenome(ctx.WithChainID("other").WithBlockHeight(201),actor,200,a.RecordSHA256,opaque)
 require.ErrorIs(t,err,types.ErrInvalidInput)
 require.NoError(t,k.privateGenomes.Remove(ctx,0))
 _,err=k.privateGenomeHead(ctx);require.ErrorIs(t,err,types.ErrInvalidInput)
 require.NoError(t,k.privateGenomes.Set(ctx,0,[]byte{1}))
 _,err=k.privateGenomeHead(ctx);require.ErrorIs(t,err,types.ErrInvalidInput)
 a.RecordSHA256=opaque
 raw,err:=json.Marshal(a);require.NoError(t,err)
 require.NoError(t,k.privateGenomes.Set(ctx,100,raw))
 _,err=k.PrivateGenome(ctx,100);require.ErrorIs(t,err,types.ErrInvalidInput)
 require.ErrorIs(t,k.rejectPrivateGenomeExport(ctx),types.ErrInvalidGenesis)
}
