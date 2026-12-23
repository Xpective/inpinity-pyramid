package rangestore

import(
 "bytes"
 "encoding/json"
 "fmt"
 cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
 "github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
)
type AuthorityLineageProof struct{
 Active StateValue
 History []StateValue // ordered from epoch 1
 Rotations []StateValue // one per subsequent epoch
}
type rotationReceipt struct{Rotation ReviewRotation;Old,New []ReviewSignature}
func reviewMembership(root []byte,store string,key []byte,v StateValue,max int)error{
 if len(root)!=32||!storePattern.MatchString(store)||!bytes.Equal(key,v.Key)||len(v.Value)==0||len(v.Value)>max||v.Proof==nil||len(v.Proof.Ops)!=2{return fmt.Errorf("review membership identity")}
 for _,op:=range v.Proof.Ops{if len(op.Data)==0||len(op.Data)>4*1024*1024{return fmt.Errorf("review proof budget")}}
 if v.Proof.Ops[0].Type!=storetypes.ProofOpIAVLCommitment||v.Proof.Ops[1].Type!=storetypes.ProofOpSimpleMerkleCommitment{return fmt.Errorf("review proof type")}
 path:=cmtmerkle.KeyPath{}.AppendKey([]byte(store),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
 return rootmulti.DefaultProofRuntime().VerifyValue(v.Proof,root,path.String(),v.Value)
}
// Verify all committed transitions from an externally retained bootstrap
// authority through the active epoch at a separately authenticated AppHash.
// Bounded full history; not an incremental light client or an election.
func VerifyAuthorityLineage(root []byte,store,chain,genesisPin,bootstrapPin string,height int64,p AuthorityLineageProof)([]AuthorityState,error){
 if height<1||!hashOK(genesisPin)||!hashOK(bootstrapPin)||len(p.History)==0||len(p.History)>16||len(p.Rotations)!=len(p.History)-1{return nil,fmt.Errorf("authority lineage inventory")}
 out:=make([]AuthorityState,0,len(p.History))
 for i,v:=range p.History{
  var a AuthorityState
  if len(v.Value)>8192{return nil,fmt.Errorf("authority record budget")}
  if err:=json.Unmarshal(v.Value,&a);err!=nil{return nil,err}
  pin,err:=a.Authority.Pin();if err!=nil{return nil,err}
  if a.Pin!=pin||a.Authority.Epoch!=uint64(i+1)||a.Authority.Chain!=chain||a.Authority.GenesisSHA256!=genesisPin||a.ActivatedAt<1||a.ActivatedAt>height{return nil,fmt.Errorf("authority lineage scope")}
  if err=reviewMembership(root,store,authorityHistoryKey(pin),v,8192);err!=nil{return nil,err}
  if i==0{
   if pin!=bootstrapPin{return nil,fmt.Errorf("bootstrap authority pin mismatch")}
  }else{
   prior:=out[i-1]
   if a.ActivatedAt<=prior.ActivatedAt{return nil,fmt.Errorf("rotation height order")}
   var receipt rotationReceipt
   v:=p.Rotations[i-1]
   if err=reviewMembership(root,store,[]byte("review-rotation/v1/"+pin),v,16384);err!=nil{return nil,err}
   if err=json.Unmarshal(v.Value,&receipt);err!=nil{return nil,err}
   if receipt.Rotation!=(ReviewRotation{prior.Pin,pin,a.ActivatedAt}){return nil,fmt.Errorf("rotation binding")}
   msg,err:=receipt.Rotation.SignBytes();if err!=nil{return nil,err}
   if err=verifyRotationSignatures(prior.Authority,msg,receipt.Old);err!=nil{return nil,err}
   if err=verifyRotationSignatures(a.Authority,msg,receipt.New);err!=nil{return nil,err}
  }
  out=append(out,a)
 }
 if err:=reviewMembership(root,store,[]byte(authorityKey),p.Active,8192);err!=nil{return nil,err}
 if !bytes.Equal(p.Active.Value,p.History[len(p.History)-1].Value){return nil,fmt.Errorf("active epoch differs from lineage")}
 return out,nil
}
func VerifyHistoricalReviewWithLineage(root []byte,store,chain,genesisPin,bootstrapPin string,height int64,slot uint64,index,value,receipt StateValue,p AuthorityLineageProof)(ReviewRarity,error){
 var zero ReviewRarity
 epochs,err:=VerifyAuthorityLineage(root,store,chain,genesisPin,bootstrapPin,height,p);if err!=nil{return zero,err}
 var a ReviewAdmission
 if len(receipt.Value)==0||len(receipt.Value)>16384{return zero,fmt.Errorf("admission size")}
 if err=json.Unmarshal(receipt.Value,&a);err!=nil{return zero,err}
 for i,e:=range epochs{
  if e.Pin!=a.AuthorityPin{continue}
  if a.Height<e.ActivatedAt||(i+1<len(epochs)&&a.Height>=epochs[i+1].ActivatedAt){return zero,fmt.Errorf("admission outside authority epoch")}
  return VerifyHistoricalReview(root,store,chain,genesisPin,e.Pin,height,slot,index,value,receipt)
 }
 return zero,fmt.Errorf("admission authority absent from lineage")
}
