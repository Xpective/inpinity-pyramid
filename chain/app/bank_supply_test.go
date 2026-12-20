package app

import (
	"fmt"
	"testing"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
)

// Idea 212: include module accounts exactly once. Iterate both keyspaces so
// a missing denomination on either side cannot pass the comparison.
func checkBankTotals(balances, supply sdk.Coins) error {
	if !balances.Equal(supply) {
		return fmt.Errorf("account balances %s differ from bank supply %s", balances, supply)
	}
	return nil
}

func assertBankSupply(t *testing.T, instance *App) {
	t.Helper()
	ctx := instance.NewUncachedContext(true, cmtproto.Header{Height: instance.LastBlockHeight()})
	var balances, supply sdk.Coins
	instance.BankKeeper.IterateAllBalances(ctx, func(_ sdk.AccAddress, c sdk.Coin) bool {
		balances = balances.Add(c)
		return false
	})
	instance.BankKeeper.IterateTotalSupply(ctx, func(c sdk.Coin) bool {
		supply = supply.Add(c)
		return false
	})
	require.True(t, supply.AmountOf(sdk.DefaultBondDenom).IsPositive(), "empty bond supply")
	require.NoError(t, checkBankTotals(balances, supply), "bank invariant at %d", instance.LastBlockHeight())
}

func TestBankSupplyDetectsDrift(t *testing.T) {
	balances := sdk.NewCoins(sdk.NewInt64Coin("stake", 100), sdk.NewInt64Coin("other", 5))
	require.NoError(t, checkBankTotals(balances, balances))
	for _, supply := range []sdk.Coins{
		sdk.NewCoins(sdk.NewInt64Coin("stake", 100)),
		sdk.NewCoins(sdk.NewInt64Coin("stake", 99), sdk.NewInt64Coin("other", 6)),
		balances.Add(sdk.NewInt64Coin("third", 1)),
	} {
		require.Error(t, checkBankTotals(balances, supply))
	}
}
