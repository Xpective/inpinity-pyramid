//go:build rarity_service

package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	cmtversion "github.com/cometbft/cometbft/proto/tendermint/version"
	cmttypes "github.com/cometbft/cometbft/types"
	"github.com/cometbft/cometbft/version"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Synthetic validator quorum over the actual local SDK root. This is a
// separate trust fixture for each review, including database reopens.
func checkSignedCustody(t *testing.T, a *App, at time.Time, id monetary.NativeCheckpointIdentity,
	sources []monetary.NativeCustodySource, pin string, profile NativeCustodyProfile,
	want monetary.NativeCheckpointReview) {
	t.Helper()
	keys := make(map[string]cmttypes.PrivValidator)
	var validators []*cmttypes.Validator
	for i := 0; i < 4; i++ {
		key := cmttypes.NewMockPV()
		pub, err := key.GetPubKey()
		require.NoError(t, err)
		keys[string(pub.Address())] = key
		validators = append(validators, cmttypes.NewValidator(pub, 1))
	}
	set := cmttypes.NewValidatorSet(validators)
	var signers []cmttypes.PrivValidator
	for _, v := range set.Validators {
		signers = append(signers, keys[string(v.Address)])
	}
	step := func(height int64, stamp time.Time, root []byte, prior *cmttypes.SignedHeader) money.DynamicHeaderStep {
		h := &cmttypes.Header{
			Version: cmtversion.Consensus{Block: version.BlockProtocol},
			ChainID: id.ChainID, Height: height, Time: stamp, AppHash: root,
			ValidatorsHash: set.Hash(), NextValidatorsHash: set.Hash(), ProposerAddress: set.Proposer.Address,
		}
		if prior != nil {
			h.LastBlockID, h.LastCommitHash = prior.Commit.BlockID, prior.Commit.Hash()
		}
		parts := sha256.Sum256(h.Hash())
		block := cmttypes.BlockID{Hash: h.Hash(), PartSetHeader: cmttypes.PartSetHeader{Total: 1, Hash: parts[:]}}
		votes := cmttypes.NewVoteSet(id.ChainID, height, 0, cmtproto.PrecommitType, set)
		commit, err := cmttypes.MakeExtCommit(block, height, 0, votes, signers, stamp, false)
		require.NoError(t, err)
		return money.DynamicHeaderStep{Header: &cmttypes.SignedHeader{Header: h, Commit: commit.ToCommit()}, Validators: set.Validators}
	}
	root, err := hex.DecodeString(id.AppHash)
	require.NoError(t, err)
	other := sha256.Sum256([]byte("unrelated state"))
	first := step(id.StateHeight, at, other[:], nil)
	last := step(id.StateHeight+1, at.Add(time.Second), root, first.Header)
	window := []money.DynamicHeaderStep{first, last}
	anchor := money.DynamicHeaderAnchor{ChainID: id.ChainID, GenesisHash: id.GenesisHash,
		Height: id.StateHeight, HeaderHash: hex.EncodeToString(first.Header.Hash())}
	policy := money.DynamicHeaderPolicy{AsOf: at.Add(2*time.Second), TrustPeriod: time.Hour,
		UnbondingPeriod: 24*time.Hour, MaxClockDrift: time.Second, MinStateHeight: id.StateHeight}
	ctx := context.Background()
	got, err := a.ReviewSignedNativeCustody(ctx, anchor, policy, window, sources, pin, profile)
	require.NoError(t, err)
	require.Equal(t, want, got)
	reject := func(trust money.DynamicHeaderAnchor, p money.DynamicHeaderPolicy, steps []money.DynamicHeaderStep, digest, reason string) {
		t.Helper()
		bad, err := a.ReviewSignedNativeCustody(ctx, trust, p, steps, sources, digest, profile)
		require.ErrorContains(t, err, reason)
		require.Empty(t, bad)
	}
	wrong := anchor
	wrong.GenesisHash = strings.Repeat("0", 64)
	reject(wrong, policy, window, pin, "signed custody scope")
	reject(anchor, policy, window[:1], pin, "signed custody window")
	stale := policy
	stale.MinStateHeight++
	reject(anchor, stale, window, pin, "signed custody window")
	expired := policy
	expired.AsOf = at.Add(2*time.Hour)
	reject(anchor, expired, window, pin, "signed custody window")
	// Even a valid quorum over a different H+1 root cannot authorize local state.
	foreign := step(id.StateHeight+1, at.Add(time.Second), other[:], first.Header)
	reject(anchor, policy, []money.DynamicHeaderStep{first, foreign}, pin, "signed custody root mismatch")
	bad, err := a.ReviewSignedNativeCustody(ctx, anchor, policy, window, sources, strings.Repeat("0", 64), profile)
	require.Error(t, err)
	require.Empty(t, bad)
	for i := range last.Header.Commit.Signatures {
		last.Header.Commit.Signatures[i].Signature[0] ^= 1
	}
	reject(anchor, policy, window, pin, "signed custody window")
}
