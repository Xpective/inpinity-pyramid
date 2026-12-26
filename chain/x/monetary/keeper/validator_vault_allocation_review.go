package keeper

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// ValidatorVaultAllocationReview proves the ALREADY DISTRIBUTED validator
// reward and computes a hypothetical vault ceiling using existing policy.
// It cannot be passed as authorization to a bank writer or as funding.
type ValidatorVaultAllocationReview struct {
 Identity monetary.NativeCheckpointIdentity
 Ordinal uint64
 SourceID string
 Distributed string
 Plan monetary.LiquiditySeedReview
 FundingAuthorized bool
}

// VerifyNativeValidatorVaultAllocation authenticates adjacent ledger,
// supply, rarity and exact allocation marker memberships under the host's
// retained roots. The current native profile distributes the whole share.
// The marker is evidence of that completed allocation, NOT evidence of a
// new vault transfer. RemainingCapacity is an externally selected planning
// input. A separately authorized actual debit/credit and ordinal cursor
// are mandatory before any future funding state change.
func VerifyNativeValidatorVaultAllocation(c Config,before,after monetary.NativeCheckpointIdentity,beforeVersion,afterVersion uint64,prior,next MonetaryStateProof,allocation MonetaryStateValue,remainingCapacity string)(ValidatorVaultAllocationReview,error){
 var empty ValidatorVaultAllocationReview
 if before.ChainID!=c.ChainID||after.ChainID!=before.ChainID||after.GenesisHash!=before.GenesisHash||
  !validBurnID(before.GenesisHash)||before.GenesisHash==fmt.Sprintf("%064d",0)||after.StateHeight<3||
  before.StateHeight!=after.StateHeight-1||before.AppHash==after.AppHash{return empty,fmt.Errorf("validator funding checkpoint continuity")}
 root:=func(s string)([]byte,error){
  b,e:=hex.DecodeString(s)
  if e!=nil||len(b)!=32||hex.EncodeToString(b)!=s||s==fmt.Sprintf("%064d",0){return nil,fmt.Errorf("validator funding root")}
  return b,nil
 }
 a,err:=root(before.AppHash);if err!=nil{return empty,err}
 b,err:=root(after.AppHash);if err!=nil{return empty,err}
 start,err:=VerifyNativeMonetaryMembershipsVersion(a,c,before.StateHeight,beforeVersion,prior);if err!=nil{return empty,err}
 finish,err:=VerifyNativeMonetaryMembershipsVersion(b,c,after.StateHeight,afterVersion,next);if err!=nil{return empty,err}
 if finish.Ordinal!=start.Ordinal+1||finish.Gross.LT(start.Gross){return empty,fmt.Errorf("validator funding ordinal")}
 gross:=finish.Gross.Sub(start.Gross)
 scheduled:=amount(monetary.Split(gross.BigInt())["validators"])
 key:=[]byte(fmt.Sprintf("validator-reward/v1/%020d",finish.Ordinal))
 if err=monetaryMembership(b,ModuleName,key,allocation,1024);err!=nil{return empty,err}
 if string(allocation.Value)!=scheduled.String(){return empty,fmt.Errorf("validator allocation amount mismatch")}
 plan,err:=monetary.ReviewLiquiditySeed(gross.String(),scheduled.String(),remainingCapacity,false);if err!=nil{return empty,err}
 raw,err:=json.Marshal(struct{Chain,Genesis string;Ordinal uint64}{c.ChainID,after.GenesisHash,finish.Ordinal});if err!=nil{return empty,err}
 pin:=sha256.Sum256(append([]byte("inpinity.validator-allocation.source.review.v1\x00"),raw...))
 return ValidatorVaultAllocationReview{Identity:after,Ordinal:finish.Ordinal,SourceID:hex.EncodeToString(pin[:]),Distributed:scheduled.String(),Plan:plan,FundingAuthorized:false},nil
}
