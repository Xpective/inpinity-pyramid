//go:build ai_knowledge_tx

package keeper

// Separate versioned candidate codec. The old AppModule genesis hook remains
// fail-closed for checkpoint state until a future explicit app integration.
import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"

 "github.com/cosmos/gogoproto/proto"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

const checkpointGenesisSchema = "inpinity.ai.checkpoint-genesis.candidate.v1"
const maxCheckpointGenesisBytes = 64 * 1024 * 1024
const maxCheckpointGenesisRows = 100000

type checkpointGenesisArchive struct {
 Schema string
 ChainID string
 GenesisRoot string
 ExportHeight uint64
 LegacyProto []byte
 Records []KnowledgeCheckpoint
 HeadSHA256 string
}

func checkpointGenesisPin(raw []byte)string{
 sum:=sha256.Sum256(append([]byte(checkpointGenesisSchema+"\x00"),raw...))
 return fmtHash(sum[:])
}

func fmtHash(raw []byte)string{
 const digits="0123456789abcdef"
 out:=make([]byte,len(raw)*2)
 for i,b:=range raw{out[2*i]=digits[b>>4];out[2*i+1]=digits[b&15]}
 return string(out)
}

// Validate the complete lineage, not merely the last record. Import has
// no original witness bytes: it trusts an independently pinned state export,
// not a claim that arbitrary rehashed records were actually admitted.
func(k Keeper) validateCheckpointGenesis(ctx sdk.Context,a checkpointGenesisArchive)(*types.KnowledgeGenesis,error){
 if ctx.BlockHeight()<0||a.Schema!=checkpointGenesisSchema||a.ChainID==""||
  len(a.ChainID)>96||a.ChainID!=ctx.ChainID()||a.GenesisRoot!=checkpointGenesis||
  a.ExportHeight>uint64(ctx.BlockHeight())||len(a.Records)>maxCheckpointGenesisRows||
  a.Records==nil||len(a.LegacyProto)==0||len(a.LegacyProto)>maxCheckpointGenesisBytes{
  return nil,badGenesis("checkpoint archive envelope")
 }
 var legacy types.KnowledgeGenesis
 if err:=proto.Unmarshal(a.LegacyProto,&legacy);err!=nil{return nil,badGenesis("legacy protobuf")}
 if err:=k.ValidateKnowledgeGenesis(ctx.WithBlockHeight(int64(a.ExportHeight)),&legacy);err!=nil{return nil,err}
 var previous KnowledgeCheckpoint
 for _,r:=range a.Records{
  if k.validateCheckpointRecord(r,r.WindowEnd)!=nil||r.ChainID!=a.ChainID||
   r.IncludedHeight>a.ExportHeight||r.IncludedHeight<previous.IncludedHeight||
   r.PreviousWindow!=previous.WindowEnd||r.PreviousRecordSHA256!=previous.RecordSHA256||
   r.WindowEnd<=previous.WindowEnd{
   return nil,badGenesis("checkpoint record lineage")
  }
  previous=r
 }
 if a.HeadSHA256!=previous.RecordSHA256{return nil,badGenesis("checkpoint archive head")}
 return &legacy,nil
}

// ExportCheckpointGenesis returns exact versioned bytes and a detached
// expected pin. Retain the pin independently of the archive.
func(k Keeper) ExportCheckpointGenesis(ctx sdk.Context)([]byte,string,error){
 if err:=k.rejectPrivateGenomeExport(ctx);err!=nil{return nil,"",err}
 return k.exportCheckpointGenesis(ctx)
}

// Internal projection used by the complete private-genome codec only.
func(k Keeper) exportCheckpointGenesis(ctx sdk.Context)([]byte,string,error){
 if err:=k.rejectPolicyExport(ctx);err!=nil{return nil,"",err}
 return k.projectCheckpointGenesis(ctx)
}

