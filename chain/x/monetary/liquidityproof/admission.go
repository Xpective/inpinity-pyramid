package liquidityproof

import (
 "fmt"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Admit combines the three committed memberships with signed observation
// admission. The AppHash and identity MUST be selected by a trusted caller
// (e.g. after verifying the pinned signed successor). The root is not
// acquired from the submitted evidence. It is not a market-price oracle.
func Admit(root []byte,id Identity,p Evidence,previous monetary.LiquidityRiskReview,
 o monetary.LiquidityObservation,sigs []monetary.LiquidityObservationSignature,
 roster monetary.LiquidityObservationRoster,rosterPin string)(monetary.LiquidityRiskReview,error){
 snapshot,err:=Verify(root,id,p)
 if err!=nil{return previous,err}
 pin,err:=monetary.LiquiditySnapshotPin(snapshot)
 if err!=nil{return previous,err}
 expected:=monetary.LiquidityObservationContext{
  ChainID:id.ChainID,GenesisHash:id.GenesisHash,PolicyHash:id.PolicyHash,
  PoolID:Pool,BaseDenom:Base,QuoteDenom:Quote,SnapshotHash:pin,
  RosterHash:rosterPin,EndOrdinal:id.Ordinal,
 }
 if o.Context!=expected{return previous,fmt.Errorf("observation and committed state mismatch")}
 return previous.Admit(o,sigs,roster,rosterPin,expected,snapshot)
}
