package keeper

import(
 "bytes"
 "encoding/json"
 "fmt"

 sdkmath "cosmossdk.io/math"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// VerifyBurnPassportMembership checks a selected positive historical V2
// passport against the exact owning key, current proven monetary counters
// and the scheduled issuance at the historical ordinal. The caller
// independently authenticates the root, store identity and operation ID.
// Legacy records, zero-burn no-ops and unproven receipts are not admitted.
// This is not a full AuditBurns interval scan or upstream burn authorization.
func VerifyBurnPassportMembership(root []byte,store string,c Config,height int64,version uint64,ledger MonetaryStateProof,operationID string,row MonetaryStateValue)(BurnPassport,error){
 var empty BurnPassport
 if !validBurnID(operationID){return empty,fmt.Errorf("burn operation ID")}
 settlement,err:=verifyNativeMonetaryMembershipsAtStore(root,store,c,height,version,ledger);if err!=nil{return empty,err}
 if err=monetaryMembership(root,store,[]byte(burnPrefix+operationID),row,4096);err!=nil{return empty,err}
 var p BurnPassport
 if err=json.Unmarshal(row.Value,&p);err!=nil{return empty,err}
 raw,err:=json.Marshal(p);if err!=nil||!bytes.Equal(raw,row.Value){return empty,fmt.Errorf("noncanonical burn passport")}
 if p.Schema!=BurnPassportSchema||p.OperationID!=operationID||p.Chain!=c.ChainID||p.Root!=c.Root||p.Denom!=c.Denom||
  !validBurnKind(p.Kind)||p.Height<c.StartHeight||p.Height>height||p.Ordinal!=uint64(p.Height-c.StartHeight)+1||p.Ordinal>settlement.Ordinal{return empty,fmt.Errorf("burn passport scope")}
 for _,n:=range []sdkmath.Int{p.Amount,p.SupplyBefore,p.SupplyAfter,p.Gross,p.ExternalBefore,p.ExternalAfter}{
  if n.IsNil()||n.IsNegative()||n.GT(settlement.Gross){return empty,fmt.Errorf("burn passport amount")}
 }
 if !p.Amount.IsPositive()||p.SupplyBefore.GT(p.Gross)||p.Amount.GT(p.SupplyBefore)||
  !p.SupplyBefore.Sub(p.Amount).Equal(p.SupplyAfter)||!p.ExternalAfter.Sub(p.ExternalBefore).Equal(p.Amount)||
  p.ExternalAfter.GT(settlement.ExternalBurned){return empty,fmt.Errorf("burn passport delta")}
 var state State
 if version==1{err=json.Unmarshal(ledger.Ledger.Value,&state)}else{var env stateEnvelope;err=json.Unmarshal(ledger.Ledger.Value,&env);state=env.State}
 if err!=nil{return empty,err}
 projected:=monetary.Project(p.Ordinal,state.Genesis.BigInt())
 gross,regular:=amount(projected.Gross),amount(projected.Burned)
 if !p.Gross.Equal(gross)||p.ExternalBefore.GT(gross.Sub(regular))||!gross.Sub(regular).Sub(p.ExternalBefore).Equal(p.SupplyBefore){return empty,fmt.Errorf("burn passport historical accounting")}
 return p,nil
}
