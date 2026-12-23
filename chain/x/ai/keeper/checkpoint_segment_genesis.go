//go:build ai_knowledge_tx

package keeper

// Offline recovery candidate only. No AppModule hook, live migration,
// pruning or message route. A cached import is atomic but not constant-memory.
import (
 "bytes"
 "encoding/binary"
 "encoding/json"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/cosmos/gogoproto/proto"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

const segmentedGenesisSchema = "inpinity.ai.segmented-genesis.candidate.v1"
const maxSegmentedGenesisBytes = 104*1024*1024

type segmentedGenesis struct {
 Schema string
 Manifest json.RawMessage
 ManifestSHA256 string
 LegacyProto []byte
}

func segmentedGenesisPin(raw []byte)string{
 return commitment.PrivateGenomeHash(segmentedGenesisSchema,raw)
}

// ExportSegmentedKnowledgeGenesis binds the legacy registry to the existing
// manifest without changing the historical transport or record digests.
// The caller must supply a stable, committed read context and durable sink.
func(k Keeper) ExportSegmentedKnowledgeGenesis(ctx sdk.Context,rows int,emit func(string,[]byte)error)([]byte,string,error){
 fail:=func(err error)([]byte,string,error){return nil,"",err}
 legacy,err:=k.exportLegacyKnowledgeGenesis(ctx);if err!=nil{return fail(err)}
 legacyRaw,err:=proto.Marshal(legacy);if err!=nil{return fail(err)}
 if len(legacyRaw)==0||len(legacyRaw)>maxCheckpointGenesisBytes{return fail(badGenesis("legacy registry byte budget"))}
 manifest,pin,err:=k.ExportCheckpointSegments(ctx,rows,emit);if err!=nil{return fail(err)}
 raw,err:=json.Marshal(segmentedGenesis{segmentedGenesisSchema,manifest,pin,legacyRaw})
 if err!=nil{return fail(err)}
 if len(raw)>maxSegmentedGenesisBytes{return fail(badGenesis("segmented genesis envelope budget"))}
 return raw,segmentedGenesisPin(raw),nil
}

func(k Keeper) decodeSegmentedGenesis(ctx sdk.Context,raw []byte,expected string)(segmentedGenesis,SegmentManifest,*types.KnowledgeGenesis,error){
 var a segmentedGenesis
 var m SegmentManifest
 fail:=func(e error)(segmentedGenesis,SegmentManifest,*types.KnowledgeGenesis,error){return a,m,nil,e}
 if len(raw)==0||len(raw)>maxSegmentedGenesisBytes||!checkpointHash(expected)||segmentedGenesisPin(raw)!=expected{
  return fail(badGenesis("external segmented genesis pin"))
 }
 if err:=canonicalDecode(raw,maxSegmentedGenesisBytes,&a);err!=nil{return fail(err)}
 if a.Schema!=segmentedGenesisSchema||len(a.LegacyProto)==0||len(a.LegacyProto)>maxCheckpointGenesisBytes{
  return fail(badGenesis("segmented genesis profile"))
 }
 var err error
 m,err=k.readSegmentManifest(a.Manifest,a.ManifestSHA256);if err!=nil{return fail(err)}
 if ctx.BlockHeight()<0||ctx.ChainID()!=m.ChainID||uint64(ctx.BlockHeight())<m.ExportHeight{
  return fail(badGenesis("segmented genesis target context"))
 }
 var legacy types.KnowledgeGenesis
 if err=proto.Unmarshal(a.LegacyProto,&legacy);err!=nil{return fail(badGenesis("legacy protobuf"))}
 if err=k.ValidateKnowledgeGenesis(ctx.WithBlockHeight(int64(m.ExportHeight)),&legacy);err!=nil{return fail(err)}
 return a,m,&legacy,nil
}

// InitSegmentedKnowledgeGenesis imports exact records into an empty candidate
// keeper. Each segment is fetched once and validated before writing to the
// child cache; the parent is not changed on a late missing/corrupt segment.
// The cache scales with restored state, even though transport reads are bounded.
// An externally authenticated export pin is required; this is not a state proof.
func(k Keeper) InitSegmentedKnowledgeGenesis(ctx sdk.Context,raw []byte,expected string,fetch func(string)([]byte,error))error{
 if fetch==nil{return badGenesis("missing segment reader")}
 _,m,legacy,err:=k.decodeSegmentedGenesis(ctx,raw,expected);if err!=nil{return err}
 cache,write:=ctx.CacheContext()
 if err=k.InitKnowledgeGenesis(cache,legacy);err!=nil{return err}
 for _,kind:=range []string{"public","private"}{
  entries:=m.Public;target:=k.checkpoints
  if kind=="private"{entries=m.Private;target=k.privateGenomes}
  for i,d:=range entries{
   b,e:=fetch(d.SHA256);if e!=nil{return e}
   if e=k.verifySegment(m,kind,i,b);e!=nil{return e}
   var s checkpointSegment
   if e=json.Unmarshal(b,&s);e!=nil{return e}
   for _,record:=range s.Records{
    var key struct{WindowEnd uint64}
    if e=json.Unmarshal(record,&key);e!=nil{return e}
    if e=target.Set(cache,key.WindowEnd,[]byte(record));e!=nil{return e}
   }
  }
  if len(entries)>0{
   var pointer [8]byte
   binary.BigEndian.PutUint64(pointer[:],entries[len(entries)-1].Last.Window)
   if err=target.Set(cache,0,pointer[:]);err!=nil{return err}
  }
 }
 // Re-export with the original height and segment size. The complete
 // envelope must be byte-identical; no second fetch from the source.
 rebuilt,pin,err:=k.ExportSegmentedKnowledgeGenesis(cache.WithBlockHeight(int64(m.ExportHeight)),m.SegmentRows,func(string,[]byte)error{return nil})
 if err!=nil{return err}
 if pin!=expected||!bytes.Equal(raw,rebuilt){return badGenesis("restored segmented genesis differs")}
 // The nested manifest was checked and re-derived, never adopted blindly.
 write()
 return nil
}
