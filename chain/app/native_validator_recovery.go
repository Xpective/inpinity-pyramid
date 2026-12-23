package app

import(
 "bytes"
 "crypto/ed25519"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "regexp"
 "strings"
)

type ValidatorRecoveryPolicy struct {
 Schema,Network,GenesisSHA256,LocalRosterSHA256,ManifestSHA256,OperatorRosterSHA256,ReviewKey,ValidatorAddress,NodeID,TopologySHA256 string
 ProductionAuthorized bool
}
type ValidatorRecoveryStart struct {
 First bool
 PolicyPin,ReceiptPath,ReceiptPin string
}
type recoveryOperator struct{
 Address string `json:"validator_address"`
 NodeID string `json:"node_id"`
 ReviewKey string `json:"review_key"`
 Label string `json:"operator_label"`
 Domain string `json:"failure_domain"`
}
type recoveryPoint struct{
 Height int64
 BlockHash,FollowingBlockHash,AppHash string
}
type recoveryStatement struct{
 Schema string `json:"schema"`
 Manifest string `json:"manifest_sha256"`
 Roster string `json:"roster_sha256"`
 Operator recoveryOperator `json:"operator"`
 Sequence int64 `json:"sequence"`
 Previous string `json:"previous_receipt_sha256"`
 Audit ValidatorSignerWatermark `json:"signer_audit"`
 Checkpoint recoveryPoint `json:"checkpoint"`
 Proof string `json:"proof_sha256"`
 Verifier string `json:"verifier_sha256"`
 ProductionAuthorized bool `json:"production_authorized"`
}
type recoveryEnvelope struct {
 Statement recoveryStatement `json:"statement"`
 Signature string `json:"signature"`
}
var recoveryLabel=regexp.MustCompile("^[a-z0-9][a-z0-9_-]{0,63}$")

// Pin the external review key and both enrollment digests before first
// startup. No private review key is read or generated here.
func ProtectLocalValidator(slot int,gp,rp,manifest,operatorRoster,key string,private ...string)(string,error){
 if len(private)!=0&&len(private)!=3{return "",fmt.Errorf("private topology requires plan, pin and acknowledgments")}
 home,err:=localValidatorHome(slot);if err!=nil{return "",err}
 lock,err:=localLock(home);if err!=nil{return "",err};defer lock.Close()
 id,err:=validatorIdentity(home,slot);if err!=nil{return "",err}
 var b LocalValidatorBinding
 if err=readValidatorJSON(filepath.Join(home,"binding.json"),8192,&b);err!=nil{return "",err}
 if b.Identity!=id||b.GenesisSHA256!=gp||b.RosterSHA256!=rp||!nativeTestnetReviewPattern.MatchString(b.Network)||
  !localPinPattern.MatchString(manifest)||!localPinPattern.MatchString(operatorRoster)||!localPinPattern.MatchString(key){return "",fmt.Errorf("recovery enrollment scope")}
 if _,e:=os.Lstat(filepath.Join(home,"started.json"));!os.IsNotExist(e){return "",fmt.Errorf("already started or inaccessible")}
 floor,err:=readSignerFloor(home,b);if err!=nil{return "",err}
 if floor.Height!=0{return "",fmt.Errorf("recovery enrollment requires fresh signer")}
 var roster []LocalValidatorIdentity
 path:=filepath.Join(home,"roster.json")
 if err=localCheckPath(path,false);err!=nil{return "",err}
 raw,err:=boundedReviewRead(path,65536);if err!=nil{return "",err}
 if reviewSHA(raw)!=rp{return "",fmt.Errorf("local roster changed")}
 if err=json.Unmarshal(raw,&roster);err!=nil{return "",err}
 if len(roster)!=4{return "",fmt.Errorf("local roster size")}
 for _,row:=range roster{if row.ConsensusKey==key{return "",fmt.Errorf("review key must differ from consensus keys")}}
 if _,e:=os.Lstat(filepath.Join(home,"recovery-policy.json"));!os.IsNotExist(e){return "",fmt.Errorf("recovery policy already exists")}
 p:=ValidatorRecoveryPolicy{"inpinity.validator-recovery-policy.v1",b.Network,gp,rp,manifest,operatorRoster,key,id.ValidatorAddress,id.NodeID,"",false}
 if len(private)==3{
  plan,e:=loadTopologyFile(private[0]);if e!=nil{return "",e}
  acks,e:=loadTopologyFile(private[2]);if e!=nil{return "",e}
  p.TopologySHA256=private[1]
  if _,_,e=verifyPrivateTopology(plan,acks,private[1],b,roster,p);e!=nil{return "",e}
  if e=localExclusive(filepath.Join(home,"private-topology.json"),plan);e!=nil{return "",e}
  if e=localExclusive(filepath.Join(home,"private-topology-acks.json"),acks);e!=nil{return "",e}
 }else{
  for _,name:=range []string{"private-topology.json","private-topology-acks.json"}{if _,e:=os.Lstat(filepath.Join(home,name));!os.IsNotExist(e){return "",fmt.Errorf("partial private topology enrollment")}}
 }
 raw,err=json.Marshal(p);if err!=nil{return "",err}
 if err=localExclusive(filepath.Join(home,"recovery-policy.json"),raw);err!=nil{return "",err}
 return reviewSHA(raw),nil
}

