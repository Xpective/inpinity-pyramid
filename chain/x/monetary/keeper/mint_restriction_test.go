package keeper

import (
 "context"
 "testing"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
)

func TestNativeMintTicketScope(t *testing.T) {
 ctx:=sdk.Context{}.WithContext(context.Background()).WithChainID("review").WithBlockHeight(2)
 coins:=sdk.NewCoins(sdk.NewInt64Coin("uinpi",10))
 check:=NativeMintRestriction("review")
 require.Error(t,check(ctx,coins))
 ticket:=mintContext(ctx,coins)
 require.Error(t,check(ticket,sdk.NewCoins(sdk.NewInt64Coin("uinpi",11))))
 require.Error(t,check(ticket.WithBlockHeight(3),coins))
 require.Error(t,check(ticket.WithChainID("other"),coins))
 require.NoError(t,check(ticket,coins))
 require.Error(t,check(ticket,coins))
 foreign:=sdk.NewCoins(sdk.NewInt64Coin("stake",1))
 require.Error(t,check(mintContext(ctx,foreign),foreign))
 voucher:=sdk.NewCoins(sdk.NewInt64Coin("ibc/AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",7))
 require.NoError(t,check(mintContext(ctx,voucher),voucher))
}
