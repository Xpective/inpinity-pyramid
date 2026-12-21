package monetary

import (
 "encoding/json"
 "testing"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
)

// Verify actual SDK wide integers and Coin JSON, not a configured native denom,
// staking power reduction, F1 distribution or production bank migration.
func TestSDKNativeWideAmounts(t *testing.T) {
 for _, raw := range []string{"0","1","999999999999999999","1000000000000000000","100000000000000000000","100000000000000000000000000000"} {
  amount,ok:=sdkmath.NewIntFromString(raw)
  if !ok{t.Fatal("SDK cannot parse",raw)}
  coin:=sdk.NewCoin("fixture",amount)
  data,err:=json.Marshal(coin);if err!=nil{t.Fatal(err)}
  var restored sdk.Coin
  if err=json.Unmarshal(data,&restored);err!=nil{t.Fatal(err)}
  if restored.Denom!="fixture"||!restored.Amount.Equal(amount)||restored.Amount.String()!=raw{t.Fatal("SDK roundtrip",raw)}
  var fields map[string]string
  if err=json.Unmarshal(data,&fields);err!=nil||fields["amount"]!=raw{t.Fatal("SDK JSON decimal string",raw)}
 }
 cap,ok:=sdkmath.NewIntFromString(capUnits.String());if !ok{t.Fatal("cap")}
 reduction,ok:=sdkmath.NewIntFromString(unit.String());if !ok{t.Fatal("reduction")}
 if cap.Quo(reduction).String()!="100000000000"{t.Fatal("power candidate")}
 if !sdkmath.OneInt().Quo(reduction).IsZero(){t.Fatal("small stake must round down")}
}
