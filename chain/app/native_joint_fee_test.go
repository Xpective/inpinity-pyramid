//go:build rarity_service

package app

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"

	sdkmath "cosmossdk.io/math"
	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// One receipt list per block, separate from sponsor credits. Ante writes
// survive failed message execution but disappear on sequence rejection.
type jointFeeReceipt struct {
	Tx, Payer, Units string
}

type jointFeeAudit struct {
	flow jointFlowAudit
	before sdkmath.Int
	signers map[string]string
	expected map[int64][]jointFeeReceipt
	paid, failed, replayed int
}

func feeReviewKey(h int64) []byte {
	return []byte(fmt.Sprintf("fees/%020d", h))
}

func (j *jointMovements) installFeeAudit(a *App) {
	collector := authtypes.NewModuleAddress(authtypes.FeeCollectorName)
	a.BankKeeper.AppendSendRestriction(func(call context.Context, from, to sdk.AccAddress, coins sdk.Coins) (sdk.AccAddress, error) {
		if !to.Equals(collector) {
			return to, nil
		}
		ctx := sdk.UnwrapSDKContext(call)
		if len(ctx.TxBytes()) == 0 || len(coins) != 1 || coins[0].Denom != "uinpi" || !coins[0].Amount.IsPositive() {
			return nil, fmt.Errorf("unexpected fee collector credit")
		}
		store := ctx.KVStore(j.key)
		key := feeReviewKey(ctx.BlockHeight())
		var rows []jointFeeReceipt
		if raw := store.Get(key); raw != nil {
			if len(raw) > 32768 || json.Unmarshal(raw, &rows) != nil || len(rows) >= 64 {
				return nil, fmt.Errorf("invalid fee receipt prefix")
			}
			canonical, err := json.Marshal(rows)
			if err != nil || !bytes.Equal(raw, canonical) {
				return nil, fmt.Errorf("noncanonical fee receipts")
			}
		}
		rows = append(rows, jointFeeReceipt{vaultTxPin(ctx.TxBytes()), hex.EncodeToString(from), coins[0].Amount.String()})
		raw, err := json.Marshal(rows)
		if err != nil {
			return nil, err
		}
		store.Set(key, raw)
		return to, nil
	})
}

func (f *jointFeeAudit) prove(t *testing.T, a *App, h int64) {
	t.Helper()
	commit := a.LastCommitID()
	key := feeReviewKey(h)
	q, err := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+jointMovementStore+"/key",
		Data: key, Height: commit.Version, Prove: true})
	require.NoError(t, err)
	require.Zero(t, q.Code, q.Log)
	require.Equal(t, commit.Version, q.Height)
	row := money.MonetaryStateValue{Key: q.Key, Value: q.Value, Proof: q.ProofOps}
	require.NoError(t, money.VerifyReviewMembership(commit.Hash, jointMovementStore, key, row))
	expected, err := json.Marshal(f.expected[h])
	require.NoError(t, err)
	require.Equal(t, string(expected), string(q.Value), "fee receipts H%d", h)
	require.Error(t, money.VerifyReviewMembership(commit.Hash, jointMovementStore, feeReviewKey(h+1), row))
}

func (f *jointFeeAudit) check(t *testing.T, a *App, ctx sdk.Context, genesis string, fee sdkmath.Int,
	txs [][]byte, results []*abci.ExecTxResult, events []abci.Event) {
	t.Helper()
	h := ctx.BlockHeight()
	// The two known stale sequences fail before delivery. Every other
	// transaction in this fixed schedule pays, including failed messages.
	for i, raw := range txs {
		out := results[i]
		if (h == 114 && i == 4) || (h == 115 && i == 2) {
			require.NotZero(t, out.Code)
			require.Contains(t, out.Log, "sequence")
			f.replayed++
			continue
		}
		hash := vaultTxPin(raw)
		payer := f.signers[hash]
		require.NotEmpty(t, payer)
		f.expected[h] = append(f.expected[h], jointFeeReceipt{hash, payer, fee.String()})
		f.paid++
		if out.Code != 0 {
			f.failed++
		}
	}
	if len(txs) > 0 {
		f.prove(t, a, h)
	}
	id, bank, _ := provenFixtureInventory(t, a, ctx, genesis)
	f.flow.check(t, a, ctx, bank.Balances, f.expected[h])
	collector := authtypes.NewModuleAddress(authtypes.FeeCollectorName)
	distribution := authtypes.NewModuleAddress(distrtypes.ModuleName)
	balance := func(addr sdk.AccAddress) string {
		if n := bank.Balances[hex.EncodeToString(addr)]; n != "" {
			return n
		}
		return "0"
	}
	current := fee.MulRaw(int64(len(f.expected[h])))
	previous := fee.MulRaw(int64(len(f.expected[h-1])))
	require.Equal(t, current.String(), balance(collector), "collector H%d", h)
	// The distribution account also receives the current validator
	// allocation. Authenticate the separate marker before reconciling.
	k, err := money.New(a.nativeRelease.key, a.BankKeeper, a.nativeRelease.monetaryConfig())
	require.NoError(t, err)
	ordinal := uint64(h - a.nativeRelease.monetaryConfig().StartHeight + 1)
	reward, err := k.ValidatorRewardAllocated(ctx, ordinal)
	require.NoError(t, err)
	key := []byte(fmt.Sprintf("validator-reward/v1/%020d", ordinal))
	q, err := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+money.ModuleName+"/key", Data: key, Height: id.StateHeight, Prove: true})
	require.NoError(t, err)
	require.Zero(t, q.Code, q.Log)
	require.Equal(t, id.StateHeight, q.Height)
	require.NoError(t, money.VerifyReviewMembership(a.LastCommitID().Hash, money.ModuleName, key,
		money.MonetaryStateValue{Key: q.Key, Value: q.Value, Proof: q.ProofOps}))
	require.Equal(t, reward.String(), string(q.Value))
	require.Equal(t, f.before.Add(reward).Add(previous).String(), balance(distribution), "distribution H%d", h)
	var sweeps int
	for _, event := range events {
		if event.Type != "transfer" {
			continue
		}
		fields := map[string]string{}
		for _, attr := range event.Attributes {
			fields[attr.Key] = attr.Value
		}
		if fields["sender"] != collector.String() || fields["amount"] == "" {
			continue
		}
		sweeps++
		move := monetary.EVMNativeTransfer{From: hex.EncodeToString(collector), To: hex.EncodeToString(distribution), Amount: previous.String()}
		require.NoError(t, money.ReviewNativeSendEvents(&abci.ExecTxResult{Events: []abci.Event{event}}, []monetary.EVMNativeTransfer{move}))
	}
	require.Equal(t, previous.IsPositive(), sweeps == 1)
	require.LessOrEqual(t, sweeps, 1)
	t.Logf("fees H%d charged=%s swept=%s validator allocation=%s", h, current, previous, reward)
}