func(k Keeper) projectCheckpointGenesis(ctx sdk.Context)([]byte,string,error){
 fail:=func(err error)([]byte,string,error){return nil,"",err}
 if ctx.BlockHeight()<0{return fail(badGenesis("negative export height"))}
 legacy,err:=k.projectLegacyKnowledgeGenesis(ctx);if err!=nil{return fail(err)}
 legacyRaw,err:=proto.Marshal(legacy);if err!=nil{return fail(err)}
 a:=checkpointGenesisArchive{Schema:checkpointGenesisSchema,ChainID:ctx.ChainID(),
  GenesisRoot:checkpointGenesis,ExportHeight:uint64(ctx.BlockHeight()),
  LegacyProto:legacyRaw,Records:[]KnowledgeCheckpoint{}}
 size:=len(legacyRaw)
 if size>maxCheckpointGenesisBytes{return fail(badGenesis("legacy bytes budget"))}
 var pointer uint64
 err=k.checkpoints.Walk(ctx,nil,func(window uint64,raw []byte)(bool,error){
  if window==0{
   if len(raw)!=8||binary.BigEndian.Uint64(raw)==0{return true,badGenesis("invalid checkpoint head pointer")}
   pointer=binary.BigEndian.Uint64(raw)
   return false,nil
  }
  if len(a.Records)>=maxCheckpointGenesisRows||len(raw)>maxCheckpointGenesisBytes-size{
   return true,badGenesis("checkpoint export budget")
  }
  r,e:=k.Checkpoint(ctx,window);if e!=nil{return true,e}
  size+=len(raw);a.Records=append(a.Records,r)
  return false,nil
 })
 if err!=nil{return fail(err)}
 if len(a.Records)>0{
  last:=a.Records[len(a.Records)-1]
  if pointer!=last.WindowEnd{return fail(badGenesis("head does not select final record"))}
  a.HeadSHA256=last.RecordSHA256
 }else if pointer!=0{return fail(badGenesis("orphaned checkpoint head"))}
 if _,err=k.validateCheckpointGenesis(ctx,a);err!=nil{return fail(err)}
 raw,err:=json.Marshal(a);if err!=nil{return fail(err)}
 if len(raw)>maxCheckpointGenesisBytes{return fail(badGenesis("checkpoint archive byte budget"))}
 return raw,checkpointGenesisPin(raw),nil
}

// InitCheckpointGenesis imports only into an empty keeper. The whole
// operation is cached; preserve original heights, do not replay events.
func(k Keeper) InitCheckpointGenesis(ctx sdk.Context,raw []byte,expected string)error{
 if len(raw)==0||len(raw)>maxCheckpointGenesisBytes||!checkpointHash(expected)||
  checkpointGenesisPin(raw)!=expected{return badGenesis("external checkpoint archive pin")}
 var a checkpointGenesisArchive
 if err:=json.Unmarshal(raw,&a);err!=nil{return badGenesis("checkpoint archive encoding")}
 canonical,err:=json.Marshal(a)
 if err!=nil||!bytes.Equal(raw,canonical){return badGenesis("noncanonical checkpoint archive")}
 legacy,err:=k.validateCheckpointGenesis(ctx,a);if err!=nil{return err}
 cache,write:=ctx.CacheContext()
 if err=k.InitKnowledgeGenesis(cache,legacy);err!=nil{return err}
 for _,r:=range a.Records{
  value,e:=json.Marshal(r);if e!=nil{return e}
  if e=k.checkpoints.Set(cache,r.WindowEnd,value);e!=nil{return e}
 }
 if len(a.Records)>0{
  var pointer [8]byte
  binary.BigEndian.PutUint64(pointer[:],a.Records[len(a.Records)-1].WindowEnd)
  if err=k.checkpoints.Set(cache,0,pointer[:]);err!=nil{return err}
 }
 // Ensure the export exactly reconstructs the original bytes at the
 // original export height, including legacy protobuf and record ordering.
 rebuilt,pin,err:=k.ExportCheckpointGenesis(cache.WithBlockHeight(int64(a.ExportHeight)))
 if err!=nil{return err}
 if pin!=expected||!bytes.Equal(rebuilt,raw){return badGenesis("restored archive differs")}
 write()
 return nil
}
