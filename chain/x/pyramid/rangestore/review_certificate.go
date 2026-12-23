package rangestore

import (
 "crypto/ed25519"
 "encoding/hex"
 "encoding/json"
 "fmt"
)

// Review-only threshold certificate. The authority set and its pin must
// be chosen outside this function. No public Msg or governance wiring.
type ReviewAuthority struct {
 Chain,GenesisSHA256 string
 Epoch uint64
 Threshold int
 Keys []string // canonical sorted lowercase Ed25519 public keys
}
func (a ReviewAuthority) Pin()(string,error){
 if a.Chain==""||len(a.Chain)>128||!hashOK(a.GenesisSHA256)||a.Epoch==0||
  len(a.Keys)<2||len(a.Keys)>16||a.Threshold<2||a.Threshold>len(a.Keys){
  return "",fmt.Errorf("range authority configuration")
 }
 for i,k:=range a.Keys{
  if !hashOK(k)||(i>0&&a.Keys[i-1]>=k){return "",fmt.Errorf("range authority key order")}
 }
 raw,err:=json.Marshal(a);if err!=nil{return "",err}
 return sha(append([]byte("inpinity.range-authority.review.v1\x00"),raw...)),nil
}
type ReviewApproval struct{
 Chain,GenesisSHA256,AuthorityPin,PriorHead,ManifestPin string
 Epoch,First,Last uint64
 NotBefore,Expires int64
}
func (a ReviewApproval) SignBytes()([]byte,error){
 if a.Chain==""||len(a.Chain)>128||!hashOK(a.GenesisSHA256)||!hashOK(a.AuthorityPin)||
  !hashOK(a.PriorHead)||!hashOK(a.ManifestPin)||a.Epoch==0||a.First<=1000000||a.Last<a.First||
  a.Last-a.First>=MaxRange||a.NotBefore<1||a.Expires<a.NotBefore||a.Expires-a.NotBefore>10000{
  return nil,fmt.Errorf("invalid range approval")
 }
 raw,err:=json.Marshal(a);if err!=nil{return nil,err}
 return append([]byte("inpinity.range-approval.review.v1\x00"),raw...),nil
}
type ReviewSignature struct{KeyIndex int; Signature []byte}
type ReviewCertificate struct{Approval ReviewApproval;Signatures []ReviewSignature}
func VerifyReviewCertificate(authority ReviewAuthority,expectedPin string,cert ReviewCertificate,height int64)error{
 pin,err:=authority.Pin();if err!=nil{return err}
 a:=cert.Approval
 if pin!=expectedPin||a.AuthorityPin!=pin||a.Chain!=authority.Chain||
  a.GenesisSHA256!=authority.GenesisSHA256||a.Epoch!=authority.Epoch||
  height<a.NotBefore||height>a.Expires||len(cert.Signatures)<authority.Threshold||len(cert.Signatures)>len(authority.Keys){
  return fmt.Errorf("range certificate authority, height or quorum mismatch")
 }
 msg,err:=a.SignBytes();if err!=nil{return err}
 prior:=-1
 for _,s:=range cert.Signatures{
  if s.KeyIndex<=prior||s.KeyIndex<0||s.KeyIndex>=len(authority.Keys)||len(s.Signature)!=ed25519.SignatureSize{
   return fmt.Errorf("range signer order or signature length")
  }
  key,err:=hex.DecodeString(authority.Keys[s.KeyIndex]);if err!=nil{return err}
  if !ed25519.Verify(ed25519.PublicKey(key),msg,s.Signature){return fmt.Errorf("invalid range signature")}
  prior=s.KeyIndex
 }
 return nil
}
