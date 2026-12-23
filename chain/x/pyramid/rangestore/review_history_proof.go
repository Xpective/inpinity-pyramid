package rangestore

import(
 "bytes"
 "encoding/json"
 "fmt"

 cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
 "github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
)

// Historical membership of the row, segment and admission receipt at
// one authenticated AppHash. Expected authority pin is externally
// retained for that epoch, not inferred from the receipt itself.
// This proves review admission, not governance legitimacy or entitlement.
func VerifyHistoricalReview(appHash []byte,store,chain,genesisPin,authorityPin string,height int64,slot uint64,index,value,receipt StateValue)(ReviewRarity,error){
 var out ReviewRarity
 if height<1||slot<=1000000||slot>=uint64(1<<63-1)||!hashOK(genesisPin)||!hashOK(authorityPin){return out,fmt.Errorf("historical review identity")}
 state,err:=VerifyStateRange(appHash,store,slot,index,value);if err!=nil{return out,err}
 key:=reviewKey(state.ManifestPin)
 if !bytes.Equal(receipt.Key,key)||len(receipt.Value)==0||len(receipt.Value)>16384||receipt.Proof==nil||len(receipt.Proof.Ops)!=2{return out,fmt.Errorf("admission proof identity")}
 for _,op:=range receipt.Proof.Ops{if len(op.Data)>4*1024*1024{return out,fmt.Errorf("admission proof budget")}}
 if receipt.Proof.Ops[0].Type!=storetypes.ProofOpIAVLCommitment||receipt.Proof.Ops[1].Type!=storetypes.ProofOpSimpleMerkleCommitment{return out,fmt.Errorf("admission proof type")}
 path:=cmtmerkle.KeyPath{}.AppendKey([]byte(store),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
 if err=rootmulti.DefaultProofRuntime().VerifyValue(receipt.Proof,appHash,path.String(),receipt.Value);err!=nil{return out,err}
 var a ReviewAdmission
 if err=json.Unmarshal(receipt.Value,&a);err!=nil{return out,err}
 if a.Height<1||a.Height>height||a.AuthorityPin!=authorityPin||a.Authority.Chain!=chain||a.Authority.GenesisSHA256!=genesisPin{return out,fmt.Errorf("historical admission scope")}
 if err=VerifyReviewCertificate(a.Authority,authorityPin,a.Certificate,a.Height);err!=nil{return out,err}
 var s Segment
 if err=json.Unmarshal(value.Value,&s);err!=nil{return out,err}
 cert:=a.Certificate.Approval
 if cert.ManifestPin!=state.ManifestPin||cert.First!=s.Manifest.First||cert.Last!=s.Manifest.Last||cert.PriorHead!=s.Manifest.Previous{return out,fmt.Errorf("historical segment mismatch")}
 target:=slot+1
 status:="candidate_height_reached_no_entitlement"
 if uint64(a.Height)>target{status="late_admission_no_entitlement"}else if height<int64(target){status="future_candidate_no_entitlement"}
 return ReviewRarity{Slot:slot,CandidateHeight:target,Score:state.Score,ManifestPin:state.ManifestPin,AdmissionHeight:a.Height,Status:status,QualifiesByScore:state.Score>190},nil
}
