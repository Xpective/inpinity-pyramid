package app

import (
	"bytes"
	"context"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
)

// Exercise actual IAVL/multistore membership against the signed custody
// fixture's committed state. This is not a remote light-client test.
func checkCitizenUniqueProof(t *testing.T, a *App, k escrow.Keeper, owner sdk.AccAddress, at time.Time, qualified bool) {
	t.Helper()
	height := a.LastBlockHeight()
	h := escrow.UniqueProofHead{ChainID: restoreChain, GenesisHash: strings.Repeat("a", 64), StateHeight: height, HeaderHeight: height + 1, BlockTime: at.Unix(), AppHash: bytes.Clone(a.LastCommitID().Hash)}
	read := func(store string, key []byte) escrow.UniqueStateValue {
		r, e := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/" + store + "/key", Data: key, Height: height, Prove: true})
		require.NoError(t, e)
		require.Zero(t, r.Code, r.Log)
		require.Equal(t, height, r.Height)
		return escrow.UniqueStateValue{Key: r.Key, Value: r.Value, Proof: r.ProofOps}
	}
	profile, history, binding, vault, supply, e := escrow.UniqueProofKeys(owner)
	require.NoError(t, e)
	p := escrow.UniqueStateProof{Profile: read(escrow.NativeFixtureStore, profile), History: read(escrow.NativeFixtureStore, history), Binding: read(escrow.NativeFixtureStore, binding), Vault: read(banktypes.StoreKey, vault), Supply: read(banktypes.StoreKey, supply)}
	v, e := escrow.VerifyUniqueState(h, owner, p)
	if !qualified {
		require.Error(t, e)
		return
	}
	require.NoError(t, e)
	ctx, e := a.CreateQueryContext(height, false)
	require.NoError(t, e)
	expected, e := k.ReviewUniqueAccess(ctx.WithChainID(restoreChain).WithBlockHeight(height).WithBlockTime(at), owner)
	require.NoError(t, e)
	require.Equal(t, expected, v)
	out, e := escrow.VerifyUniqueGatewayView(h, owner, p)
	require.NoError(t, e)
	require.Len(t, out, 10)
	require.Equal(t, hex.EncodeToString(h.AppHash), out["app_hash"])
	require.Equal(t, true, out["eligible"])
	wrong := h
	wrong.AppHash = bytes.Clone(h.AppHash)
	wrong.AppHash[0] ^= 1
	_, e = escrow.VerifyUniqueState(wrong, owner, p)
	require.Error(t, e)
	wrong = h
	wrong.HeaderHeight = h.StateHeight
	_, e = escrow.VerifyUniqueState(wrong, owner, p)
	require.Error(t, e)
	altered := p
	altered.History.Value = bytes.Clone(p.History.Value)
	altered.History.Value[0] ^= 1
	_, e = escrow.VerifyUniqueState(h, owner, altered)
	require.Error(t, e)
	altered = p
	altered.Vault = p.Supply
	_, e = escrow.VerifyUniqueState(h, owner, altered)
	require.Error(t, e)
}