func verifyRecoveryReceipt(raw []byte,pin string,p ValidatorRecoveryPolicy,current ValidatorSignerWatermark)error{
 if !localPinPattern.MatchString(pin)||len(raw)==0||len(raw)>65536{return fmt.Errorf("recovery receipt pin or size")}
 // Python producer uses sorted compact JSON. Require exactly that
 // canonical representation (optional surrounding whitespace), so
 // duplicated keys, float encodings and alternate encodings fail.
 var obj map[string]any
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.UseNumber()
 if err:=dec.Decode(&obj);err!=nil{return err}
 canonical,err:=json.Marshal(obj);if err!=nil{return err}
 if !bytes.Equal(bytes.TrimSpace(raw),canonical)||reviewSHA(canonical)!=pin||len(obj)!=2{return fmt.Errorf("recovery receipt bytes or pin mismatch")}
 var e recoveryEnvelope
 typed:=json.NewDecoder(bytes.NewReader(canonical));typed.DisallowUnknownFields()
 if err=typed.Decode(&e);err!=nil{return err}
 s:=e.Statement
 if s.Schema!="inpinity.testnet.recovery-statement.v1"||s.Manifest!=p.ManifestSHA256||s.Roster!=p.OperatorRosterSHA256||
  s.Operator.Address!=strings.ToUpper(p.ValidatorAddress)||s.Operator.NodeID!=p.NodeID||s.Operator.ReviewKey!=p.ReviewKey||
  !recoveryLabel.MatchString(s.Operator.Label)||!recoveryLabel.MatchString(s.Operator.Domain)||
  s.ProductionAuthorized||s.Sequence<1||!localPinPattern.MatchString(s.Previous)||!localPinPattern.MatchString(s.Proof)||!localPinPattern.MatchString(s.Verifier)||
  s.Checkpoint.Height<2||s.Checkpoint.Height>s.Audit.Height||!localPinPattern.MatchString(s.Checkpoint.BlockHash)||
  !localPinPattern.MatchString(s.Checkpoint.FollowingBlockHash)||!localPinPattern.MatchString(s.Checkpoint.AppHash){return fmt.Errorf("recovery statement scope")}
 if (s.Sequence==1)!=(s.Previous==strings.Repeat("0",64)){return fmt.Errorf("recovery receipt sequence")}
 if err=checkSignerFloor(current,s.Audit);err!=nil{return err}
 // A current stopped audit must be signed. An older valid receipt
 // alone cannot authorize an advanced signer state.
 if current!=s.Audit{return fmt.Errorf("external receipt must bind exact current stopped signer audit")}
 stmt,err:=json.Marshal(obj["statement"]);if err!=nil{return err}
 key,err:=hex.DecodeString(p.ReviewKey);if err!=nil||len(key)!=ed25519.PublicKeySize{return fmt.Errorf("review key")}
 sig,err:=hex.DecodeString(e.Signature);if err!=nil||len(sig)!=ed25519.SignatureSize||hex.EncodeToString(sig)!=e.Signature{return fmt.Errorf("review signature encoding")}
 msg:=append([]byte("inpinity.testnet.recovery-checkpoint.v1\x00"),stmt...)
 if !ed25519.Verify(ed25519.PublicKey(key),msg,sig){return fmt.Errorf("invalid external recovery signature")}
 return nil
}

// Called with the validator's exclusive run lock, before loading the
// signer or creating consensus. Local marker alone is not rollback-proof.
func requireRecoveryStart(home string,b LocalValidatorBinding,current ValidatorSignerWatermark,start ValidatorRecoveryStart)error{
 path:=filepath.Join(home,"recovery-policy.json")
 if err:=localCheckPath(path,false);err!=nil{return err}
 raw,err:=boundedReviewRead(path,8192);if err!=nil{return err}
 if !localPinPattern.MatchString(start.PolicyPin)||reviewSHA(raw)!=start.PolicyPin{return fmt.Errorf("external recovery policy pin required")}
 var p ValidatorRecoveryPolicy
 if err=json.Unmarshal(raw,&p);err!=nil{return err}
 if p.Schema!="inpinity.validator-recovery-policy.v1"||p.Network!=b.Network||p.GenesisSHA256!=b.GenesisSHA256||p.LocalRosterSHA256!=b.RosterSHA256||
  p.ValidatorAddress!=b.Identity.ValidatorAddress||p.NodeID!=b.Identity.NodeID||p.ProductionAuthorized||
  !localPinPattern.MatchString(p.ManifestSHA256)||!localPinPattern.MatchString(p.OperatorRosterSHA256)||!localPinPattern.MatchString(p.ReviewKey)||p.ReviewKey==b.Identity.ConsensusKey{return fmt.Errorf("recovery policy identity")}
 marker:=filepath.Join(home,"started.json")
 if start.First{
  if current.Height!=0||start.ReceiptPath!=""||start.ReceiptPin!=""{return fmt.Errorf("first start requires fresh signer")}
  if _,e:=os.Lstat(marker);!os.IsNotExist(e){return fmt.Errorf("first start already consumed")}
  // Commit before opening consensus, never auto-reset after a failure.
  return localExclusive(marker,[]byte(start.PolicyPin))
 }
 if err=localCheckPath(marker,false);err!=nil{return fmt.Errorf("first-start marker missing: %w",err)}
 mark,err:=boundedReviewRead(marker,128);if err!=nil{return err}
 if string(mark)!=start.PolicyPin{return fmt.Errorf("first-start marker mismatch")}
 if err=localCheckPath(start.ReceiptPath,false);err!=nil{return err}
 receipt,err:=boundedReviewRead(start.ReceiptPath,65536);if err!=nil{return err}
 return verifyRecoveryReceipt(receipt,start.ReceiptPin,p,current)
}
