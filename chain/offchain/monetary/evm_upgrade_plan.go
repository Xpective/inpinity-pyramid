package monetary

import (
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
)

// EVMUpgradePlanReview is an offline, disposable-network coordination
// record. It neither schedules an SDK upgrade nor authenticates consensus.
type EVMUpgradePlanReview struct {
 ChainID, GenesisSHA256, CheckpointAppHash string
 SourceBinarySHA256, SuccessorBinarySHA256, SuccessorGraphSHA256 string
 CheckpointHeight, UpgradeHeight int64
}

type EVMUpgradeAcknowledgement struct {
 PublicKey, Signature []byte
}

func EVMUpgradePlanSignBytes(p EVMUpgradePlanReview)([]byte,error){
 if p.ChainID!="inpinity-pyramid-production-genesis-test"&&p.ChainID!="inpinity-native-release-review"{return nil,fmt.Errorf("upgrade review chain")}
 for _,s:=range []string{p.GenesisSHA256,p.CheckpointAppHash,p.SourceBinarySHA256,p.SuccessorBinarySHA256,p.SuccessorGraphSHA256}{
  b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32||hex.EncodeToString(b)!=s||s=="0000000000000000000000000000000000000000000000000000000000000000"{return nil,fmt.Errorf("upgrade review pin")}
 }
 if p.SourceBinarySHA256==p.SuccessorBinarySHA256||p.CheckpointHeight<1||p.UpgradeHeight<=p.CheckpointHeight||p.UpgradeHeight-p.CheckpointHeight>10000{return nil,fmt.Errorf("upgrade review boundary")}
 raw,e:=json.Marshal(p);if e!=nil{return nil,e}
 return append([]byte("inpinity.evm-upgrade-review.v1\x00"),raw...),nil
}

// VerifyEVMUpgradeAcknowledgements requires all four independently
// selected operational attestation keys. These are NOT consensus keys.
// Acknowledgements attest to the plan, not actual installation, liveness,
// state compatibility or production authorization. No automatic action.
func VerifyEVMUpgradeAcknowledgements(p EVMUpgradePlanReview,expectedPlanSHA256 string,roster []ed25519.PublicKey,acks []EVMUpgradeAcknowledgement)error{
 raw,e:=EVMUpgradePlanSignBytes(p);if e!=nil{return e}
 sum:=sha256.Sum256(raw);if hex.EncodeToString(sum[:])!=expectedPlanSHA256{return fmt.Errorf("upgrade plan pin mismatch")}
 if len(roster)!=4||len(acks)!=4{return fmt.Errorf("four upgrade acknowledgements required")}
 allowed:=map[string]bool{}
 for _,key:=range roster{if len(key)!=ed25519.PublicKeySize||allowed[string(key)]{return fmt.Errorf("upgrade roster identity")};allowed[string(key)]=true}
 for _,ack:=range acks{
  if len(ack.PublicKey)!=ed25519.PublicKeySize||len(ack.Signature)!=ed25519.SignatureSize||!allowed[string(ack.PublicKey)]||!ed25519.Verify(ed25519.PublicKey(ack.PublicKey),raw,ack.Signature){return fmt.Errorf("upgrade acknowledgement invalid")}
  delete(allowed,string(ack.PublicKey))
 }
 if len(allowed)!=0{return fmt.Errorf("upgrade acknowledgement missing")}
 return nil
}
