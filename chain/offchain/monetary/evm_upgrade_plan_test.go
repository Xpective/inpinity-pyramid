package monetary

import (
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "strings"
 "testing"
)

func TestEVMUpgradePlanReview(t *testing.T){
 p:=EVMUpgradePlanReview{"inpinity-native-release-review",strings.Repeat("1",64),strings.Repeat("2",64),strings.Repeat("3",64),strings.Repeat("4",64),strings.Repeat("5",64),10,20}
 raw,e:=EVMUpgradePlanSignBytes(p);if e!=nil{t.Fatal(e)}
 sum:=sha256.Sum256(raw);pin:=hex.EncodeToString(sum[:])
 var roster []ed25519.PublicKey
 var acks []EVMUpgradeAcknowledgement
 for i:=byte(1);i<=4;i++{seed:=make([]byte,32);seed[0]=i;key:=ed25519.NewKeyFromSeed(seed);pub:=key.Public().(ed25519.PublicKey);roster=append(roster,pub);acks=append(acks,EVMUpgradeAcknowledgement{pub,ed25519.Sign(key,raw)})}
 if e=VerifyEVMUpgradeAcknowledgements(p,pin,roster,acks);e!=nil{t.Fatal(e)}
 for _,mutate:=range []func(*EVMUpgradePlanReview){func(v *EVMUpgradePlanReview){v.UpgradeHeight=21},func(v *EVMUpgradePlanReview){v.SuccessorBinarySHA256=v.SourceBinarySHA256},func(v *EVMUpgradePlanReview){v.CheckpointAppHash=strings.Repeat("6",64)},func(v *EVMUpgradePlanReview){v.ChainID="mainnet"}}{
  bad:=p;mutate(&bad);if e=VerifyEVMUpgradeAcknowledgements(bad,pin,roster,acks);e==nil{t.Fatal("accepted changed plan")}
 }
 if e=VerifyEVMUpgradeAcknowledgements(p,pin,roster,acks[:3]);e==nil{t.Fatal("accepted missing acknowledgement")}
 bad:=append([]EVMUpgradeAcknowledgement(nil),acks...);bad[3]=bad[0]
 if e=VerifyEVMUpgradeAcknowledgements(p,pin,roster,bad);e==nil{t.Fatal("accepted duplicate acknowledgement")}
 bad[3]=acks[3];bad[3].Signature=append([]byte(nil),bad[3].Signature...);bad[3].Signature[0]^=1
 if e=VerifyEVMUpgradeAcknowledgements(p,pin,roster,bad);e==nil{t.Fatal("accepted invalid signature")}
 acks[0],acks[3]=acks[3],acks[0]
 if e=VerifyEVMUpgradeAcknowledgements(p,pin,roster,acks);e!=nil{t.Fatal(e)}
}
