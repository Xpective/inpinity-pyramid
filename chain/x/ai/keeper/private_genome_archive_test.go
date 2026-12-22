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

func privateArchiveFixture(t *testing.T)([]byte,string){
 t.Helper()
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(101)
 require.NoError(t,k.InitKnowledgeGenesis(ctx,populatedGenesis(t)))
 index,proof:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,100)
 p,err:=k.submitCheckpoint(ctx,actor,100,"",index,proof);require.NoError(t,err)
 a,err:=k.submitPrivateGenome(ctx,actor,100,"",strings.Repeat("a",64));require.NoError(t,err)
 index,proof=checkpointProof(t,ctx.ChainID(),checkpointGenesis,200)
 _,err=k.submitCheckpoint(ctx.WithBlockHeight(205),actor,200,p.RecordSHA256,index,proof);require.NoError(t,err)
 // A different cadence for the public and private streams is allowed.
 _,err=k.submitPrivateGenome(ctx.WithBlockHeight(310),actor,300,a.RecordSHA256,strings.Repeat("b",64));require.NoError(t,err)
 raw,pin,err:=k.ExportPrivateGenomeGenesis(ctx.WithBlockHeight(400))
 require.NoError(t,err)
 return raw,pin
}

func TestPrivateGenomeArchiveRoundTrip(t *testing.T){
 raw,pin:=privateArchiveFixture(t)
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(400)
 require.NoError(t,k.InitPrivateGenomeGenesis(ctx,raw,pin))
 again,againPin,err:=k.ExportPrivateGenomeGenesis(ctx)
 require.NoError(t,err);require.Equal(t,raw,again);require.Equal(t,pin,againPin)
 var a privateGenesisArchive
 require.NoError(t,json.Unmarshal(raw,&a))
 public,publicPin,err:=k.exportCheckpointGenesis(ctx)
 require.NoError(t,err);require.Equal(t,[]byte(a.PublicArchive),public);require.Equal(t,a.PublicArchiveSHA256,publicPin)
 r,err:=k.PrivateGenome(ctx,100);require.NoError(t,err)
 s,err:=k.PrivateGenome(ctx,300);require.NoError(t,err)
 require.Equal(t,uint64(101),r.IncludedHeight)
 require.Equal(t,uint64(310),s.IncludedHeight)
 require.Equal(t,uint64(1),s.MissingWindows)
 require.Equal(t,r.RecordSHA256,s.PreviousRecordSHA256)
 require.ErrorIs(t,k.InitPrivateGenomeGenesis(ctx,raw,pin),types.ErrInvalidGenesis)
 _,_,err=k.ExportCheckpointGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 _,err=k.ExportKnowledgeGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 // Continue both restored histories and the original model version chain.
 p,err:=k.Checkpoint(ctx,200);require.NoError(t,err)
 i,w:=checkpointProof(t,ctx.ChainID(),checkpointGenesis,400)
 _,err=k.submitCheckpoint(ctx.WithBlockHeight(405),actor,400,p.RecordSHA256,i,w);require.NoError(t,err)
 n,err:=k.submitPrivateGenome(ctx.WithBlockHeight(405),actor,400,s.RecordSHA256,strings.Repeat("c",64))
 require.NoError(t,err);require.Equal(t,s.RecordSHA256,n.PreviousRecordSHA256)
 h:=make([]byte,32)
 v,err:=k.updateModelState(ctx.WithBlockHeight(405),&types.MsgUpdateModelState{
  Authority:actor,ModelId:"aa",ExpectedCurrentVersion:2,EventId:"after-private-restore",
  ArtifactSha256:h,ArtifactSizeBytes:3,ArtifactFormat:"onnx",NewStateRoot:h,
  DatasetCommitmentSha256:h,CurriculumSha256:h,ProvenanceSha256:h})
 require.NoError(t,err);require.Equal(t,uint64(3),v)
 next,nextPin,err:=k.ExportPrivateGenomeGenesis(ctx.WithBlockHeight(405));require.NoError(t,err)
 target,dst,_,_:=knowledgeFixture(t)
 require.NoError(t,target.InitPrivateGenomeGenesis(dst.WithChainID(ctx.ChainID()).WithBlockHeight(405),next,nextPin))
}

