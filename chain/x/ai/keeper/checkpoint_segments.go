//go:build ai_knowledge_tx

package keeper

// Segmented read-only checkpoint transport. Not a complete SDK genesis,
// store migration, state proof, or a mechanism to prune original records.
import (
 "bytes"
 "encoding/binary"
 "encoding/json"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
)

const segmentSchema = "inpinity.ai.checkpoint-segment.candidate.v1"
const segmentManifestSchema = "inpinity.ai.checkpoint-segment-manifest.candidate.v1"
const MaxSegmentRows = 4096
const MaxSegments = 16384
const maxSegmentBytes = 20*1024*1024
const maxSegmentManifestBytes = 16*1024*1024

type SegmentCursor struct {
 Window uint64
 Height uint64
 RecordSHA256 string
}

type SegmentDescriptor struct {
 SHA256 string
 Count int
 FirstWindow uint64
 Before SegmentCursor
 Last SegmentCursor
}

type SegmentManifest struct {
 Schema string
 ChainID string
 GenesisRoot string
 Authority string
 ExportHeight uint64
 SegmentRows int
 Public []SegmentDescriptor
 Private []SegmentDescriptor
}

type checkpointSegment struct {
 Schema string
 Namespace string
 Index int
 Before SegmentCursor
 Records []json.RawMessage
}

// Both transport pins use new domains. Existing historical record digests
// and their canonical serialized bytes remain untouched.
func segmentPin(raw []byte)string{return commitment.PrivateGenomeHash(segmentSchema,raw)}
func manifestPin(raw []byte)string{return commitment.PrivateGenomeHash(segmentManifestSchema,raw)}

func canonicalDecode(raw []byte,limit int,target any)error{
 if len(raw)==0||len(raw)>limit||json.Unmarshal(raw,target)!=nil{return badGenesis("segment encoding or budget")}
 rebuilt,err:=json.Marshal(target)
 if err!=nil||!bytes.Equal(raw,rebuilt){return badGenesis("noncanonical segment encoding")}
 return nil
}

// Validate each exact record under the original fixed authority and the
// selected export context. A descriptor carries its predecessor cursor,
// so verifying a segment does not require loading its predecessor file.
func(k Keeper) segmentRecord(m SegmentManifest,kind string,raw []byte,prev SegmentCursor)(SegmentCursor,error){
 var next SegmentCursor
 var chain string
 var previousWindow uint64
 var previousHash string
 switch kind{
 case "public":
  var r KnowledgeCheckpoint
  if canonicalDecode(raw,4096,&r)!=nil||k.validateCheckpointRecord(r,r.WindowEnd)!=nil{return next,badGenesis("invalid public segment record")}
  next=SegmentCursor{r.WindowEnd,r.IncludedHeight,r.RecordSHA256}
  chain,previousWindow,previousHash=r.ChainID,r.PreviousWindow,r.PreviousRecordSHA256
 case "private":
  var r PrivateGenomeRecord
  if canonicalDecode(raw,2048,&r)!=nil||k.validatePrivateGenome(r,r.WindowEnd)!=nil{return next,badGenesis("invalid private segment record")}
  next=SegmentCursor{r.WindowEnd,r.IncludedHeight,r.RecordSHA256}
  chain,previousWindow,previousHash=r.ChainID,r.PreviousWindow,r.PreviousRecordSHA256
 default:return next,badGenesis("unknown segment namespace")
 }
 if chain!=m.ChainID||next.Window<=prev.Window||next.Height>m.ExportHeight||
  next.Height<prev.Height||(kind=="private"&&next.Height==prev.Height)||
  previousWindow!=prev.Window||previousHash!=prev.RecordSHA256{return SegmentCursor{},badGenesis("segment record continuity")}
 return next,nil
}

func validSegmentCursor(c SegmentCursor,height uint64)bool{
 return c.Window>0&&c.Window%100==0&&c.Height>c.Window&&c.Height<=height&&checkpointHash(c.RecordSHA256)
}

