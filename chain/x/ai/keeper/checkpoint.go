package keeper

// Isolated candidate only: no message service, scheduler or production wiring.
import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "strconv"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

const checkpointSchema = "inpinity.ai.knowledge-checkpoint.candidate.v1"

// Existing committed Pyramid genesis slot root; not an app-state proof.
const checkpointGenesis = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"

type KnowledgeCheckpoint struct {
 Schema string
 ChainID string
 GenesisRoot string
 WindowEnd uint64
 IncludedHeight uint64
 Authority string
 IndexSHA256 string
 PassportSHA256 string
 ContentSHA256 string
 PageSHA256 string
 TailPageSHA256 string
 PreviousWindow uint64
 PreviousRecordSHA256 string
 MissingWindows uint64
 RecordSHA256 string
}

func checkpointHash(s string)bool{
 b,err:=hex.DecodeString(s)
 return err==nil&&len(b)==32&&hex.EncodeToString(b)==s
}

func checkpointDigest(r KnowledgeCheckpoint)string{
 r.RecordSHA256=""
 raw,_:=json.Marshal(r)
 h:=sha256.Sum256(append([]byte(checkpointSchema+"\x00"),raw...))
 return hex.EncodeToString(h[:])
}

func (k Keeper) Checkpoint(ctx context.Context,window uint64)(KnowledgeCheckpoint,error){
 var r KnowledgeCheckpoint
 if window==0||window%100!=0{return r,types.ErrInvalidInput}
 raw,err:=k.checkpoints.Get(ctx,window)
 if err!=nil{return r,err}
 if len(raw)>4096||json.Unmarshal(raw,&r)!=nil{return KnowledgeCheckpoint{},types.ErrInvalidInput}
 canonical,err:=json.Marshal(r)
 if err!=nil||!bytes.Equal(raw,canonical)||k.validateCheckpointRecord(r,window)!=nil{
  return KnowledgeCheckpoint{},types.ErrInvalidInput
 }
 return r,nil
}

func (k Keeper) validateCheckpointRecord(r KnowledgeCheckpoint,window uint64)error{
 if window==0||window%100!=0||r.Schema!=checkpointSchema||r.WindowEnd!=window||
  r.GenesisRoot!=checkpointGenesis||r.IncludedHeight<=window||r.IncludedHeight>uint64(1<<63-1)||r.ChainID==""||len(r.ChainID)>96||
  r.PreviousWindow>=window||r.PreviousWindow%100!=0||
  r.MissingWindows!=(window-r.PreviousWindow)/100-1||
  (r.PreviousWindow==0&&r.PreviousRecordSHA256!="")||
  (r.PreviousWindow!=0&&!checkpointHash(r.PreviousRecordSHA256))||
  r.RecordSHA256!=checkpointDigest(r){
  return types.ErrInvalidInput
 }
 for _,h:=range []string{r.IndexSHA256,r.PassportSHA256,r.ContentSHA256,r.PageSHA256,r.TailPageSHA256}{
  if !checkpointHash(h){return types.ErrInvalidInput}
 }
 actor,err:=k.checkAuthority(r.Authority)
 if err!=nil||actor!=r.Authority{return types.ErrInvalidInput}
 return nil
}

// checkpointHead uses reserved window 0 only for the head pointer.
func(k Keeper) checkpointHead(ctx context.Context)(KnowledgeCheckpoint,error){
 exists,err:=k.checkpoints.Has(ctx,0)
 if err!=nil{return KnowledgeCheckpoint{},err}
 if !exists{
  // Reject orphaned records rather than silently start a new lineage.
  populated:=false
  if err=k.checkpoints.Walk(ctx,nil,func(_ uint64,_ []byte)(bool,error){populated=true;return true,nil});err!=nil{return KnowledgeCheckpoint{},err}
  if populated{return KnowledgeCheckpoint{},types.ErrInvalidInput}
  return KnowledgeCheckpoint{},nil
 }
 raw,err:=k.checkpoints.Get(ctx,0)
 if err!=nil{return KnowledgeCheckpoint{},err}
 if len(raw)!=8||binary.BigEndian.Uint64(raw)==0{return KnowledgeCheckpoint{},types.ErrInvalidInput}
 return k.Checkpoint(ctx,binary.BigEndian.Uint64(raw))
}