func TestPrivateGenomeArchiveRejectsTamperAndRollback(t *testing.T){
 raw,pin:=privateArchiveFixture(t)
 k,ctx,_,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(400)
 require.ErrorIs(t,k.InitPrivateGenomeGenesis(ctx,raw,strings.Repeat("0",64)),types.ErrInvalidGenesis)
 require.ErrorIs(t,k.InitPrivateGenomeGenesis(ctx.WithBlockHeight(399),raw,pin),types.ErrInvalidGenesis)
 require.ErrorIs(t,k.InitPrivateGenomeGenesis(ctx.WithChainID("other"),raw,pin),types.ErrInvalidGenesis)
 extra:=append(append([]byte(nil),raw...),'\n')
 require.ErrorIs(t,k.InitPrivateGenomeGenesis(ctx,extra,privateGenesisPin(extra)),types.ErrInvalidGenesis)
 for name,change:=range map[string]func(*privateGenesisArchive){
  "schema":func(a *privateGenesisArchive){a.Schema="other"},
  "genesis":func(a *privateGenesisArchive){a.GenesisRoot=strings.Repeat("0",64)},
  "authority":func(a *privateGenesisArchive){a.Authority="other"},
  "head":func(a *privateGenesisArchive){a.HeadSHA256=a.Records[0].RecordSHA256},
  "missing first":func(a *privateGenesisArchive){a.Records=a.Records[1:]},
  "duplicate":func(a *privateGenesisArchive){a.Records=append(a.Records,a.Records[1])},
  "order":func(a *privateGenesisArchive){a.Records[0],a.Records[1]=a.Records[1],a.Records[0]},
  "null":func(a *privateGenesisArchive){a.Records=nil},
  "gap":func(a *privateGenesisArchive){a.Records[1].MissingWindows++;a.Records[1].RecordSHA256=privateGenomeDigest(a.Records[1]);a.HeadSHA256=a.Records[1].RecordSHA256},
  "predecessor":func(a *privateGenesisArchive){a.Records[1].PreviousRecordSHA256=strings.Repeat("a",64);a.Records[1].RecordSHA256=privateGenomeDigest(a.Records[1]);a.HeadSHA256=a.Records[1].RecordSHA256},
  "late":func(a *privateGenesisArchive){a.Records[0].IncludedHeight=201;a.Records[0].RecordSHA256=privateGenomeDigest(a.Records[0]);a.Records[1].PreviousRecordSHA256=a.Records[0].RecordSHA256;a.Records[1].RecordSHA256=privateGenomeDigest(a.Records[1]);a.HeadSHA256=a.Records[1].RecordSHA256},
  "nested pin":func(a *privateGenesisArchive){a.PublicArchiveSHA256=strings.Repeat("a",64)},
  "nested height":func(a *privateGenesisArchive){var p checkpointGenesisArchive;require.NoError(t,json.Unmarshal(a.PublicArchive,&p));p.ExportHeight--;b,e:=json.Marshal(p);require.NoError(t,e);a.PublicArchive=b;a.PublicArchiveSHA256=checkpointGenesisPin(b)},
 }{
  t.Run(name,func(t *testing.T){
   var a privateGenesisArchive;require.NoError(t,json.Unmarshal(raw,&a))
   change(&a);bad,err:=json.Marshal(a);require.NoError(t,err)
   require.ErrorIs(t,k.InitPrivateGenomeGenesis(ctx,bad,privateGenesisPin(bad)),types.ErrInvalidGenesis)
   _,err=k.PrivateGenome(ctx,100);require.Error(t,err)
   _,err=k.Checkpoint(ctx,100);require.Error(t,err)
   _,err=k.KnowledgeReceipt(ctx,1);require.Error(t,err)
  })
 }
 outer,_:=ctx.CacheContext()
 require.NoError(t,k.InitPrivateGenomeGenesis(outer,raw,pin))
 _,err:=k.PrivateGenome(ctx,100);require.Error(t,err)
 require.NoError(t,k.InitPrivateGenomeGenesis(ctx,raw,pin))
}

func TestPrivateGenomeArchiveEmptyAndCorruptPointer(t *testing.T){
 k,ctx,actor,_:=knowledgeFixture(t)
 ctx=ctx.WithChainID("private-study").WithBlockHeight(400)
 raw,pin,err:=k.ExportPrivateGenomeGenesis(ctx);require.NoError(t,err)
 target,dst,_,_:=knowledgeFixture(t)
 require.NoError(t,target.InitPrivateGenomeGenesis(dst.WithChainID(ctx.ChainID()).WithBlockHeight(400),raw,pin))
 a,err:=k.submitPrivateGenome(ctx.WithBlockHeight(101),actor,100,"",strings.Repeat("a",64));require.NoError(t,err)
 _,err=k.submitPrivateGenome(ctx.WithBlockHeight(310),actor,300,a.RecordSHA256,strings.Repeat("b",64));require.NoError(t,err)
 var pointer [8]byte;binary.BigEndian.PutUint64(pointer[:],100)
 require.NoError(t,k.privateGenomes.Set(ctx,0,pointer[:]))
 _,_,err=k.ExportPrivateGenomeGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 require.NoError(t,k.privateGenomes.Remove(ctx,0))
 _,_,err=k.ExportPrivateGenomeGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
 require.NoError(t,k.privateGenomes.Set(ctx,0,[]byte{1}))
 _,_,err=k.ExportPrivateGenomeGenesis(ctx);require.ErrorIs(t,err,types.ErrInvalidGenesis)
}
