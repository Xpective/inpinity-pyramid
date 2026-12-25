package keeper

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// Exactly two committed states surrounding the private scheduled upgrade.
// Proof values and claimed root are not trusted inputs.
type EVMMigrationBoundaryPoint struct {
 Height int64
 Version uint64
 Root string
 First,Following json.RawMessage
 Monetary MonetaryStateProof
 Vault,Journal,Binding,Profile MonetaryStateValue
}
type EVMMigrationBoundaryVerified struct {
 GenesisSHA256,Owner,BeforeAppHash,AfterAppHash,PrincipalUnits string
 UpgradeHeight int64
 BeforeVersion,AfterVersion uint64
 FixedGenesisQuorumVerified,MonetaryMembershipsVerified,CitizenPrincipalPreserved bool
 IndependentOperatorsAuthenticated,ProductionAuthorized bool
}

// VerifyNativeEVMMigrationBoundary proves consecutive V1/V2 state
// memberships and preservation of one selected principal. It does NOT
// prove absence of every legacy key, all claims, operator independence,
// upgrade handler authorization or a complete EVM state migration.
func VerifyNativeEVMMigrationBoundary(genesis []byte,pin,ownerHex string,height int64,points []EVMMigrationBoundaryPoint)(EVMMigrationBoundaryVerified,error){
 var out EVMMigrationBoundaryVerified
 if len(genesis)==0||len(genesis)>64*1024*1024{return out,fmt.Errorf("migration genesis size")}
 sum:=sha256.Sum256(genesis);if hex.EncodeToString(sum[:])!=pin{return out,fmt.Errorf("migration genesis pin")}
 owner,e:=hex.DecodeString(ownerHex)
 if e!=nil||len(owner)!=20||hex.EncodeToString(owner)!=ownerHex||bytes.Equal(owner,make([]byte,20))||height<3||height==int64(1<<63-1)||len(points)!=2{return out,fmt.Errorf("migration boundary scope")}
 profile,history,binding,vault,_,e:=escrow.UniqueProofKeys(sdk.AccAddress(owner));if e!=nil{return out,e}
 chain:="inpinity-native-release-review"
 var previousHeader,previousJournal []byte
 var previous BlockSettlement
 for i,p:=range points{
  if p.Height!=height-1+int64(i)||p.Version!=uint64(i+1){return out,fmt.Errorf("migration boundary height or schema")}
  h,n,e:=verifyFixedEVMHeaderPair(genesis,chain,p.First,p.Following);if e!=nil{return out,e}
  if h.Height!=p.Height||p.Root!=hex.EncodeToString(n.AppHash){return out,fmt.Errorf("migration boundary root")}
  if i==1&&!bytes.Equal(previousHeader,h.Hash()){return out,fmt.Errorf("migration boundary header continuity")}
  s,e:=VerifyNativeMonetaryMembershipsVersion(n.AppHash,Config{ChainID:chain,Denom:lock.NativeDenom,Root:GenesisRoot,StartHeight:2},p.Height,p.Version,p.Monetary);if e!=nil{return out,e}
  for _,row:=range []struct{store string;key []byte;value MonetaryStateValue;max int}{
   {escrow.NativeFixtureStore,profile,p.Profile,128},
   {escrow.NativeFixtureStore,history,p.Journal,8*lock.NativeHistoryLimit},
   {escrow.NativeFixtureStore,binding,p.Binding,20},
   {banktypes.StoreKey,vault,p.Vault,1024},
  }{if e=monetaryMembership(n.AppHash,row.store,row.key,row.value,row.max);e!=nil{return out,e}}
  if string(p.Profile.Value)!=chain||!bytes.Equal(p.Binding.Value,owner){return out,fmt.Errorf("migration Citizen identity")}
  // The selected funded fixture may still be maturing, not eligible.
  _,b,e:=lock.NativeHistory(ownerHex,p.Journal.Value,h.Time.Unix())
  if e!=nil||b.Citizen!=lock.Minimum{return out,fmt.Errorf("migration Citizen journal")}
  held,e:=banktypes.BalanceValueCodec.Decode(p.Vault.Value);if e!=nil{return out,e}
  if held.IsNil()||!held.Equal(escrow.NativeDeposit().Amount)||s.ActualSupply.LT(held){return out,fmt.Errorf("migration principal coverage")}
  if i==1{
   if !bytes.Equal(previousJournal,p.Journal.Value)||s.Ordinal!=previous.Ordinal+1||!s.ExternalBurned.Equal(previous.ExternalBurned)||p.Root==points[0].Root{return out,fmt.Errorf("migration continuity")}
  }
  previousHeader=bytes.Clone(n.Hash());previousJournal=bytes.Clone(p.Journal.Value);previous=s
 }
 return EVMMigrationBoundaryVerified{GenesisSHA256:pin,Owner:ownerHex,BeforeAppHash:points[0].Root,AfterAppHash:points[1].Root,PrincipalUnits:lock.NativeDepositUnits,UpgradeHeight:height,BeforeVersion:1,AfterVersion:2,FixedGenesisQuorumVerified:true,MonetaryMembershipsVerified:true,CitizenPrincipalPreserved:true},nil
}
