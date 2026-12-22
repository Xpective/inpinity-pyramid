//go:build ai_knowledge_tx

package keeper

// Complete isolated candidate archive; not registered with AppModule.
// Preserve the exact existing checkpoint archive as a nested projection.
import (
 "bytes"
 "encoding/binary"
 "encoding/json"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
)

const privateGenesisSchema="inpinity.ai.private-genome-genesis.candidate.v1"
const maxPrivateGenesisBytes=128*1024*1024
const maxPrivateGenesisRows=100000

type privateGenesisArchive struct{
 Schema string
 ChainID string
 GenesisRoot string
 Authority string
 ExportHeight uint64
 PublicArchive json.RawMessage
 PublicArchiveSHA256 string
 Records []PrivateGenomeRecord
 HeadSHA256 string
}

func privateGenesisPin(raw []byte)string{
 return commitment.PrivateGenomeHash(privateGenesisSchema,raw)
}

func(k Keeper) validatePrivateGenesis(ctx sdk.Context,a privateGenesisArchive)error{
 actor,err:=k.checkAuthority(a.Authority)
 if err!=nil||actor!=a.Authority||ctx.BlockHeight()<0||a.Schema!=privateGenesisSchema||
  !privateChainID.MatchString(a.ChainID)||a.ChainID!=ctx.ChainID()||
  a.GenesisRoot!=checkpointGenesis||a.ExportHeight>uint64(ctx.BlockHeight())||
  a.Records==nil||len(a.Records)>maxPrivateGenesisRows||
  len(a.PublicArchive)==0||len(a.PublicArchive)>maxCheckpointGenesisBytes||
  !checkpointHash(a.PublicArchiveSHA256)||checkpointGenesisPin(a.PublicArchive)!=a.PublicArchiveSHA256{
  return badGenesis("private genome archive envelope")
 }
 var public checkpointGenesisArchive
 if json.Unmarshal(a.PublicArchive,&public)!=nil||public.ExportHeight!=a.ExportHeight{
  return badGenesis("nested checkpoint archive height")
 }
 canonical,err:=json.Marshal(public)
 if err!=nil||!bytes.Equal(canonical,a.PublicArchive){return badGenesis("nested archive encoding")}
 if _,err=k.validateCheckpointGenesis(ctx,public);err!=nil{return err}
 var previous PrivateGenomeRecord
 for _,r:=range a.Records{
  if k.validatePrivateGenome(r,r.WindowEnd)!=nil||r.ChainID!=a.ChainID||
   r.IncludedHeight>a.ExportHeight||r.IncludedHeight<=previous.IncludedHeight||
   r.WindowEnd<=previous.WindowEnd||r.PreviousWindow!=previous.WindowEnd||
   r.PreviousRecordSHA256!=previous.RecordSHA256{
   return badGenesis("private genome record lineage")
  }
  previous=r
 }
 if a.HeadSHA256!=previous.RecordSHA256{return badGenesis("private archive head")}
 return nil
}

// ExportPrivateGenomeGenesis is a versioned projection of all existing
// AI keeper maps. Never use as an independently authenticated state proof.
func(k Keeper) ExportPrivateGenomeGenesis(ctx sdk.Context)([]byte,string,error){
 fail:=func(err error)([]byte,string,error){return nil,"",err}
 if ctx.BlockHeight()<0{return fail(badGenesis("negative export height"))}
 actor,err:=k.addressCodec.BytesToString(k.authority);if err!=nil{return fail(err)}
 public,pin,err:=k.exportCheckpointGenesis(ctx);if err!=nil{return fail(err)}
 a:=privateGenesisArchive{Schema:privateGenesisSchema,ChainID:ctx.ChainID(),
  GenesisRoot:checkpointGenesis,Authority:actor,ExportHeight:uint64(ctx.BlockHeight()),
  PublicArchive:public,PublicArchiveSHA256:pin,Records:[]PrivateGenomeRecord{}}
 size:=len(public)
 var pointer uint64
 err=k.privateGenomes.Walk(ctx,nil,func(window uint64,raw []byte)(bool,error){
  if window==0{
   if len(raw)!=8||binary.BigEndian.Uint64(raw)==0{return true,badGenesis("invalid private head pointer")}
   pointer=binary.BigEndian.Uint64(raw);return false,nil
  }
  if len(a.Records)>=maxPrivateGenesisRows||len(raw)>maxPrivateGenesisBytes-size{
   return true,badGenesis("private archive budget")
  }
  r,e:=k.PrivateGenome(ctx,window);if e!=nil{return true,e}
  size+=len(raw);a.Records=append(a.Records,r)
  return false,nil
 })
 if err!=nil{return fail(err)}
 if len(a.Records)>0{
  last:=a.Records[len(a.Records)-1]
  if pointer!=last.WindowEnd{return fail(badGenesis("private head does not select final record"))}
  a.HeadSHA256=last.RecordSHA256
 }else if pointer!=0{return fail(badGenesis("orphaned private head"))}
 if err=k.validatePrivateGenesis(ctx,a);err!=nil{return fail(err)}
 raw,err:=json.Marshal(a);if err!=nil{return fail(err)}
 if len(raw)>maxPrivateGenesisBytes{return fail(badGenesis("private archive byte budget"))}
 return raw,privateGenesisPin(raw),nil
}

// InitPrivateGenomeGenesis preserves original heights, opaque commitments
// and both lineages. Nested import requires an empty keeper. Nothing is
// written to the parent cache until exact complete re-export succeeds.
func(k Keeper) InitPrivateGenomeGenesis(ctx sdk.Context,raw []byte,expected string)error{
 if len(raw)==0||len(raw)>maxPrivateGenesisBytes||!checkpointHash(expected)||
  privateGenesisPin(raw)!=expected{return badGenesis("external private archive pin")}
 var a privateGenesisArchive
 if json.Unmarshal(raw,&a)!=nil{return badGenesis("private archive encoding")}
 canonical,err:=json.Marshal(a)
 if err!=nil||!bytes.Equal(raw,canonical){return badGenesis("noncanonical private archive")}
 if err=k.validatePrivateGenesis(ctx,a);err!=nil{return err}
 cache,write:=ctx.CacheContext()
 if err=k.InitCheckpointGenesis(cache,a.PublicArchive,a.PublicArchiveSHA256);err!=nil{return err}
 for _,r:=range a.Records{
  value,e:=json.Marshal(r);if e!=nil{return e}
  if e=k.privateGenomes.Set(cache,r.WindowEnd,value);e!=nil{return e}
 }
 if len(a.Records)>0{
  var pointer [8]byte;binary.BigEndian.PutUint64(pointer[:],a.Records[len(a.Records)-1].WindowEnd)
  if err=k.privateGenomes.Set(cache,0,pointer[:]);err!=nil{return err}
 }
 rebuilt,pin,err:=k.ExportPrivateGenomeGenesis(cache.WithBlockHeight(int64(a.ExportHeight)))
 if err!=nil{return err}
 if pin!=expected||!bytes.Equal(raw,rebuilt){return badGenesis("restored private archive differs")}
 write()
 return nil
}
