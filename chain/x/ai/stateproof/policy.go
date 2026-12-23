package stateproof

// Policy observations authenticate committed state relative to a retained
// AppHash, not a live signing permission, transaction or complete history.
import (
 "bytes"
 "encoding/binary"
 "encoding/json"
 "fmt"

 "cosmossdk.io/collections"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/authority"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

const policySchema="inpinity.ai.admission-policy.candidate.v1"

func PolicyHeadKey()([]byte,error){
 return collections.EncodeKeyWithPrefix(types.AdmissionPolicyKey.Bytes(),collections.Uint64Key,uint64(0))
}

func PolicyRevisionKey(revision uint64)([]byte,error){
 if revision==0{return nil,fmt.Errorf("positive policy revision required")}
 return collections.EncodeKeyWithPrefix(types.AdmissionPolicyKey.Bytes(),collections.Uint64Key,revision)
}

func PolicyEmptyPrefixKey()[]byte{return bytes.Clone(types.AdmissionPolicyKey.Bytes())}

func VerifyPolicyEmpty(root []byte,height uint64,e Evidence)error{
 return verifyEmptyPrefix(root,height,e,PolicyEmptyPrefixKey())
}

func policyReceipt(root []byte,height uint64,id authority.Identity,revision uint64,e Evidence)(keeper.AdmissionPolicyReceipt,error){
 var r keeper.AdmissionPolicyReceipt
 key,err:=PolicyRevisionKey(revision)
 if err!=nil||len(e.Value)==0||len(e.Value)>2048{return r,fmt.Errorf("policy proof record budget")}
 // Same two-level IAVL/multistore profile and conservative record bound
 // as opaque knowledge records. Existing policy receipts fit this bound.
 if err=privateMember(root,key,e);err!=nil{return r,err}
 if err=json.Unmarshal(e.Value,&r);err!=nil{return r,err}
 raw,err:=json.Marshal(r)
 if err!=nil||!bytes.Equal(raw,e.Value)||r.Schema!=policySchema||
  r.State.Identity!=id||r.State.Revision!=revision||r.State.ChangedAt>height||
  r.State.Validate()!=nil||(revision==1&&r.PreviousSHA256!="")||
  (revision>1&&!hashOK(r.PreviousSHA256)){
  return r,fmt.Errorf("policy receipt identity or profile")
 }
 check:=r;check.SHA256=""
 raw,err=json.Marshal(check)
 if err!=nil||commitment.PrivateGenomeHash(policySchema,raw)!=r.SHA256{return r,fmt.Errorf("policy receipt digest")}
 return r,nil
}

// VerifyPolicyHead proves the head pointer, selected revision and, when
// applicable, immediate predecessor under one retained state root. It
// reproduces the most recent policy transition, not the whole lineage.
// A newer network tip or a later transaction can change this observation.
func VerifyPolicyHead(root []byte,height uint64,id authority.Identity,head,current Evidence,previous *Evidence)(keeper.AdmissionPolicyReceipt,error){
 var zero keeper.AdmissionPolicyReceipt
 if height==0||height>authority.MaxHeight||len(head.Value)!=8{return zero,fmt.Errorf("policy observation height or pointer")}
 if _,err:=authority.Initial(id,1);err!=nil{return zero,err}
 key,err:=PolicyHeadKey();if err!=nil{return zero,err}
 if err=privateMember(root,key,head);err!=nil{return zero,err}
 revision:=binary.BigEndian.Uint64(head.Value)
 r,err:=policyReceipt(root,height,id,revision,current);if err!=nil{return zero,err}
 if revision==1{
  if previous!=nil{return zero,fmt.Errorf("unexpected policy predecessor")}
  initial,e:=authority.Initial(id,r.State.ChangedAt)
  if e!=nil||initial!=r.State{return zero,fmt.Errorf("invalid initial policy")}
 }else{
  if previous==nil{return zero,fmt.Errorf("missing policy predecessor")}
  prev,e:=policyReceipt(root,height,id,revision-1,*previous);if e!=nil{return zero,e}
  next,e:=authority.Apply(prev.State,id,id.Principal,r.State.ChangedAt,authority.Update{
   ExpectedRevision:revision-1,Paused:r.State.Paused,Grant:r.State.Grant})
  if e!=nil||next!=r.State||prev.SHA256!=r.PreviousSHA256{return zero,fmt.Errorf("invalid policy transition")}
 }
 return r,nil
}
