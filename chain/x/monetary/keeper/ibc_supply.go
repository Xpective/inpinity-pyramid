package keeper

import (
 "context"
 "encoding/hex"
 "fmt"
 "strings"

 sdk "github.com/cosmos/cosmos-sdk/types"
 transfer "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
)

// IBCTransferBank is the restricted native-profile bank port for ICS-20.
// Only the exact IBC consumer interface is exposed. Native and other
// local coins can be transferred/escrowed, but the transfer module may
// mint or burn only canonical IBC voucher denoms. The IBC keeper remains
// responsible for trace, packet, channel, acknowledgement and proof checks.
type transferSupplyBank interface {
 transfer.BankKeeper
 GetSupply(context.Context,string) sdk.Coin
}
type IBCTransferBank struct {
 transfer.BankKeeper
 supply transferSupplyBank
}
var _ transfer.BankKeeper=IBCTransferBank{}

func NewIBCTransferBank(bank transferSupplyBank) (transfer.BankKeeper,error) {
 if bank==nil{return nil,fmt.Errorf("IBC bank unavailable")}
 return IBCTransferBank{BankKeeper:bank,supply:bank},nil
}

func voucherDenom(denom string) bool {
 if len(denom)!=68||!strings.HasPrefix(denom,"ibc/"){return false}
 hash:=denom[4:]
 decoded,err:=hex.DecodeString(hash)
 return err==nil&&len(decoded)==32&&hash==strings.ToUpper(hex.EncodeToString(decoded))
}

func (b IBCTransferBank) change(c context.Context,module string,coins sdk.Coins,mint bool)error{
 if module!=transfer.ModuleName||!coins.IsValid()||len(coins)!=1||
  !voucherDenom(coins[0].Denom)||!coins[0].Amount.IsPositive(){
  return fmt.Errorf("IBC supply firewall: only positive canonical transfer vouchers")
 }
 // Nested cache also works in simulations and rolls back underlying bank
 // failure or delta mismatch. No direct ledger mutation for foreign assets.
 ctx:=sdk.UnwrapSDKContext(c)
 cache,write:=ctx.CacheContext()
 coin:=coins[0]
 native:=b.supply.GetSupply(cache,"uinpi").Amount
 before:=b.supply.GetSupply(cache,coin.Denom).Amount
 expected:=before.Add(coin.Amount)
 var err error
 if mint {
  err=b.BankKeeper.MintCoins(mintContext(cache,coins),module,coins)
 }else{
  if before.LT(coin.Amount){return fmt.Errorf("IBC voucher supply insufficient")}
  expected=before.Sub(coin.Amount)
  err=b.BankKeeper.BurnCoins(cache,module,coins)
 }
 if err!=nil{return err}
 if !b.supply.GetSupply(cache,"uinpi").Amount.Equal(native)||
  !b.supply.GetSupply(cache,coin.Denom).Amount.Equal(expected){
  return fmt.Errorf("IBC native or voucher supply delta mismatch")
 }
 write();return nil
}
func (b IBCTransferBank) MintCoins(c context.Context,module string,coins sdk.Coins)error{
 return b.change(c,module,coins,true)
}
func (b IBCTransferBank) BurnCoins(c context.Context,module string,coins sdk.Coins)error{
 return b.change(c,module,coins,false)
}