func(k Keeper) validateSegmentManifest(m SegmentManifest)error{
 actor,err:=k.checkAuthority(m.Authority)
 if err!=nil||actor!=m.Authority||m.Schema!=segmentManifestSchema||
  !privateChainID.MatchString(m.ChainID)||m.GenesisRoot!=checkpointGenesis||
  m.ExportHeight>uint64(1<<63-1)||m.SegmentRows<1||m.SegmentRows>MaxSegmentRows||
  m.Public==nil||m.Private==nil||len(m.Public)+len(m.Private)>MaxSegments{
  return badGenesis("segment manifest identity or budget")
 }
 seen:=make(map[string]bool)
 for _,kind:=range []string{"public","private"}{
  entries:=m.Public;if kind=="private"{entries=m.Private}
  prev:=SegmentCursor{}
  for i,d:=range entries{
   if !checkpointHash(d.SHA256)||seen[d.SHA256]||d.Before!=prev||
    d.Count<1||d.Count>m.SegmentRows||(i<len(entries)-1&&d.Count!=m.SegmentRows)||
    d.FirstWindow<=prev.Window||d.FirstWindow%100!=0||
    !validSegmentCursor(d.Last,m.ExportHeight)||d.Last.Window<d.FirstWindow||
    (d.Last.Window-d.FirstWindow)/100+1<uint64(d.Count)||
    (d.Count==1&&d.Last.Window!=d.FirstWindow)||(d.Count>1&&d.Last.Window==d.FirstWindow)||
    d.Last.Height<prev.Height||(kind=="private"&&d.Last.Height==prev.Height){
    return badGenesis("segment descriptor continuity")
   }
   seen[d.SHA256]=true;prev=d.Last
  }
 }
 return nil
}

func(k Keeper) readSegmentManifest(raw []byte,expected string)(SegmentManifest,error){
 var m SegmentManifest
 if !checkpointHash(expected)||len(raw)>maxSegmentManifestBytes||manifestPin(raw)!=expected{return m,badGenesis("external manifest pin")}
 if err:=canonicalDecode(raw,maxSegmentManifestBytes,&m);err!=nil{return m,err}
 return m,k.validateSegmentManifest(m)
}

func(k Keeper) verifySegment(m SegmentManifest,kind string,index int,raw []byte)error{
 entries:=m.Public
 if kind=="private"{entries=m.Private}else if kind!="public"{return badGenesis("segment namespace")}
 if index<0||index>=len(entries){return badGenesis("segment index")}
 d:=entries[index]
 if len(raw)>maxSegmentBytes||segmentPin(raw)!=d.SHA256{return badGenesis("segment pin")}
 var s checkpointSegment
 if err:=canonicalDecode(raw,maxSegmentBytes,&s);err!=nil{return err}
 if s.Schema!=segmentSchema||s.Namespace!=kind||s.Index!=index||s.Before!=d.Before||
  len(s.Records)!=d.Count{return badGenesis("segment descriptor mismatch")}
 prev:=s.Before
 for i,r:=range s.Records{
  next,err:=k.segmentRecord(m,kind,r,prev);if err!=nil{return err}
  if i==0&&next.Window!=d.FirstWindow{return badGenesis("first window mismatch")}
  prev=next
 }
 if prev!=d.Last{return badGenesis("last cursor mismatch")}
 return nil
}

// VerifyCheckpointSegment validates one selected segment against an
// independently retained manifest pin. It does not assert availability
// or semantic validation of other segment files, or chain membership.
func(k Keeper) VerifyCheckpointSegment(manifest []byte,expected,kind string,index int,raw []byte)error{
 m,err:=k.readSegmentManifest(manifest,expected);if err!=nil{return err}
 return k.verifySegment(m,kind,index,raw)
}

