//go:build rarity_service

package app

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type jointFlowAudit struct {
	dir string
	start, previous, head monetary.NativeFlowAnchor
	prior, last money.BlockSettlement
	priorBalances map[string]string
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
	id := monetary.NativeCheckpointIdentity{ChainID: ctx.ChainID(), GenesisHash: a.nativeRelease.genesisPin,
		StateHeight: commit.Version, AppHash: hex.EncodeToString(commit.Hash)}
	end, err := nativeFlowCursor(read([]byte(nativeFlowHead)))
	require.NoError(t, err)
	if f.balances == nil {
		f.dir = t.TempDir()
		require.NoError(t, os.Chmod(f.dir, 0700))
		f.start = monetary.NativeFlowAnchor{State: id, Cursor: end, Head: id.AppHash}
		f.head = f.start
	} else {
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
		segment, err := a.CollectCommittedNativeFlow(context.Background(), f.head, id)
		require.NoError(t, err)
		require.Equal(t, monetary.NativeFlowSegment{Start: f.head, End: id, Cursor: end, Rows: rows}, segment)
		// Independently build the page from the already proven fixture rows.
		wantPage, err := monetary.ReviewNativeFlowPages(f.head, id, end, func() (monetary.NativeFlowPage, error) {
			return monetary.NativeFlowPage{Identity: id, Cursor: f.cursor, Rows: rows, Final: true}, nil
		})
		require.NoError(t, err)
		gotPage, err := a.ReviewCommittedNativeFlowPages(context.Background(), f.head, id)
		require.NoError(t, err)
		require.Equal(t, wantPage, gotPage)
		cancelled, cancel := context.WithCancel(context.Background())
		cancel()
		noPage, err := a.ReviewCommittedNativeFlowPages(cancelled, f.head, id)
		require.ErrorIs(t, err, context.Canceled)
		require.Empty(t, noPage)
		wrongRoot := id
		wrongRoot.AppHash = f.head.State.AppHash
		noPage, err = a.ReviewCommittedNativeFlowPages(context.Background(), f.head, wrongRoot)
		require.Error(t, err)
		require.Empty(t, noPage)
		partial, err := a.CollectCommittedNativeFlow(cancelled, f.head, id)
		require.ErrorIs(t, err, context.Canceled)
		require.Empty(t, partial)
		stale := f.head
		stale.State.StateHeight--
		partial, err = a.CollectCommittedNativeFlow(context.Background(), stale, id)
		require.Error(t, err)
		require.Empty(t, partial)
		stale = f.head
		stale.Cursor = end + 1
		partial, err = a.CollectCommittedNativeFlow(context.Background(), stale, id)
		require.Error(t, err)
		require.Empty(t, partial)
		var proofs NativeFlowBurnProofs
		if now.Height == 118 {
			burn, evidence := jointBurnProof(t, a, ctx, segment, f.last, now)
			proofs = evidence
			segment.Burns = []monetary.NativeFlowBurn{burn}
			_, err := ArchiveNativeFlow(f.dir, segment, f.last, now, f.balances, balances)
			require.ErrorContains(t, err, "burn proofs required")
			require.ErrorContains(t, reconcileNativeFlow(f.last, now, f.balances, balances, f.cursor, end, rows), "unattributed")
		}
		check := func(r []nativeFlowRow) error {
			return reconcileNativeFlow(f.last, now, f.balances, balances, f.cursor, end, r, segment.Burns...)
		}
		require.NoError(t, check(rows), "bank flow H%d", now.Height)
		require.NotEmpty(t, rows)
		require.ErrorContains(t, check(rows[1:]), "incomplete bank flow window")
		bad := append([]nativeFlowRow(nil), rows...)
		for _, units := range []string{"0", "01", "+1", "-1", "1_0", "1.0", " 1", "115792089237316195423570985008687907853269984665640564039457584007913129639936"} {
			bad[0].Units = units
			require.ErrorContains(t, check(bad), "bank flow amount")
		}
		bad[0] = rows[0]
		bad[0].Sequence++
		require.ErrorContains(t, check(bad), "bank flow position")
		bad[0] = rows[0]
		bad[0].To = "0000000000000000000000000000000000000000"
		require.ErrorContains(t, check(bad), "balance mismatch")
		save := func(s monetary.NativeFlowSegment) (monetary.NativeFlowAnchor, error) {
			if len(s.Burns) > 0 {
				return ArchiveNativeFlowWithBurns(f.dir, s, f.last, now, f.balances, balances, proofs)
			}
			return ArchiveNativeFlow(f.dir, s, f.last, now, f.balances, balances)
		}
		rejected := segment
		rejected.Rows = bad
		empty, err := save(rejected)
		require.ErrorContains(t, err, "balance mismatch")
		require.Empty(t, empty)
		started := time.Now()
		next, err := save(segment)
		require.NoError(t, err)
		saveTime := time.Since(started)
		_, err = save(segment)
		require.Error(t, err, "immutable segment")
		retry := func(evidence NativeFlowBurnProofs) (monetary.NativeFlowAnchor, error) {
			return a.ResumeCommittedNativeFlow(context.Background(), f.dir, f.head, id, f.last, now,
				f.balances, balances, segment.Burns, evidence)
		}
		if len(segment.Burns) != 0 {
			missing, err := retry(NativeFlowBurnProofs{})
			require.Error(t, err)
			require.Empty(t, missing)
		}
		resumed, err := retry(proofs)
		require.NoError(t, err)
		require.Equal(t, next, resumed)
		reopened, err := monetary.OpenNativeFlowSegment(f.dir, next)
		require.NoError(t, err)
		require.Equal(t, segment, reopened)
		require.NoError(t, check(reopened.Rows))
		require.NoError(t, monetary.VerifyNativeFlowHistory(f.dir, f.start, next))
		f.previous, f.head = f.head, resumed
		// Local diagnostic only. No timing or memory samples enter state.
		bench := testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if err := check(rows); err != nil {
					b.Fatal(err)
				}
			}
		})
		require.Positive(t, bench.N)
		t.Logf("FLOW_PERF height=%d rows=%d accounts=%d samples=%d ns_per_op=%d bytes_per_op=%d allocs_per_op=%d archive_us=%d",
			now.Height, len(rows), len(balances), bench.N, bench.NsPerOp(), bench.AllocedBytesPerOp(), bench.AllocsPerOp(), saveTime.Microseconds())
		t.Logf("bank flow H%d: %d sends, %d fees, %d positive balances", now.Height, len(rows), len(receipts), len(balances))
	}
	f.prior, f.priorBalances = f.last, f.balances
	f.last, f.balances, f.cursor = now, balances, end
}

// Simulate loss of the latest external head after segment publication.
// These two reopen points have no external burns.
func (f *jointFlowAudit) resumeReopened(t *testing.T, a *App, ctx sdk.Context) {
	t.Helper()
	id, bank, _ := provenFixtureInventory(t, a, ctx, a.nativeRelease.genesisPin)
	k, err := money.New(a.nativeRelease.key, a.BankKeeper, a.nativeRelease.monetaryConfig())
	require.NoError(t, err)
	now, err := k.VerifyBlockSettlement(ctx)
	require.NoError(t, err)
	got, err := a.ResumeCommittedNativeFlow(context.Background(), f.dir, f.previous, id,
		f.prior, now, f.priorBalances, bank.Balances, nil, NativeFlowBurnProofs{})
	require.NoError(t, err)
	require.Equal(t, f.head, got)
	require.NoError(t, monetary.VerifyNativeFlowHistory(f.dir, f.start, got))
}
