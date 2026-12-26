//go:build rarity_service

package app

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"

	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type jointFlowAudit struct {
	last money.BlockSettlement
	balances map[string]string
	cursor uint64
}

func (f *jointFlowAudit) check(t *testing.T, a *App, ctx sdk.Context, balances map[string]string, fees []jointFeeReceipt) {
	t.Helper()
	commit := a.LastCommitID()
	require.Equal(t, ctx.BlockHeight(), commit.Version)
	read := func(key []byte) []byte {
		t.Helper()
		q, err := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+jointMovementStore+"/key",
			Data: key, Height: commit.Version, Prove: true})
		require.NoError(t, err)
		require.Zero(t, q.Code, q.Log)
		require.Equal(t, commit.Version, q.Height)
		row := money.MonetaryStateValue{Key: q.Key, Value: q.Value, Proof: q.ProofOps}
		require.NoError(t, money.VerifyReviewMembership(commit.Hash, jointMovementStore, key, row))
		return q.Value
	}
	k, err := money.New(a.nativeRelease.key, a.BankKeeper, a.nativeRelease.monetaryConfig())
	require.NoError(t, err)
	now, err := k.VerifyBlockSettlement(ctx)
	require.NoError(t, err)
	end, err := nativeFlowCursor(read([]byte(nativeFlowHead)))
	require.NoError(t, err)
	if f.balances != nil {
		require.GreaterOrEqual(t, end, f.cursor)
		require.LessOrEqual(t, end-f.cursor, uint64(nativeFlowWindow))
		collector := hex.EncodeToString(authtypes.NewModuleAddress(authtypes.FeeCollectorName))
		var receipts []jointFeeReceipt
		var rows []nativeFlowRow
		for i := f.cursor; i < end; i++ {
			var row nativeFlowRow
			require.NoError(t, json.Unmarshal(read(nativeFlowKey(i+1)), &row))
			rows = append(rows, row)
			if row.To == collector {
				receipts = append(receipts, jointFeeReceipt{row.Tx, row.From, row.Units})
			}
		}
		require.Equal(t, fees, receipts)
		check := func(r []nativeFlowRow) error {
			return reconcileNativeFlow(f.last, now, f.balances, balances, f.cursor, end, r)
		}
		require.NoError(t, check(rows), "bank flow H%d", now.Height)
		require.NotEmpty(t, rows)
		require.ErrorContains(t, check(rows[1:]), "incomplete bank flow window")
		bad := append([]nativeFlowRow(nil), rows...)
		bad[0].Sequence++
		require.ErrorContains(t, check(bad), "bank flow position")
		bad[0] = rows[0]
		bad[0].To = "0000000000000000000000000000000000000000"
		require.ErrorContains(t, check(bad), "balance mismatch")
		t.Logf("bank flow H%d: %d sends, %d fees, %d positive balances", now.Height, len(rows), len(receipts), len(balances))
	}
	f.last, f.balances, f.cursor = now, balances, end
}
