package monetary

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "sort"
 "strings"
)

// StateHeight is the committed state height, not the following header height.
// The caller authenticates the AppHash independently (e.g. signed H+1 header).
// Equality and digest binding alone do not authenticate a chain or its state.
type NativeCheckpointIdentity struct {
 ChainID, GenesisHash, AppHash string
 StateHeight int64
}

type NativeCheckpointReview struct {
 BankIdentity, ClaimsIdentity NativeCheckpointIdentity
 State NativePrecompileSnapshot
}

func validCheckpointHash(s string) bool {
 return custodyStateHash.MatchString(s) && s != strings.Repeat("0",64)
}

// NativeCheckpointPin commits to the complete supplied observation in a
// canonical order. It is not a membership, non-membership or finality proof.
func NativeCheckpointPin(s NativeCheckpointReview)(string,error){
 id:=s.BankIdentity
 if id!=s.ClaimsIdentity||id.StateHeight<1||id.ChainID==""||len(id.ChainID)>128||
  !validCheckpointHash(id.GenesisHash)||!validCheckpointHash(id.AppHash)||!validCheckpointHash(s.State.ModuleStateHash){return "",fmt.Errorf("checkpoint identity mismatch")}
 if err:=ReviewNativeCustodyCoverage(s.State.Bank,s.State.Claims);err!=nil{return "",err}
 s.State.Claims=append([]NativeCustodyClaim{},s.State.Claims...)
 sort.Slice(s.State.Claims,func(i,j int)bool{return s.State.Claims[i].ID<s.State.Claims[j].ID})
 raw,err:=json.Marshal(s);if err!=nil{return "",err}
 sum:=sha256.Sum256(append([]byte("inpinity.native-checkpoint.review.v1\x00"),raw...))
 return hex.EncodeToString(sum[:]),nil
}

func VerifyNativeCheckpoint(s NativeCheckpointReview,expected NativeCheckpointIdentity,pin string)error{
 if s.BankIdentity!=expected||!validCheckpointHash(pin){return fmt.Errorf("unexpected checkpoint")}
 got,err:=NativeCheckpointPin(s);if err!=nil{return err}
 if got!=pin{return fmt.Errorf("checkpoint pin mismatch")};return nil
}

// ReviewNativeReservation evaluates a whole proposed batch against the same
// existing balance and claims. No claim is written or authorized; a runtime
// caller would need authenticated complete state and atomic check-and-write.
func ReviewNativeReservation(s NativeCheckpointReview,expected NativeCheckpointIdentity,pin string,proposed []NativeCustodyClaim)error{
 if err:=VerifyNativeCheckpoint(s,expected,pin);err!=nil{return err}
 if len(proposed)==0||len(proposed)>100000-len(s.State.Claims){return fmt.Errorf("reservation bound")}
 all:=append(append([]NativeCustodyClaim{},s.State.Claims...),proposed...)
 return ReviewNativeCustodyCoverage(s.State.Bank,all)
}

// NativeUpgradeExpectation is independently reviewed input for a no-economic-
// change migration rehearsal at the SAME committed height. A different AppHash
// and module digest are allowed only through the separately pinned successor.
// This review does not prove execution of a migration or grant activation.
type NativeUpgradeExpectation struct {
 Source, Successor NativeCheckpointIdentity
 SourcePin, SuccessorPin string
 SourceCapabilities, SuccessorCapabilities string
}

func ReviewNativeUpgrade(source,successor NativeCheckpointReview,expected NativeUpgradeExpectation,sourceCapabilities,successorCapabilities string)error{
 if expected.Source.ChainID!=expected.Successor.ChainID||expected.Source.GenesisHash!=expected.Successor.GenesisHash||expected.Source.StateHeight!=expected.Successor.StateHeight{return fmt.Errorf("upgrade boundary mismatch")}
 if !validCheckpointHash(expected.SourceCapabilities)||!validCheckpointHash(expected.SuccessorCapabilities)||sourceCapabilities!=expected.SourceCapabilities||successorCapabilities!=expected.SuccessorCapabilities{return fmt.Errorf("upgrade capability mismatch")}
 if err:=VerifyNativeCheckpoint(source,expected.Source,expected.SourcePin);err!=nil{return err}
 if err:=VerifyNativeCheckpoint(successor,expected.Successor,expected.SuccessorPin);err!=nil{return err}
 // Reuse static conservation and exact claim equality, allowing only the
 // separately reviewed module digest change. Economic migrations require
 // their own explicit reconciliation policy, not this narrow gate.
 after:=successor.State
 after.ModuleStateHash=source.State.ModuleStateHash
 return ReviewStaticNativePrecompile(source.State,after)
}
