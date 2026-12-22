package keeper

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "strconv"
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// Synthetic one-row membership witness; no claim of independent archive
// provenance. Cross-language proof compatibility is tested in commitment.
func checkpointProof(t *testing.T,chain,genesis string,window uint64)(string,[]byte){
 t.Helper()
 end:=strconv.FormatUint(window,10)
 row:=[]string{commitment.StudyIndexRow,end,strings.Repeat("a",64),strings.Repeat("b",64),strings.Repeat("c",64)}
 raw,err:=json.Marshal(row);require.NoError(t,err)
 sum:=sha256.Sum256(append([]byte{0},raw...))
 root:=hex.EncodeToString(sum[:])
 manifest:=map[string]any{"schema":commitment.StudyIndex,"algorithm":"sha256-ordered-v1",
 "tail_page_sha256":row[4],"chain_id":chain,"genesis_root":genesis,"tip_passport_sha256":row[2],
 "last_window":end,"count":1,"root":root,"stored_on_chain":false,"active_knowledge":false}
 raw,err=json.Marshal(manifest);require.NoError(t,err)
 sum=sha256.Sum256(append([]byte(commitment.StudyIndex+"\x00"),raw...))
 pin:=hex.EncodeToString(sum[:])
 raw,err=json.Marshal(map[string]any{"manifest":manifest,"proof":map[string]any{
  "record":row,"index":0,"count":1,"siblings":[][]string{},"root":root}})
 require.NoError(t,err)
 return pin,raw
}

func TestCheckpointCandidateHistory(t *testing.T){
 k,ctx,actor,legacy:=knowledgeFixture(t)
 ctx=ctx.WithChainID("checkpoint-study").WithBlockHeight(101)
 require.NoError(t,k.registerKnowledge(ctx,actor,0,legacy))
 pin,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 a,err:=k.submitCheckpoint(ctx,actor,100,"",pin,proof)
 require.NoError(t,err)
 require.Equal(t,uint64(101),a.IncludedHeight)
 require.Equal(t,uint64(0),a.MissingWindows)
 require.Equal(t,checkpointDigest(a),a.RecordSHA256)
 got,err:=k.Checkpoint(ctx,100);require.NoError(t,err);require.Equal(t,a,got)
 _,err=k.submitCheckpoint(ctx,actor,100,a.RecordSHA256,pin,proof)
 require.ErrorIs(t,err,types.ErrVersionConflict)
 pin,proof=checkpointProof(t,ctx.ChainID(),checkpointGenesis,300)
 _,err=k.submitCheckpoint(ctx.WithBlockHeight(300),actor,300,a.RecordSHA256,pin,proof)
 require.ErrorIs(t,err,types.ErrInvalidInput)
 _,err=k.submitCheckpoint(ctx.WithBlockHeight(310),actor,300,"",pin,proof)
 require.ErrorIs(t,err,types.ErrVersionConflict)
 b,err:=k.submitCheckpoint(ctx.WithBlockHeight(310),actor,300,a.RecordSHA256,pin,proof)
 require.NoError(t,err)
 require.Equal(t,uint64(1),b.MissingWindows)
 require.Equal(t,uint64(100),b.PreviousWindow)
 require.Equal(t,a.RecordSHA256,b.PreviousRecordSHA256)
 require.Equal(t,uint64(310),b.IncludedHeight)
 got,err=k.checkpointHead(ctx);require.NoError(t,err);require.Equal(t,b,got)
 got,err=k.Checkpoint(ctx,100);require.NoError(t,err);require.Equal(t,a,got)
 _,err=k.Checkpoint(ctx,200);require.Error(t,err)
 legacyRecord,err:=k.KnowledgeReceipt(ctx,1);require.NoError(t,err)
 require.Equal(t,string(legacy),legacyRecord.Receipt)
}

func TestCheckpointCandidateRejectAndRollback(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("checkpoint-study").WithBlockHeight(101)
 pin,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 _,err:=k.submitCheckpoint(ctx,"other",100,"",pin,proof);require.ErrorIs(t,err,types.ErrUnauthorized)
 _,err=k.submitCheckpoint(ctx,actor,100,"",strings.Repeat("0",64),proof);require.ErrorIs(t,err,types.ErrInvalidInput)
 _,err=k.submitCheckpoint(ctx,actor,100,"",pin,append(proof,'!'));require.ErrorIs(t,err,types.ErrInvalidInput)
 for _,identity:=range [][2]string{{"other",checkpointGenesis},{ctx.ChainID(),strings.Repeat("0",64)}}{
  bad,p:=checkpointProof(t,identity[0],identity[1],100)
  _,err=k.submitCheckpoint(ctx,actor,100,"",bad,p);require.ErrorIs(t,err,types.ErrInvalidInput)
 }
 for _,window:=range []uint64{0,99,200}{
  _,err=k.submitCheckpoint(ctx,actor,window,"",pin,proof);require.ErrorIs(t,err,types.ErrInvalidInput)
 }
 _,err=k.Checkpoint(ctx,100);require.Error(t,err)
 outer,_:=ctx.CacheContext()
 _,err=k.submitCheckpoint(outer,actor,100,"",pin,proof);require.NoError(t,err)
 _,err=k.Checkpoint(ctx,100);require.Error(t,err)
 a,err:=k.submitCheckpoint(ctx,actor,100,"",pin,proof);require.NoError(t,err)
 require.NoError(t,k.checkpoints.Set(ctx,0,[]byte{1}))
 _,err=k.checkpointHead(ctx);require.ErrorIs(t,err,types.ErrInvalidInput)
 a.RecordSHA256=strings.Repeat("0",64)
 raw,err:=json.Marshal(a);require.NoError(t,err)
 require.NoError(t,k.checkpoints.Set(ctx,100,raw))
 _,err=k.Checkpoint(ctx,100);require.ErrorIs(t,err,types.ErrInvalidInput)
}
