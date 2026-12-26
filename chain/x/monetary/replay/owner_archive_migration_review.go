package replay

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "reflect"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Independently retained binding between a complete economic checkpoint
// and the dedicated owner archive. This is not a consensus membership
// proof that the archive was produced by the chain.
type OwnerArchiveCheckpoint struct{
 CheckpointPin string
 Scope OwnerHistoryScope
 First,Latest OwnerGenerationAnchor
}

func OwnerArchiveCheckpointPin(p monetary.NativeCheckpointReview,b OwnerArchiveCheckpoint)(string,error){
 if err:=monetary.VerifyNativeCheckpoint(p,p.BankIdentity,b.CheckpointPin);err!=nil{return "",err}
 if !ownerHistoryScope(b.Scope)||b.Scope.Chain!=p.BankIdentity.ChainID||hex.EncodeToString(b.Scope.Genesis[:])!=p.BankIdentity.GenesisHash||
  b.First.Seal==(Hash{})||b.Latest.Seal==(Hash{})||b.First.Count>b.Latest.Count{return "",fmt.Errorf("owner archive checkpoint scope")}
 raw,err:=json.Marshal(b);if err!=nil{return "",err}
 h:=sha256.Sum256(append([]byte("inpinity.owner-archive.checkpoint.review.v1\x00"),raw...))
 return hex.EncodeToString(h[:]),nil
}

// ReviewOwnerArchiveMigration is a narrow no-economic-change,
// same-height migration rehearsal. Host authenticates all four retained
// checkpoint/archive pins and capability commitments independently.
// Verify both complete copies and retain identical archive identities,
// payloads and signed envelopes. No custody relocation or pruning.
func ReviewOwnerArchiveMigration(sourceDir,successorDir string,source,successor monetary.NativeCheckpointReview,expected monetary.NativeUpgradeExpectation,sourceCapabilities,successorCapabilities string,before,after OwnerArchiveCheckpoint,beforePin,afterPin string,anchors []OwnerGenerationAnchor)error{
 if err:=monetary.ReviewNativeUpgrade(source,successor,expected,sourceCapabilities,successorCapabilities);err!=nil{return err}
 a,err:=OwnerArchiveCheckpointPin(source,before);if err!=nil||a!=beforePin{return fmt.Errorf("source owner archive checkpoint pin")}
 b,err:=OwnerArchiveCheckpointPin(successor,after);if err!=nil||b!=afterPin{return fmt.Errorf("successor owner archive checkpoint pin")}
 if !sameOwnerScope(before.Scope,after.Scope)||before.First!=after.First||before.Latest!=after.Latest{return fmt.Errorf("owner archive migration changed anchors")}
 old,oldArchive,oldRows,err:=RecoverOwnerGenerationChain(sourceDir,before.Scope,anchors,before.First,before.Latest);if err!=nil{return err}
 next,nextArchive,nextRows,err:=RecoverOwnerGenerationChain(successorDir,after.Scope,anchors,after.First,after.Latest);if err!=nil{return err}
 if oldArchive.Root()!=nextArchive.Root()||!reflect.DeepEqual(old,next)||!reflect.DeepEqual(oldRows,nextRows){return fmt.Errorf("owner archive migration data mismatch")}
 return nil
}
