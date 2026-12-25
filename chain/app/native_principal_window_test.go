package app

import (
	"context"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Keep the local commit anchors and account names separately. Query all
// values and their proofs afresh, including after the database restore.
type principalWindowFixture struct {
	anchors []money.PrincipalAnchor
	accounts [][]string
}

func (w *principalWindowFixture) capture(point monetary.NativeCheckpointReview, pin string, unix int64) {
	w.anchors = append(w.anchors, money.PrincipalAnchor{Identity: point.BankIdentity, Unix: unix, Pin: pin})
	var names []string
	for address := range point.State.Bank.Balances {
		names = append(names, address)
	}
	w.accounts = append(w.accounts, names)
}

func (w principalWindowFixture) verify(t *testing.T, a *App, owner, other sdk.AccAddress) {
	t.Helper()
	require.Len(t, w.anchors, 8)
	profile, history, binding, _, _, err := escrow.UniqueProofKeys(owner)
	require.NoError(t, err)
	_, supply, _, err := money.NativeMonetaryProofKeys()
	require.NoError(t, err)
	frames := make([]money.PrincipalEvidence, len(w.anchors))
	for i, anchor := range w.anchors {
		height := anchor.Identity.StateHeight
		require.Equal(t, int64(25+i), height)
		read := func(store string, key []byte) money.MonetaryStateValue {
			t.Helper()
			r, e := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+store+"/key", Height: height, Data: key, Prove: true})
			require.NoError(t, e)
			require.Zero(t, r.Code, r.Log)
			require.Equal(t, height, r.Height)
			return money.MonetaryStateValue{Key: r.Key, Value: r.Value, Proof: r.ProofOps}
		}
		bank := money.NativeBankEvidence{Identity: anchor.Identity, Supply: read(banktypes.StoreKey, supply), Accounts: map[string]money.MonetaryStateValue{}}
		for _, address := range w.accounts[i] {
			key, e := money.NativeCustodyBankKey(address)
			require.NoError(t, e)
			bank.Accounts[address] = read(banktypes.StoreKey, key)
		}
		frames[i] = money.PrincipalEvidence{Bank: bank, Profile: read(escrow.NativeFixtureStore, profile),
			History: read(escrow.NativeFixtureStore, history), Binding: read(escrow.NativeFixtureStore, binding)}
	}
	require.NoError(t, money.VerifyPrincipalWindow(owner, w.anchors, frames))
	require.Error(t, money.VerifyPrincipalWindow(other, w.anchors, frames))
	require.Error(t, money.VerifyPrincipalWindow(owner, w.anchors, frames[:7]))
	skipped := append([]money.PrincipalAnchor(nil), w.anchors...)
	skipped[4] = skipped[5]
	require.Error(t, money.VerifyPrincipalWindow(owner, skipped, frames))
	wrongTime := append([]money.PrincipalAnchor(nil), w.anchors...)
	wrongTime[4].Unix++
	require.ErrorContains(t, money.VerifyPrincipalWindow(owner, wrongTime, frames), "event time")
	bad := append([]money.PrincipalEvidence(nil), frames...)
	bad[4].History = frames[3].History
	require.Error(t, money.VerifyPrincipalWindow(owner, w.anchors, bad))
	bad[4] = frames[4]
	bad[6].Binding.Value = other
	require.Error(t, money.VerifyPrincipalWindow(owner, w.anchors, bad))
	require.NoError(t, money.VerifyPrincipalWindow(owner, w.anchors, frames))
	t.Log("Citizen H25-H32 bank and escrow proofs: lock, rejected refund, release, relock verified")
}
