//go:build ai_knowledge_tx

package keeper

import (
 "context"
 "encoding/hex"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/authority"
 "github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// Candidate handlers rely on SDK signer annotations and ante/governance
// dispatch exactly like existing Msg handlers. Never expose as direct RPC.
const AdmissionPolicyGas uint64 = 40000

func (k Keeper) policyAddress(value string)([]byte,error){
 if len(value)==0||len(value)>255{return nil,types.ErrInvalidInput}
 raw,err:=k.addressCodec.StringToBytes(value)
 if err!=nil||(len(raw)!=20&&len(raw)!=32){return nil,types.ErrInvalidInput}
 canonical,err:=k.addressCodec.BytesToString(raw)
 if err!=nil||canonical!=value{return nil,types.ErrInvalidInput}
 return raw,nil
}

func (s knowledgeServer) InitAdmissionPolicy(ctx context.Context,msg *types.MsgInitAdmissionPolicy)(*types.MsgAdmissionPolicyResponse,error){
 if msg==nil{return nil,types.ErrInvalidInput}
 c:=sdk.UnwrapSDKContext(ctx)
 c.GasMeter().ConsumeGas(AdmissionPolicyGas,"AI policy initialization")
 signer,err:=s.keeper.policyAddress(msg.Authority);if err!=nil{return nil,err}
 r,err:=s.keeper.initAdmissionPolicy(c,signer);if err!=nil{return nil,err}
 return &types.MsgAdmissionPolicyResponse{Revision:r.State.Revision,PolicySha256:r.SHA256},nil
}

func (s knowledgeServer) UpdateAdmissionPolicy(ctx context.Context,msg *types.MsgUpdateAdmissionPolicy)(*types.MsgAdmissionPolicyResponse,error){
 if msg==nil||msg.ExpectedRevision==0||msg.Scope>uint32(authority.Both){return nil,types.ErrInvalidInput}
 c:=sdk.UnwrapSDKContext(ctx)
 c.GasMeter().ConsumeGas(AdmissionPolicyGas,"AI policy transition")
 signer,err:=s.keeper.policyAddress(msg.Authority);if err!=nil{return nil,err}
 g:=authority.Grant{Scope:uint8(msg.Scope),Window:msg.WindowEnd,FromHeight:msg.FromHeight,ThroughHeight:msg.ThroughHeight}
 if msg.Operator!=""{
  operator,e:=s.keeper.policyAddress(msg.Operator);if e!=nil{return nil,e}
  g.Operator=hex.EncodeToString(operator)
 }else if g!=(authority.Grant{}){return nil,types.ErrInvalidInput}
 r,err:=s.keeper.updateAdmissionPolicy(c,signer,authority.Update{ExpectedRevision:msg.ExpectedRevision,Paused:msg.Paused,Grant:g})
 if err!=nil{return nil,err}
 return &types.MsgAdmissionPolicyResponse{Revision:r.State.Revision,PolicySha256:r.SHA256},nil
}

func (s knowledgeServer) SubmitScopedCheckpoint(ctx context.Context,msg *types.MsgSubmitScopedCheckpoint)(*types.MsgSubmitKnowledgeCheckpointResponse,error){
 if msg==nil||msg.ExpectedRevision==0||len(msg.Proof)==0||len(msg.Proof)>65536||
 !checkpointHash(msg.IndexSha256)||(msg.ExpectedPreviousRecordSha256!=""&&!checkpointHash(msg.ExpectedPreviousRecordSha256)){return nil,types.ErrInvalidInput}
 c:=sdk.UnwrapSDKContext(ctx)
 c.GasMeter().ConsumeGas(50000+10*uint64(len(msg.Proof))+AdmissionPolicyGas,"AI scoped checkpoint verification")
 signer,err:=s.keeper.policyAddress(msg.Signer);if err!=nil{return nil,err}
 r,err:=s.keeper.submitScopedPublic(c,signer,msg.WindowEnd,msg.ExpectedRevision,msg.ExpectedPreviousRecordSha256,msg.IndexSha256,msg.Proof)
 if err!=nil{return nil,err}
 return &types.MsgSubmitKnowledgeCheckpointResponse{RecordSha256:r.RecordSHA256,IncludedHeight:r.IncludedHeight},nil
}

func (s knowledgeServer) SubmitScopedPrivateGenome(ctx context.Context,msg *types.MsgSubmitScopedPrivateGenome)(*types.MsgSubmitPrivateGenomeResponse,error){
 if msg==nil||msg.ExpectedRevision==0||!checkpointHash(msg.CommitmentSha256)||
 (msg.ExpectedPreviousRecordSha256!=""&&!checkpointHash(msg.ExpectedPreviousRecordSha256)){return nil,types.ErrInvalidInput}
 c:=sdk.UnwrapSDKContext(ctx)
 c.GasMeter().ConsumeGas(PrivateGenomeAdmissionGas+AdmissionPolicyGas,"AI scoped private admission")
 signer,err:=s.keeper.policyAddress(msg.Signer);if err!=nil{return nil,err}
 r,err:=s.keeper.submitScopedPrivate(c,signer,msg.WindowEnd,msg.ExpectedRevision,msg.ExpectedPreviousRecordSha256,msg.CommitmentSha256)
 if err!=nil{return nil,err}
 return &types.MsgSubmitPrivateGenomeResponse{RecordSha256:r.RecordSHA256,IncludedHeight:r.IncludedHeight},nil
}
