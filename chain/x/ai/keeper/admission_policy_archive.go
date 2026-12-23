//go:build ai_knowledge_tx

package keeper

import (
 "bytes"
 "encoding/binary"
 "encoding/json"
 "math"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/authority"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
)

const policyGenesisSchema="inpinity.ai.policy-genesis.candidate.v1"
const maxPolicyGenesisRows=16384
const maxPolicyGenesisBytes=16*1024*1024
const maxCombinedGenesisBytes=maxPrivateGenesisBytes+maxPolicyGenesisBytes+4096

type policyGenesis struct{
 Schema string
 Archive json.RawMessage
 ArchiveSHA256 string
 Policy []AdmissionPolicyReceipt
 PolicyHeadSHA256 string
}

func policyGenesisPin(raw []byte)string{return commitment.PrivateGenomeHash(policyGenesisSchema,raw)}

// Validate every historical policy transition, not just the head link.
// Does not authenticate the provenance of the source export.
func(k Keeper) validatePolicyHistory(ctx sdk.Context,rows []AdmissionPolicyReceipt,head string)error{
 if ctx.BlockHeight()<=0||len(rows)==0||len(rows)>maxPolicyGenesisRows{return badGenesis("policy history bounds")}
 var prev AdmissionPolicyReceipt
 for i,r:=range rows{
  raw,err:=json.Marshal(r)
  if err!=nil||len(raw)>4096||r.Schema!=policySchema||r.State.Revision!=uint64(i+1)||
   r.State.Identity!=k.policyIdentity(ctx)||r.State.ChangedAt>uint64(ctx.BlockHeight())||
   r.SHA256!=policyDigest(r)||r.PreviousSHA256!=prev.SHA256{return badGenesis("policy history record")}
  var next authority.State
  if i==0{next,err=authority.Initial(r.State.Identity,r.State.ChangedAt)}else{
   next,err=authority.Apply(prev.State,r.State.Identity,r.State.Identity.Principal,r.State.ChangedAt,
    authority.Update{ExpectedRevision:prev.State.Revision,Paused:r.State.Paused,Grant:r.State.Grant})
  }
  if err!=nil||next!=r.State{return badGenesis("policy historical transition")}
  prev=r
 }
 if prev.SHA256!=head{return badGenesis("policy archive head")}
 return nil
}

// ExportPolicyGenesis is the only complete codec permitted to project
// existing checkpoint/registry maps when policy is present.
func(k Keeper) ExportPolicyGenesis(ctx sdk.Context)([]byte,string,error){
 fail:=func(e error)([]byte,string,error){return nil,"",e}
 a:=policyGenesis{Schema:policyGenesisSchema,Policy:[]AdmissionPolicyReceipt{}}
 var pointer uint64
 size:=0
 err:=k.admissionPolicy.Walk(ctx,nil,func(rev uint64,raw []byte)(bool,error){
  if rev==0{
   if len(raw)!=8||binary.BigEndian.Uint64(raw)==0{return true,badGenesis("policy pointer")}
   pointer=binary.BigEndian.Uint64(raw);return false,nil
  }
  if len(a.Policy)>=maxPolicyGenesisRows||len(raw)>maxPolicyGenesisBytes-size{return true,badGenesis("policy export budget")}
  r,e:=k.policyRevision(ctx,rev);if e!=nil{return true,e}
  size+=len(raw);a.Policy=append(a.Policy,r);return false,nil
 })
 if err!=nil{return fail(err)}
 if len(a.Policy)==0||pointer!=uint64(len(a.Policy)){return fail(badGenesis("policy pointer mismatch"))}
 a.PolicyHeadSHA256=a.Policy[len(a.Policy)-1].SHA256
 if err=k.validatePolicyHistory(ctx,a.Policy,a.PolicyHeadSHA256);err!=nil{return fail(err)}
 rows,e:=json.Marshal(a.Policy)
 if e!=nil||len(rows)>maxPolicyGenesisBytes{return fail(badGenesis("policy row bytes"))}
 a.Archive,a.ArchiveSHA256,err=k.projectPrivateGenomeGenesis(ctx);if err!=nil{return fail(err)}
 raw,err:=json.Marshal(a);if err!=nil{return fail(err)}
 if len(raw)>maxCombinedGenesisBytes{return fail(badGenesis("combined policy archive budget"))}
 return raw,policyGenesisPin(raw),nil
}

func decodePolicyGenesis(raw []byte,pin string)(policyGenesis,privateGenesisArchive,error){
 var a policyGenesis
 var p privateGenesisArchive
 if !checkpointHash(pin)||len(raw)==0||len(raw)>maxCombinedGenesisBytes||policyGenesisPin(raw)!=pin{
  return a,p,badGenesis("external policy archive pin")
 }
 if err:=canonicalDecode(raw,maxCombinedGenesisBytes,&a);err!=nil{return a,p,err}
 if a.Schema!=policyGenesisSchema||len(a.Policy)==0||len(a.Policy)>maxPolicyGenesisRows{return a,p,badGenesis("policy archive profile")}
 rows,err:=json.Marshal(a.Policy)
 if err!=nil||len(rows)>maxPolicyGenesisBytes{return a,p,badGenesis("policy row bytes")}
 p,err=decodePrivateGenesis(a.Archive,a.ArchiveSHA256)
 return a,p,err
}

func(k Keeper) ValidatePolicyGenesisEnvelope(raw []byte,pin string)error{
 a,p,err:=decodePolicyGenesis(raw,pin);if err!=nil{return err}
 if p.ExportHeight>math.MaxInt64{return badGenesis("policy export height")}
 ctx:=sdk.Context{}.WithChainID(p.ChainID).WithBlockHeight(int64(p.ExportHeight))
 if err=k.validatePrivateGenesis(ctx,p);err!=nil{return err}
 return k.validatePolicyHistory(ctx,a.Policy,a.PolicyHeadSHA256)
}

func(k Keeper) InitPolicyGenesis(ctx sdk.Context,raw []byte,pin string)error{
 a,p,err:=decodePolicyGenesis(raw,pin);if err!=nil{return err}
 if err=k.validatePrivateGenesis(ctx,p);err!=nil{return err}
 original:=ctx.WithBlockHeight(int64(p.ExportHeight))
 if err=k.validatePolicyHistory(original,a.Policy,a.PolicyHeadSHA256);err!=nil{return err}
 cache,write:=ctx.CacheContext()
 // Existing import refuses any nonempty destination policy and other maps.
 if err=k.InitPrivateGenomeGenesis(cache,a.Archive,a.ArchiveSHA256);err!=nil{return err}
 // Restore original bytes without generating new authorization events.
 for _,r:=range a.Policy{
  value,e:=json.Marshal(r);if e!=nil{return e}
  if e=k.admissionPolicy.Set(cache,r.State.Revision,value);e!=nil{return e}
 }
 var pointer [8]byte;binary.BigEndian.PutUint64(pointer[:],uint64(len(a.Policy)))
 if err=k.admissionPolicy.Set(cache,0,pointer[:]);err!=nil{return err}
 rebuilt,expected,err:=k.ExportPolicyGenesis(cache.WithBlockHeight(int64(p.ExportHeight)))
 if err!=nil{return err}
 if expected!=pin||!bytes.Equal(rebuilt,raw){return badGenesis("restored policy archive differs")}
 write();return nil
}
