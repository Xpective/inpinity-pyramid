package keeper

import (
 "context"
 "math/big"
 "strings"
 "sync"
 "sync/atomic"
 "testing"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
)

func TestNativeMintTicketScope(t *testing.T) {
 ctx:=sdk.Context{}.WithContext(context.Background()).WithChainID("review").WithBlockHeight(2)
 coins:=sdk.NewCoins(sdk.NewInt64Coin("uinpi",10))
 voucher:=sdk.NewCoins(sdk.NewInt64Coin("ibc/"+strings.Repeat("A",64),7))
 check:=NativeMintRestriction("review")
 require.Error(t,check(ctx,coins))
 require.Error(t,check(context.Background(),coins))
 require.Error(t,check(nil,coins))
 ticket,e:=newMintContext(ctx,mintNativeEmission,coins);require.NoError(t,e)
 require.Error(t,check(ticket,sdk.NewCoins(sdk.NewInt64Coin("uinpi",11))))
 require.Error(t,check(ticket.WithBlockHeight(3),coins))
 require.Error(t,check(ticket.WithChainID("other"),coins))
 require.Error(t,check(ticket,voucher))
 require.Error(t,check(ticket,sdk.Coins{{Denom:"uinpi"}}))
 require.Error(t,check(ticket,sdk.Coins{}))
 require.Error(t,NativeMintRestriction("other")(ticket,coins))
 require.NoError(t,check(ticket,coins))
 require.Error(t,check(ticket,coins))
 foreign:=sdk.NewCoins(sdk.NewInt64Coin("stake",1))
 for _,p:=range []mintPurpose{mintNativeEmission,mintIBCVoucher,0,99}{
  _,e=newMintContext(ctx,p,foreign);require.Error(t,e)
 }
 _,e=newMintContext(ctx,mintNativeEmission,voucher);require.Error(t,e)
 _,e=newMintContext(ctx,mintIBCVoucher,coins);require.Error(t,e)
 _,e=newMintContext(ctx.WithBlockHeight(0),mintNativeEmission,coins);require.Error(t,e)
 _,e=newMintContext(ctx.WithChainID(""),mintNativeEmission,coins);require.Error(t,e)
 _,e=newMintContext(ctx,mintNativeEmission,sdk.Coins{{Denom:"uinpi"}});require.Error(t,e)
 vt,e:=newMintContext(ctx,mintIBCVoucher,voucher);require.NoError(t,e)
 require.Error(t,check(vt,coins))
 require.NoError(t,check(vt,voucher))
 require.Error(t,check(vt,voucher))
}

func TestMintTicketImmutableAmountAndDenom(t *testing.T){
 ctx:=sdk.Context{}.WithContext(context.Background()).WithChainID("review").WithBlockHeight(2)
 check:=NativeMintRestriction("review")
 coins:=sdk.NewCoins(sdk.NewInt64Coin("uinpi",10))
 ticket,e:=newMintContext(ctx,mintNativeEmission,coins);require.NoError(t,e)
 // Both slice mutation and mutation of the SDK integer backing object
 // must leave the original authorization unchanged.
 coins[0].Amount.BigIntMut().SetInt64(11)
 require.Error(t,check(ticket,coins))
 coins[0]=sdk.NewInt64Coin("uinpi",12)
 require.Error(t,check(ticket,coins))
 coins[0].Amount.BigIntMut().Set(new(big.Int).Lsh(big.NewInt(1),256))
 require.Error(t,check(ticket,coins))
 _,e=newMintContext(ctx,mintNativeEmission,coins);require.Error(t,e)
 require.NoError(t,check(ticket,sdk.NewCoins(sdk.NewInt64Coin("uinpi",10))))
 d:="ibc/"+strings.Repeat("A",64)
 v:=sdk.NewCoins(sdk.NewInt64Coin(d,7))
 vt,e:=newMintContext(ctx,mintIBCVoucher,v);require.NoError(t,e)
 v[0].Denom="ibc/"+strings.Repeat("B",64)
 require.Error(t,check(vt,v))
 require.NoError(t,check(vt,sdk.NewCoins(sdk.NewInt64Coin(d,7))))
}

func TestMintTicketConcurrentConsumption(t *testing.T){
 // Exercise the ticket only, never concurrent SDK bank/state writes.
 ctx:=sdk.Context{}.WithContext(context.Background()).WithChainID("review").WithBlockHeight(2)
 coins:=sdk.NewCoins(sdk.NewInt64Coin("uinpi",10))
 ticket,e:=newMintContext(ctx,mintNativeEmission,coins);require.NoError(t,e)
 check:=NativeMintRestriction("review")
 var accepted atomic.Int32
 var wg sync.WaitGroup
 for i:=0;i<16;i++{
  wg.Add(1)
  go func(){defer wg.Done();if check(ticket,coins)==nil{accepted.Add(1)}}()
 }
 wg.Wait()
 require.Equal(t,int32(1),accepted.Load())
}