// VerifyCheckpointSegments reads exactly one segment at a time. The
// callback must enforce its own bounded I/O before allocating bytes.
func(k Keeper) VerifyCheckpointSegments(manifest []byte,expected string,fetch func(string)([]byte,error))error{
 if fetch==nil{return badGenesis("missing segment reader")}
 m,err:=k.readSegmentManifest(manifest,expected);if err!=nil{return err}
 for _,kind:=range []string{"public","private"}{
  entries:=m.Public;if kind=="private"{entries=m.Private}
  for i,d:=range entries{
   raw,err:=fetch(d.SHA256);if err!=nil{return err}
   if err=k.verifySegment(m,kind,i,raw);err!=nil{return err}
  }
 }
 return nil
}

// ExportCheckpointSegments walks the two keeper maps directly. Only one
// segment plus the bounded descriptor manifest is retained in memory.
// Caller supplies a stable committed read context and a durable content-
// addressed sink. An error may leave orphan segments; only a successfully
// returned, independently retained manifest pin selects a complete export.
// Registry/model state is intentionally NOT included in this transport.
func(k Keeper) ExportCheckpointSegments(ctx sdk.Context,rows int,emit func(string,[]byte)error)([]byte,string,error){
 fail:=func(err error)([]byte,string,error){return nil,"",err}
 if ctx.BlockHeight()<0||rows<1||rows>MaxSegmentRows||emit==nil{return fail(badGenesis("segment export input"))}
 actor,err:=k.addressCodec.BytesToString(k.authority);if err!=nil{return fail(err)}
 m:=SegmentManifest{Schema:segmentManifestSchema,ChainID:ctx.ChainID(),GenesisRoot:checkpointGenesis,
  Authority:actor,ExportHeight:uint64(ctx.BlockHeight()),SegmentRows:rows,Public:[]SegmentDescriptor{},Private:[]SegmentDescriptor{}}
 if err=k.validateSegmentManifest(m);err!=nil{return fail(err)}
 for _,kind:=range []string{"public","private"}{
  entries:=&m.Public;walk:=k.checkpoints.Walk
  if kind=="private"{entries=&m.Private;walk=k.privateGenomes.Walk}
  prev:=SegmentCursor{};before:=prev
  records:=make([]json.RawMessage,0,rows)
  var pointer,first uint64
  flush:=func()error{
   if len(records)==0{return nil}
   if len(m.Public)+len(m.Private)>=MaxSegments{return badGenesis("segment manifest row budget")}
   s:=checkpointSegment{Schema:segmentSchema,Namespace:kind,Index:len(*entries),Before:before,Records:records}
   raw,e:=json.Marshal(s);if e!=nil{return e}
   if len(raw)>maxSegmentBytes{return badGenesis("segment byte budget")}
   d:=SegmentDescriptor{SHA256:segmentPin(raw),Count:len(records),FirstWindow:first,Before:before,Last:prev}
   if e=emit(d.SHA256,raw);e!=nil{return e}
   *entries=append(*entries,d)
   before=prev;records=make([]json.RawMessage,0,rows)
   return nil
  }
  err=walk(ctx,nil,func(window uint64,raw []byte)(bool,error){
   if window==0{
    if len(raw)!=8||binary.BigEndian.Uint64(raw)==0{return true,badGenesis("invalid segment head pointer")}
    pointer=binary.BigEndian.Uint64(raw);return false,nil
   }
   next,e:=k.segmentRecord(m,kind,raw,prev);if e!=nil{return true,e}
   if next.Window!=window{return true,badGenesis("segment store key mismatch")}
   if len(records)==0{first=window}
   records=append(records,append(json.RawMessage(nil),raw...))
   prev=next
   if len(records)==rows{if e=flush();e!=nil{return true,e}}
   return false,nil
  })
  if err!=nil{return fail(err)}
  if pointer!=prev.Window{return fail(badGenesis("segment head pointer mismatch"))}
  if err=flush();err!=nil{return fail(err)}
 }
 if err=k.validateSegmentManifest(m);err!=nil{return fail(err)}
 raw,err:=json.Marshal(m);if err!=nil{return fail(err)}
 if len(raw)>maxSegmentManifestBytes{return fail(badGenesis("manifest byte budget"))}
 return raw,manifestPin(raw),nil
}