// submitCheckpoint is private. Authority comparison is not transaction
// authentication. A future SDK message handler must authenticate the signer.
// A supplied index pin is an authority-approved assertion; membership
// does not prove semantic replay, storage availability or historical truth.
func(k Keeper) submitCheckpoint(ctx sdk.Context,signer string,window uint64,expectedPrevious,index string,proof []byte)(KnowledgeCheckpoint,error){
 fail:=func(err error)(KnowledgeCheckpoint,error){return KnowledgeCheckpoint{},err}
 actor,err:=k.checkAuthority(signer);if err!=nil{return fail(err)}
 if ctx.BlockHeight()<=0||window==0||window%100!=0||window>=uint64(ctx.BlockHeight())||
  len(proof)==0||len(proof)>65536||!checkpointHash(index)||ctx.ChainID()==""{
  return fail(types.ErrInvalidInput)
 }
 cache,write:=ctx.CacheContext()
 head,err:=k.checkpointHead(cache);if err!=nil{return fail(err)}
 if head.RecordSHA256!=expectedPrevious{return fail(types.ErrVersionConflict)}
 if head.WindowEnd>=window||head.IncludedHeight>uint64(ctx.BlockHeight()){
  return fail(types.ErrVersionConflict)
 }
 if head.WindowEnd!=0&&head.ChainID!=ctx.ChainID(){return fail(types.ErrInvalidInput)}
 exists,err:=k.checkpoints.Has(cache,window);if err!=nil{return fail(err)}
 if exists{return fail(types.ErrDuplicate)}
 witness,err:=commitment.VerifyStudyIndexProof(bytes.NewReader(proof),index,strconv.FormatUint(window,10))
 if err!=nil{return fail(types.ErrInvalidInput)}
 var profile struct{
  Manifest struct{
   Chain string `json:"chain_id"`
   Genesis string `json:"genesis_root"`
  } `json:"manifest"`
 }
 if json.Unmarshal(proof,&profile)!=nil||profile.Manifest.Chain!=ctx.ChainID()||profile.Manifest.Genesis!=checkpointGenesis{
  return fail(types.ErrInvalidInput)
 }
 r:=KnowledgeCheckpoint{Schema:checkpointSchema,ChainID:ctx.ChainID(),GenesisRoot:checkpointGenesis,
  WindowEnd:window,IncludedHeight:uint64(ctx.BlockHeight()),Authority:actor,IndexSHA256:index,
  PassportSHA256:witness["passport_sha256"].(string),ContentSHA256:witness["content_sha256"].(string),
  PageSHA256:witness["page_sha256"].(string),TailPageSHA256:witness["tail_page_sha256"].(string),
  PreviousWindow:head.WindowEnd,PreviousRecordSHA256:head.RecordSHA256,MissingWindows:(window-head.WindowEnd)/100-1}
 r.RecordSHA256=checkpointDigest(r)
 raw,err:=json.Marshal(r);if err!=nil{return fail(err)}
 if err=k.checkpoints.Set(cache,window,raw);err!=nil{return fail(err)}
 var pointer [8]byte
 binary.BigEndian.PutUint64(pointer[:],window)
 if err=k.checkpoints.Set(cache,0,pointer[:]);err!=nil{return fail(err)}
 cache.EventManager().EmitEvent(sdk.NewEvent("ai_knowledge_checkpoint_candidate",
  sdk.NewAttribute("window_end",strconv.FormatUint(window,10)),
  sdk.NewAttribute("record_sha256",r.RecordSHA256)))
 write()
 return r,nil
}
