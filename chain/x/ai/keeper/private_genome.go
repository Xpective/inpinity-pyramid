package keeper

// Isolated candidate: opaque private Genome commitments only.
// No public message service, automatic scheduler, or production admission.
import (
 "bytes"
 "context"
 "encoding/binary"
 "encoding/json"
 "regexp"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
)

const privateGenomeSchema = "inpinity.ai.private-genome.record.candidate.v1"
var privateChainID = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$")

type PrivateGenomeRecord struct {
 Schema string
 ChainID string
 GenesisRoot string
 Authority string
 WindowEnd uint64
 IncludedHeight uint64
 CommitmentSHA256 string
 PreviousWindow uint64
 PreviousRecordSHA256 string
 MissingWindows uint64
 RecordSHA256 string
}

func privateGenomeDigest(r PrivateGenomeRecord) string {
 r.RecordSHA256=""
 raw,_:=json.Marshal(r)
 return commitment.PrivateGenomeHash(privateGenomeSchema,raw)
}

func (k Keeper) validatePrivateGenome(r PrivateGenomeRecord, window uint64) error {
 if window==0 || window%100!=0 || r.WindowEnd!=window ||
  r.Schema!=privateGenomeSchema || !privateChainID.MatchString(r.ChainID) ||
  r.GenesisRoot!=checkpointGenesis || r.IncludedHeight<=window ||
  r.IncludedHeight>uint64(1<<63-1) || r.IncludedHeight-window>100 ||
  r.PreviousWindow>=window || r.PreviousWindow%100!=0 ||
  r.MissingWindows!=(window-r.PreviousWindow)/100-1 ||
  (r.PreviousWindow==0 && r.PreviousRecordSHA256!="") ||
  (r.PreviousWindow!=0 && !checkpointHash(r.PreviousRecordSHA256)) ||
  !checkpointHash(r.CommitmentSHA256) || r.RecordSHA256!=privateGenomeDigest(r) {
  return types.ErrInvalidInput
 }
 actor,err:=k.checkAuthority(r.Authority)
 if err!=nil || actor!=r.Authority {return types.ErrInvalidInput}
 return nil
}

func (k Keeper) PrivateGenome(ctx context.Context,window uint64)(PrivateGenomeRecord,error){
 var r PrivateGenomeRecord
 if window==0||window%100!=0{return r,types.ErrInvalidInput}
 raw,err:=k.privateGenomes.Get(ctx,window);if err!=nil{return r,err}
 if len(raw)>2048||json.Unmarshal(raw,&r)!=nil{return PrivateGenomeRecord{},types.ErrInvalidInput}
 canonical,err:=json.Marshal(r)
 if err!=nil||!bytes.Equal(raw,canonical)||k.validatePrivateGenome(r,window)!=nil{
  return PrivateGenomeRecord{},types.ErrInvalidInput
 }
 return r,nil
}

func (k Keeper) privateGenomeHead(ctx context.Context)(PrivateGenomeRecord,error){
 exists,err:=k.privateGenomes.Has(ctx,0);if err!=nil{return PrivateGenomeRecord{},err}
 if !exists{
  populated:=false
  if err=k.privateGenomes.Walk(ctx,nil,func(_ uint64,_ []byte)(bool,error){populated=true;return true,nil});err!=nil{return PrivateGenomeRecord{},err}
  if populated{return PrivateGenomeRecord{},types.ErrInvalidInput}
  return PrivateGenomeRecord{},nil
 }
 raw,err:=k.privateGenomes.Get(ctx,0);if err!=nil{return PrivateGenomeRecord{},err}
 if len(raw)!=8||binary.BigEndian.Uint64(raw)==0{return PrivateGenomeRecord{},types.ErrInvalidInput}
 return k.PrivateGenome(ctx,binary.BigEndian.Uint64(raw))
}

// submitPrivateGenome compares the configured authority but does not
// authenticate a transaction signer. Keep private until SDK integration.
// Commitment is an opaque assertion, not a proof of learning or backup
// availability. No private opening, archive pin, URI or key is accepted.
func(k Keeper) submitPrivateGenome(ctx sdk.Context,signer string,window uint64,expectedPrevious,opaque string)(PrivateGenomeRecord,error){
 fail:=func(err error)(PrivateGenomeRecord,error){return PrivateGenomeRecord{},err}
 actor,err:=k.checkAuthority(signer);if err!=nil{return fail(err)}
 if ctx.BlockHeight()<=0||window==0||window%100!=0||
  window>=uint64(ctx.BlockHeight())||uint64(ctx.BlockHeight())-window>100||
  !privateChainID.MatchString(ctx.ChainID())||!checkpointHash(opaque)||
  (expectedPrevious!=""&&!checkpointHash(expectedPrevious)){
  return fail(types.ErrInvalidInput)
 }
 cache,write:=ctx.CacheContext()
 head,err:=k.privateGenomeHead(cache);if err!=nil{return fail(err)}
 if head.RecordSHA256!=expectedPrevious||head.WindowEnd>=window||
  head.IncludedHeight>=uint64(ctx.BlockHeight()){return fail(types.ErrVersionConflict)}
 if head.WindowEnd!=0&&head.ChainID!=ctx.ChainID(){return fail(types.ErrInvalidInput)}
 exists,err:=k.privateGenomes.Has(cache,window);if err!=nil{return fail(err)}
 if exists{return fail(types.ErrDuplicate)}
 r:=PrivateGenomeRecord{Schema:privateGenomeSchema,ChainID:ctx.ChainID(),GenesisRoot:checkpointGenesis,
  Authority:actor,WindowEnd:window,IncludedHeight:uint64(ctx.BlockHeight()),CommitmentSHA256:opaque,
  PreviousWindow:head.WindowEnd,PreviousRecordSHA256:head.RecordSHA256,MissingWindows:(window-head.WindowEnd)/100-1}
 r.RecordSHA256=privateGenomeDigest(r)
 raw,err:=json.Marshal(r);if err!=nil{return fail(err)}
 if err=k.privateGenomes.Set(cache,window,raw);err!=nil{return fail(err)}
 var pointer [8]byte;binary.BigEndian.PutUint64(pointer[:],window)
 if err=k.privateGenomes.Set(cache,0,pointer[:]);err!=nil{return fail(err)}
 // Deliberately no private metadata or event payload in this candidate.
 write()
 return r,nil
}

// Old export codecs must refuse to silently omit the new namespace.
func(k Keeper) rejectPrivateGenomeExport(ctx context.Context)error{
 return k.privateGenomes.Walk(ctx,nil,func(_ uint64,_ []byte)(bool,error){
  return true,types.ErrInvalidGenesis
 })
}
