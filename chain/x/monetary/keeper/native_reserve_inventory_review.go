package keeper

import(
 "encoding/hex"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// NativeReserveInventory is an observation of the existing six Monetary
// buckets, not a Vault funding record or an entitlement. The validator
// bucket is NOT evidence that its planned five-percent diversion occurred.
type NativeReserveInventory struct{
 Identity monetary.NativeCheckpointIdentity
 Balances map[string]string
 RarityHeld string
}

// ReviewNativeReserveInventory reconciles actual owning keeper balances
// with an independently authenticated complete bank inventory at the same
// committed identity. The caller authenticates root and context; no new
// module account, reward split or payment authorization.
func(k Keeper) ReviewNativeReserveInventory(ctx sdk.Context,id monetary.NativeCheckpointIdentity,p monetary.NativeCheckpointReview,pin string)(NativeReserveInventory,error){
 var empty NativeReserveInventory
 if ctx.ChainID()!=id.ChainID||ctx.BlockHeight()!=id.StateHeight{return empty,fmt.Errorf("reserve context mismatch")}
 if err:=monetary.VerifyNativeCheckpoint(p,id,pin);err!=nil{return empty,err}
 state,err:=k.VerifyBlockSettlement(ctx);if err!=nil{return empty,err}
 if state.ActualSupply.String()!=p.State.Bank.Supply{return empty,fmt.Errorf("reserve supply mismatch")}
 out:=NativeReserveInventory{Identity:id,Balances:map[string]string{},RarityHeld:state.RarityHeld.String()}
 for _,bucket:=range buckets{
  name:=ModuleName+"_"+bucket
  addr:=hex.EncodeToString(authtypes.NewModuleAddress(name))
  want:=k.balance(ctx,name).String()
  got:=p.State.Bank.Balances[addr];if got==""{got="0"}
  if got!=want{return empty,fmt.Errorf("reserve balance mismatch: %s",bucket)}
  out.Balances[bucket]=want
 }
 if err=k.VerifyRarityCustodyAt(ctx,id,p,pin);err!=nil{return empty,err}
 return out,nil
}
