package keeper

// Persistent candidate, not an authenticated SDK route. Policy state is
// deliberately absent in the existing isolated network and regular app.
// A future adapter must derive the signer from authenticated SDK dispatch.
import (
 "bytes"
 "context"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "strconv"

 "cosmossdk.io/collections"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/authority"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

const policySchema = "inpinity.ai.admission-policy.candidate.v1"

type AdmissionPolicyReceipt struct {
 Schema string
 State authority.State
 PreviousSHA256 string
 SHA256 string
}

func policyDigest(r AdmissionPolicyReceipt) string {
 r.SHA256=""
 b,_:=json.Marshal(r)
 return commitment.PrivateGenomeHash(policySchema,b)
}

func(k Keeper) policyIdentity(ctx sdk.Context)authority.Identity{
 return authority.Identity{ChainID:ctx.ChainID(),GenesisRoot:checkpointGenesis,Principal:hex.EncodeToString(k.authority)}
}

// A missing head is only an unconfigured state if the whole namespace is
// empty. Existing codecs must fail closed rather than omit policy history.
func(k Keeper) policyPresent(ctx context.Context)(bool,error){
 found:=false
 err:=k.admissionPolicy.Walk(ctx,nil,func(_ uint64,_ []byte)(bool,error){found=true;return true,nil})
 return found,err
}

func(k Keeper) rejectPolicyExport(ctx context.Context)error{
 found,err:=k.policyPresent(ctx);if err!=nil{return err}
 if found{return fmt.Errorf("%w: admission policy requires a complete versioned codec",types.ErrInvalidGenesis)}
 return nil
}

func(k Keeper) rejectLegacyAdmission(ctx context.Context)error{
 found,err:=k.policyPresent(ctx);if err!=nil{return err}
 if found{return types.ErrUnauthorized}
 return nil
}

func(k Keeper) policyRevision(ctx sdk.Context,rev uint64)(AdmissionPolicyReceipt,error){
 var r AdmissionPolicyReceipt
 if rev==0||ctx.BlockHeight()<=0{return r,types.ErrInvalidInput}
 raw,err:=k.admissionPolicy.Get(ctx,rev);if err!=nil{return r,err}
 if len(raw)==0||len(raw)>4096||json.Unmarshal(raw,&r)!=nil{return r,types.ErrInvalidInput}
 canon,err:=json.Marshal(r)
 if err!=nil||!bytes.Equal(raw,canon)||r.Schema!=policySchema||r.State.Revision!=rev||
  r.State.Identity!=k.policyIdentity(ctx)||r.State.ChangedAt>uint64(ctx.BlockHeight())||
  r.State.Validate()!=nil||r.SHA256!=policyDigest(r)||
  (rev==1&&r.PreviousSHA256!="")||(rev>1&&!checkpointHash(r.PreviousSHA256)){
  return AdmissionPolicyReceipt{},types.ErrInvalidInput
 }
 return r,nil
}

// AdmissionPolicyHead returns the current persisted revision. It verifies
// the last link, not a complete historical replay or external state proof.
func(k Keeper) AdmissionPolicyHead(ctx sdk.Context)(AdmissionPolicyReceipt,error){
 raw,err:=k.admissionPolicy.Get(ctx,0)
 if errors.Is(err,collections.ErrNotFound){
  found,e:=k.policyPresent(ctx);if e!=nil{return AdmissionPolicyReceipt{},e}
  if found{return AdmissionPolicyReceipt{},types.ErrInvalidInput}
  return AdmissionPolicyReceipt{},types.ErrNotFound
 }
 if err!=nil{return AdmissionPolicyReceipt{},err}
 if len(raw)!=8{return AdmissionPolicyReceipt{},types.ErrInvalidInput}
 rev:=binary.BigEndian.Uint64(raw)
 r,err:=k.policyRevision(ctx,rev);if err!=nil{return AdmissionPolicyReceipt{},err}
 if rev==1{
  initial,e:=authority.Initial(r.State.Identity,r.State.ChangedAt)
  if e!=nil||initial!=r.State{return AdmissionPolicyReceipt{},types.ErrInvalidInput}
 }else{
  prev,e:=k.policyRevision(ctx,rev-1);if e!=nil{return AdmissionPolicyReceipt{},e}
  next,e:=authority.Apply(prev.State,r.State.Identity,r.State.Identity.Principal,r.State.ChangedAt,
   authority.Update{ExpectedRevision:rev-1,Paused:r.State.Paused,Grant:r.State.Grant})
  if e!=nil||next!=r.State||prev.SHA256!=r.PreviousSHA256{return AdmissionPolicyReceipt{},types.ErrInvalidInput}
 }
 return r,nil
}

func(k Keeper) writePolicy(ctx sdk.Context,state authority.State,prev string)(AdmissionPolicyReceipt,error){
 r:=AdmissionPolicyReceipt{Schema:policySchema,State:state,PreviousSHA256:prev}
 r.SHA256=policyDigest(r)
 raw,err:=json.Marshal(r);if err!=nil{return AdmissionPolicyReceipt{},err}
 exists,err:=k.admissionPolicy.Has(ctx,state.Revision);if err!=nil{return AdmissionPolicyReceipt{},err}
 if exists{return AdmissionPolicyReceipt{},types.ErrDuplicate}
 if err=k.admissionPolicy.Set(ctx,state.Revision,raw);err!=nil{return AdmissionPolicyReceipt{},err}
 var pointer [8]byte;binary.BigEndian.PutUint64(pointer[:],state.Revision)
 if err=k.admissionPolicy.Set(ctx,0,pointer[:]);err!=nil{return AdmissionPolicyReceipt{},err}
 ctx.EventManager().EmitEvent(sdk.NewEvent("ai_admission_policy_candidate",
  sdk.NewAttribute("revision",strconv.FormatUint(state.Revision,10)),
  sdk.NewAttribute("policy_sha256",r.SHA256)))
 return r,nil
}

// No SDK route calls these methods yet. Signer bytes are trusted inputs of
// the hypothetical authenticated adapter, NOT authentication by themselves.
func(k Keeper) initAdmissionPolicy(ctx sdk.Context,signer []byte)(AdmissionPolicyReceipt,error){
 if !bytes.Equal(signer,k.authority){return AdmissionPolicyReceipt{},authority.ErrUnauthorized}
 if ctx.BlockHeight()<=0{return AdmissionPolicyReceipt{},authority.ErrInvalid}
 cache,write:=ctx.CacheContext()
 found,err:=k.policyPresent(cache);if err!=nil{return AdmissionPolicyReceipt{},err}
 if found{return AdmissionPolicyReceipt{},types.ErrDuplicate}
 s,err:=authority.Initial(k.policyIdentity(cache),uint64(cache.BlockHeight()))
 if err!=nil{return AdmissionPolicyReceipt{},err}
 r,err:=k.writePolicy(cache,s,"");if err!=nil{return AdmissionPolicyReceipt{},err}
 write();return r,nil
}

func(k Keeper) updateAdmissionPolicy(ctx sdk.Context,signer []byte,u authority.Update)(AdmissionPolicyReceipt,error){
 if ctx.BlockHeight()<=0{return AdmissionPolicyReceipt{},authority.ErrInvalid}
 cache,write:=ctx.CacheContext()
 prev,err:=k.AdmissionPolicyHead(cache);if err!=nil{return AdmissionPolicyReceipt{},err}
 s,err:=authority.Apply(prev.State,k.policyIdentity(cache),hex.EncodeToString(signer),uint64(cache.BlockHeight()),u)
 if err!=nil{return AdmissionPolicyReceipt{},err}
 r,err:=k.writePolicy(cache,s,prev.SHA256);if err!=nil{return AdmissionPolicyReceipt{},err}
 write();return r,nil
}

func(k Keeper) decidePolicy(ctx sdk.Context,signer []byte,scope uint8,window,revision uint64)(authority.Decision,error){
 r,err:=k.AdmissionPolicyHead(ctx);if err!=nil{return authority.Decision{},err}
 return authority.Evaluate(r.State,authority.Request{Identity:k.policyIdentity(ctx),Signer:hex.EncodeToString(signer),
  Scope:scope,Window:window,Height:uint64(ctx.BlockHeight()),ExpectedRevision:revision})
}

func emitPolicyAdmission(ctx sdk.Context,d authority.Decision,record string){
 ctx.EventManager().EmitEvent(sdk.NewEvent("ai_scoped_admission_candidate",
  sdk.NewAttribute("operator",d.Operator),sdk.NewAttribute("revision",strconv.FormatUint(d.Revision,10)),
  sdk.NewAttribute("record_sha256",record)))
}

// Candidate composition: the policy check and original keeper transition
// share a cache; historical Authority remains the stable principal.
// No externally registered route, signer verification or fee policy here.
func(k Keeper) submitScopedPrivate(ctx sdk.Context,signer []byte,window,rev uint64,prev,opaque string)(PrivateGenomeRecord,error){
 cache,write:=ctx.CacheContext()
 d,err:=k.decidePolicy(cache,signer,authority.Private,window,rev);if err!=nil{return PrivateGenomeRecord{},err}
 actor,err:=k.addressCodec.BytesToString(k.authority);if err!=nil{return PrivateGenomeRecord{},err}
 r,err:=k.submitPrivateGenome(cache,actor,window,prev,opaque);if err!=nil{return PrivateGenomeRecord{},err}
 emitPolicyAdmission(cache,d,r.RecordSHA256);write();return r,nil
}

func(k Keeper) submitScopedPublic(ctx sdk.Context,signer []byte,window,rev uint64,prev,index string,proof []byte)(KnowledgeCheckpoint,error){
 cache,write:=ctx.CacheContext()
 d,err:=k.decidePolicy(cache,signer,authority.Public,window,rev);if err!=nil{return KnowledgeCheckpoint{},err}
 actor,err:=k.addressCodec.BytesToString(k.authority);if err!=nil{return KnowledgeCheckpoint{},err}
 r,err:=k.submitCheckpoint(cache,actor,window,prev,index,proof);if err!=nil{return KnowledgeCheckpoint{},err}
 emitPolicyAdmission(cache,d,r.RecordSHA256);write();return r,nil
}
