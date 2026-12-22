//go:build ai_knowledge_tx

package keeper

import (
 "encoding/binary"
 "encoding/json"
 "strings"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func checkpointArchiveFixture(t *testing.T)([]byte,string){
 t.Helper()
 k,ctx,actor,legacy:=knowledgeFixture(t)
 ctx=ctx.WithChainID("checkpoint-study").WithBlockHeight(101)
 require.NoError(t,k.registerKnowledge(ctx,actor,0,legacy))
 pin,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 a,err:=k.submitCheckpoint(ctx,actor,100,"",pin,proof);require.NoError(t,err)
 pin,proof=checkpointProof(t,ctx.ChainID(),checkpointGenesis,300)
 _,err=k.submitCheckpoint(ctx.WithBlockHeight(310),actor,300,a.RecordSHA256,pin,proof);require.NoError(t,err)
 raw,digest,err:=k.ExportCheckpointGenesis(ctx.WithBlockHeight(400))
 require.NoError(t,err)
 return raw,digest
}

func TestCheckpointArchiveRoundTrip(t *testing.T){
 raw,pin:=checkpointArchiveFixture(t)
 k,ctx,actor,legacy:=knowledgeFixture(t)
 ctx=ctx.WithChainID("checkpoint-study").WithBlockHeight(400)
 require.NoError(t,k.InitCheckpointGenesis(ctx,raw,pin))
 again,againPin,err:=k.ExportCheckpointGenesis(ctx);require.NoError(t,err)
 require.Equal(t,raw,again);require.Equal(t,pin,againPin)
 a,err:=k.Checkpoint(ctx,100);require.NoError(t,err)
 b,err:=k.Checkpoint(ctx,300);require.NoError(t,err)
 require.Equal(t,uint64(101),a.IncludedHeight)
 require.Equal(t,uint64(310),b.IncludedHeight)
 require.Equal(t,uint64(1),b.MissingWindows)
 require.Equal(t,a.RecordSHA256,b.PreviousRecordSHA256)
 old,err:=k.KnowledgeReceipt(ctx,1);require.NoError(t,err)
 require.Equal(t,string(legacy),old.Receipt)
 require.ErrorIs(t,k.InitCheckpointGenesis(ctx,raw,pin),types.ErrInvalidGenesis)
 next,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,400)
 c,err:=k.submitCheckpoint(ctx.WithBlockHeight(405),actor,400,b.RecordSHA256,next,proof)
 require.NoError(t,err);require.Equal(t,b.RecordSHA256,c.PreviousRecordSHA256)
 _,_,err=k.ExportCheckpointGenesis(ctx.WithBlockHeight(405));require.NoError(t,err)
}

func TestCheckpointArchiveRejectWithoutWrite(t *testing.T){
 raw,pin:=checkpointArchiveFixture(t)
 k,ctx,_,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("checkpoint-study").WithBlockHeight(400)
 require.ErrorIs(t,k.InitCheckpointGenesis(ctx,raw,strings.Repeat("0",64)),types.ErrInvalidGenesis)
 require.ErrorIs(t,k.InitCheckpointGenesis(ctx,append(append([]byte(nil),raw...),10),pin),types.ErrInvalidGenesis)
 require.ErrorIs(t,k.InitCheckpointGenesis(ctx.WithBlockHeight(399),raw,pin),types.ErrInvalidGenesis)
 require.ErrorIs(t,k.InitCheckpointGenesis(ctx.WithChainID("other"),raw,pin),types.ErrInvalidGenesis)
 for name,change:=range map[string]func(*checkpointGenesisArchive){
  "schema":func(a *checkpointGenesisArchive){a.Schema="unknown"},
  "genesis":func(a *checkpointGenesisArchive){a.GenesisRoot=strings.Repeat("0",64)},
  "head":func(a *checkpointGenesisArchive){a.HeadSHA256=a.Records[0].RecordSHA256},
  "missing first":func(a *checkpointGenesisArchive){a.Records=a.Records[1:]},
  "duplicate":func(a *checkpointGenesisArchive){a.Records=append(a.Records,a.Records[1])},
  "order":func(a *checkpointGenesisArchive){a.Records[0],a.Records[1]=a.Records[1],a.Records[0]},
  "forged predecessor":func(a *checkpointGenesisArchive){a.Records[1].PreviousRecordSHA256=strings.Repeat("a",64);a.Records[1].RecordSHA256=checkpointDigest(a.Records[1]);a.HeadSHA256=a.Records[1].RecordSHA256},
  "forged height":func(a *checkpointGenesisArchive){a.Records[1].IncludedHeight=401;a.Records[1].RecordSHA256=checkpointDigest(a.Records[1]);a.HeadSHA256=a.Records[1].RecordSHA256},
  "forged authority":func(a *checkpointGenesisArchive){a.Records[1].Authority="other";a.Records[1].RecordSHA256=checkpointDigest(a.Records[1]);a.HeadSHA256=a.Records[1].RecordSHA256},
  "legacy":func(a *checkpointGenesisArchive){a.LegacyProto=[]byte{255}},
 }{
  t.Run(name,func(t *testing.T){
   var a checkpointGenesisArchive;require.NoError(t,json.Unmarshal(raw,&a))
   change(&a);bad,err:=json.Marshal(a);require.NoError(t,err)
   require.ErrorIs(t,k.InitCheckpointGenesis(ctx,bad,checkpointGenesisPin(bad)),types.ErrInvalidGenesis)
   _,err=k.Checkpoint(ctx,100);require.Error(t,err)
   _,err=k.KnowledgeReceipt(ctx,1);require.Error(t,err)
  })
 }
 outer,_:=ctx.CacheContext()
 require.NoError(t,k.InitCheckpointGenesis(outer,raw,pin))
 _,err:=k.Checkpoint(ctx,100);require.Error(t,err)
 require.NoError(t,k.InitCheckpointGenesis(ctx,raw,pin))
}

func TestCheckpointArchiveEmptyAndCorruptHead(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("checkpoint-study").WithBlockHeight(400)
 raw,pin,err:=k.ExportCheckpointGenesis(ctx);require.NoError(t,err)
 target,dst,_,_:=knowledgeFixture(t)
 require.NoError(t,target.InitCheckpointGenesis(dst.WithChainID(ctx.ChainID()).WithBlockHeight(400),raw,pin))
 index,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 a,err:=k.submitCheckpoint(ctx.WithBlockHeight(101),actor,100,"",index,proof);require.NoError(t,err)
 index,proof=checkpointProof(t,ctx.ChainID(),checkpointGenesis,300)
 _,err=k.submitCheckpoint(ctx,actor,300,a.RecordSHA256,index,proof);require.NoError(t,err)
 var pointer [8]byte;binary.BigEndian.PutUint64(pointer[:],100)
 require.NoError(t,k.checkpoints.Set(ctx,0,pointer[:]))
 _,_,err=k.ExportCheckpointGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 require.NoError(t,k.checkpoints.Remove(ctx,0))
 _,_,err=k.ExportCheckpointGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
}
