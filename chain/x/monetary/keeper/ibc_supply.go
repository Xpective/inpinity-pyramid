package keeper

import (
 "context"
 "encoding/hex"
 "fmt"
 "strings"

 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 sdkmath "cosmossdk.io/math"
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
 GetBalance(context.Context,sdk.AccAddress,string) sdk.Coin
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

func validIBCSupplyPair(supply,balance sdkmath.Int)bool{
 return !supply.IsNil()&&!balance.IsNil()&&!supply.IsNegative()&&!balance.IsNegative()&&!balance.GT(supply)
}

func (b IBCTransferBank) change(c context.Context,module string,coins sdk.Coins,mint bool)error{
 if module!=transfer.ModuleName||len(coins)!=1||coins[0].Amount.IsNil()||
  !coins.IsValid()||!voucherDenom(coins[0].Denom)||!coins[0].Amount.IsPositive(){
  return fmt.Errorf("IBC supply firewall: only positive canonical transfer vouchers")
 }
 // Nested cache also works in simulations and rolls back underlying bank
 // failure or delta mismatch. No direct ledger mutation for foreign assets.
 ctx:=sdk.UnwrapSDKContext(c)
 cache,write:=ctx.CacheContext()
 coin:=coins[0]
 addr:=authtypes.NewModuleAddress(module)
 native:=b.supply.GetSupply(cache,"uinpi").Amount
 nativeBalance:=b.supply.GetBalance(cache,addr,"uinpi").Amount
 before:=b.supply.GetSupply(cache,coin.Denom).Amount
 balance:=b.supply.GetBalance(cache,addr,coin.Denom).Amount
 if !validIBCSupplyPair(native,nativeBalance)||!validIBCSupplyPair(before,balance){
  return fmt.Errorf("IBC invalid initial supply or module balance")
 }
 var expected,expectedBalance sdkmath.Int
 var err error
 if mint {
  // Compute bounded expectations before any bank write. Never calculate
  // a mint delta on the burn path: a valid burn at max supply must work.
  expected,err=before.SafeAdd(coin.Amount);if err!=nil{return fmt.Errorf("IBC voucher supply overflow: %w",err)}
  expectedBalance,err=balance.SafeAdd(coin.Amount);if err!=nil{return fmt.Errorf("IBC voucher balance overflow: %w",err)}
  ticket,e:=newMintContext(cache,mintIBCVoucher,coins);if e!=nil{return e}
  err=b.BankKeeper.MintCoins(ticket,module,coins)
 }else{
  if before.LT(coin.Amount)||balance.LT(coin.Amount){return fmt.Errorf("IBC voucher supply or module balance insufficient")}
  expected=before.Sub(coin.Amount)
  expectedBalance=balance.Sub(coin.Amount)
  err=b.BankKeeper.BurnCoins(cache,module,coins)
 }
 if err!=nil{return err}
 nativeAfter:=b.supply.GetSupply(cache,"uinpi").Amount
 nativeBalanceAfter:=b.supply.GetBalance(cache,addr,"uinpi").Amount
 after:=b.supply.GetSupply(cache,coin.Denom).Amount
 balanceAfter:=b.supply.GetBalance(cache,addr,coin.Denom).Amount
 if !validIBCSupplyPair(nativeAfter,nativeBalanceAfter)||!validIBCSupplyPair(after,balanceAfter)||
  !nativeAfter.Equal(native)||!nativeBalanceAfter.Equal(nativeBalance)||
  !after.Equal(expected)||!balanceAfter.Equal(expectedBalance){
  return fmt.Errorf("IBC native or voucher supply/balance delta mismatch")
 }
 write();return nil
}
func (b IBCTransferBank) MintCoins(c context.Context,module string,coins sdk.Coins)error{
 return b.change(c,module,coins,true)
}
func (b IBCTransferBank) BurnCoins(c context.Context,module string,coins sdk.Coins)error{
 return b.change(c,module,coins,false)
}
