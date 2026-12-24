package policy

import (
 "fmt"
 "math/big"
 "regexp"
)

const FundingAllocationVersion = "inpinity.creator.funding-allocation.v1"

var launchFundingUnitsPattern = regexp.MustCompile(`^[1-9][0-9]{0,77}$`)

// NativeFundingAllocation is a candidate reference to one complete,
// independently verified native transfer. No splitting or external chain
// allocation is supported here. The host must derive TransferIndex from
// canonical execution evidence, not from caller-controlled log numbering.
type NativeFundingAllocation struct {
 ChainID, GenesisHash, TxHash string
 MsgIndex, TransferIndex uint64
 Source, Destination, Denom, Units string
 Height uint64
}

// FundingAllocationID deliberately excludes mutable interpretation,
// amount, project, approval and signature. Re-attesting the same transfer
// cannot create a new consumption key. A transfer reference is not proof.
func FundingAllocationID(a NativeFundingAllocation) (string,error) {
 if !originChainPattern.MatchString(a.ChainID)||!originDigest(a.GenesisHash)||!originDigest(a.TxHash){
  return "",fmt.Errorf("invalid funding transfer identity")
 }
 return launchHash(FundingAllocationVersion,struct{
  ChainID,GenesisHash,TxHash string
  MsgIndex,TransferIndex uint64
 }{a.ChainID,a.GenesisHash,a.TxHash,a.MsgIndex,a.TransferIndex})
}

// ReviewNativeFundingAllocation checks consistency with an independently
// reconstructed transfer and launch intent. Expected destination and minimum
// must come from an approved host policy, not from the project owner.
// No settlement, finality, authorization consumption or balance read occurs.
func ReviewNativeFundingAllocation(expected, candidate NativeFundingAllocation, intent LaunchIntent, destination, minimum string, height uint64) error {
 if err:=MatchLaunchIntent(intent,intent,height);err!=nil{return err}
 id,err:=FundingAllocationID(expected);if err!=nil{return err}
 o:=intent.Terms.Origin
 if expected!=candidate||id!=intent.FundingRef||expected.ChainID!=o.ChainID||expected.GenesisHash!=o.GenesisHash||
  expected.Source!=o.Owner||!originOwnerPattern.MatchString(destination)||destination==o.Owner||
  expected.Destination!=destination||expected.Denom!="uinpi"||expected.Height<o.Height||expected.Height>height{
  return fmt.Errorf("funding allocation context mismatch")
 }
 parse:=func(s string)(*big.Int,error){
  if !launchFundingUnitsPattern.MatchString(s){return nil,fmt.Errorf("invalid funding amount")}
  n,ok:=new(big.Int).SetString(s,10);if !ok||n.BitLen()>256{return nil,fmt.Errorf("funding amount overflow")}
  return n,nil
 }
 n,err:=parse(expected.Units);if err!=nil{return err}
 min,err:=parse(minimum);if err!=nil{return err}
 if n.Cmp(min)<0{return fmt.Errorf("insufficient funding allocation")}
 return nil
}
