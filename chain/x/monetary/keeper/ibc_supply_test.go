package keeper

import (
 "context"
 "fmt"
 "strings"
 "testing"

 sdkmath "cosmossdk.io/math"
 dbm "github.com/cosmos/cosmos-db"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 transfer "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
 "github.com/stretchr/testify/require"
)
func TestCanonicalIBCVoucherDenom(t *testing.T){
 for _,d:=range []string{"uinpi","stake","inpi","factory/abc/token","ibc/","ibc/"+strings.Repeat("a",64),"IBC/"+strings.Repeat("A",64),"ibc/"+strings.Repeat("G",64),"ibc/"+strings.Repeat("A",63)}{
  if voucherDenom(d){t.Fatalf("invalid voucher accepted: %s",d)}
 }
 if !voucherDenom("ibc/"+strings.Repeat("A1",32)){t.Fatal("canonical voucher rejected")}
}


// Fake writes share the actual SDK multistore cache used by the port.
// Other transfer methods are intentionally not implemented by this fixture.
type ibcDeltaFixture struct{
 transfer.BankKeeper
 bank fixtureBank
 fault string
 calls int
}
func(b *ibcDeltaFixture) GetSupply(c context.Context,d string)sdk.Coin{
 return sdk.NewCoin(d,b.bank.read(c,"ibc/supply/"+d))
}
func(b *ibcDeltaFixture) GetBalance(c context.Context,a sdk.AccAddress,d string)sdk.Coin{
 return sdk.NewCoin(d,b.bank.read(c,"ibc/balance/"+a.String()+"/"+d))
}
func(b *ibcDeltaFixture) set(c context.Context,d string,supply,balance sdkmath.Int){
 b.bank.write(c,"ibc/supply/"+d,supply)
 b.bank.write(c,"ibc/balance/"+authtypes.NewModuleAddress(transfer.ModuleName).String()+"/"+d,balance)
}
func(b *ibcDeltaFixture) delta(c context.Context,module string,coins sdk.Coins,mint bool)error{
 b.calls++
 d,n:=coins[0].Denom,coins[0].Amount
 addr:=authtypes.NewModuleAddress(module)
 supply,balance:=b.GetSupply(c,d).Amount,b.GetBalance(c,addr,d).Amount
 if mint{supply=supply.Add(n);balance=balance.Add(n)}else{supply=supply.Sub(n);balance=balance.Sub(n)}
 if b.fault=="balance"{balance=b.GetBalance(c,addr,d).Amount}
 b.set(c,d,supply,balance)
 if b.fault=="native-balance"{b.set(c,"uinpi",sdkmath.NewInt(100),sdkmath.NewInt(4))}
 if b.fault=="native-supply"{b.set(c,"uinpi",sdkmath.NewInt(101),sdkmath.NewInt(3))}
 if b.fault=="error"{return fmt.Errorf("injected bank failure")}
 return nil
}
func(b *ibcDeltaFixture) MintCoins(c context.Context,m string,v sdk.Coins)error{return b.delta(c,m,v,true)}
func(b *ibcDeltaFixture) BurnCoins(c context.Context,m string,v sdk.Coins)error{return b.delta(c,m,v,false)}

func TestIBCTransferSupplyAndModuleDelta(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 _,bank,ctx,_:=open(t,db,false)
 b:=&ibcDeltaFixture{bank:bank}
 port,e:=NewIBCTransferBank(b);require.NoError(t,e)
 d:="ibc/"+strings.Repeat("A",64)
 module:=transfer.ModuleName
 addr:=authtypes.NewModuleAddress(module)
 coin:=sdk.NewCoins(sdk.NewInt64Coin(d,1))
 b.set(ctx,"uinpi",sdkmath.NewInt(100),sdkmath.NewInt(3))
 max,ok:=sdkmath.NewIntFromString("115792089237316195423570985008687907853269984665640564039457584007913129639935");require.True(t,ok)
 b.set(ctx,d,max,max)
 // Burn at the SDK integer ceiling must not evaluate max+1.
 require.NoError(t,port.BurnCoins(ctx,module,coin))
 require.Equal(t,max.SubRaw(1),b.GetSupply(ctx,d).Amount)
 require.Equal(t,max.SubRaw(1),b.GetBalance(ctx,addr,d).Amount)
 require.NoError(t,port.MintCoins(ctx,module,coin))
 require.Equal(t,max,b.GetSupply(ctx,d).Amount)
 calls:=b.calls
 require.ErrorContains(t,port.MintCoins(ctx,module,coin),"overflow")
 require.Equal(t,calls,b.calls)
 require.Equal(t,max,b.GetSupply(ctx,d).Amount)
 b.set(ctx,d,sdkmath.NewInt(10),sdkmath.NewInt(5))
 for _,fault:=range []string{"balance","native-balance","native-supply","error"}{
  b.fault=fault
  for _,mint:=range []bool{true,false}{
   if mint{require.Error(t,port.MintCoins(ctx,module,coin))}else{require.Error(t,port.BurnCoins(ctx,module,coin))}
   require.Equal(t,sdkmath.NewInt(10),b.GetSupply(ctx,d).Amount)
   require.Equal(t,sdkmath.NewInt(5),b.GetBalance(ctx,addr,d).Amount)
   require.Equal(t,sdkmath.NewInt(100),b.GetSupply(ctx,"uinpi").Amount)
   require.Equal(t,sdkmath.NewInt(3),b.GetBalance(ctx,addr,"uinpi").Amount)
  }
 }
 b.fault=""
 calls=b.calls
 require.Error(t,port.BurnCoins(ctx,module,sdk.NewCoins(sdk.NewInt64Coin(d,6))))
 require.Error(t,port.MintCoins(ctx,module,sdk.Coins{{Denom:d}}))
 require.Equal(t,calls,b.calls)
 b.set(ctx,d,sdkmath.NewInt(5),sdkmath.NewInt(6))
 require.Error(t,port.MintCoins(ctx,module,coin))
 require.Equal(t,calls,b.calls)
}
