package app

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"sort"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Local review limits, not consensus parameters. Count every scanned
// coin, including other denominations, and bound retained proof payloads.
const (
	nativeReviewScanLimit = 65536
	nativeReviewPayloadLimit = 32 << 20
)

type custodyCollectionBudget struct {
	scanned int
	remaining int
}

func (b *custodyCollectionBudget) visit() bool {
	if b.scanned >= nativeReviewScanLimit {
		return false
	}
	b.scanned++
	return true
}

func (b *custodyCollectionBudget) charge(size int) error {
	if size <= 0 || size > b.remaining {
		return fmt.Errorf("native custody proof payload limit")
	}
	b.remaining -= size
	return nil
}

// NativeCustodyProfile is trusted local wiring, never decoded from an RPC.
// The app owns the Citizen reader and verifies the exact journal keys.
type NativeCustodyProfile struct {
	Bindings money.NativeCustodyBindings
	Policy monetary.LiquidityPolicyManifest
	PolicyPin string
	Accounts monetary.NativeVaultAccounts
	Ordinal uint64
}

// ReviewCommittedNativeCustody runs outside consensus on an idle pinned
// native app, between commit and the next block. The host serializes access,
// supplies the authenticated block time, identity, roster and expected pin.
// A local commit is not a network finality proof. No stores are mounted here.
func (a *App) ReviewCommittedNativeCustody(ctx context.Context, header cmtproto.Header,
	id monetary.NativeCheckpointIdentity, sources []monetary.NativeCustodySource,
	pin string, profile NativeCustodyProfile) (monetary.NativeCheckpointReview, error) {
	var empty monetary.NativeCheckpointReview
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	n := a.nativeRelease
	if n == nil || n.key == nil || n.genesisPin == "" || n.genesisPin != id.GenesisHash ||
		n.network != id.ChainID || header.ChainID != id.ChainID || header.Height != id.StateHeight ||
		header.Time.IsZero() || id.StateHeight < 1 || len(sources) != 5 || a.nativeCustody == nil {
		return empty, fmt.Errorf("native custody profile or header mismatch")
	}
	b := profile.Bindings
	if b.CreatorStore != a.nativeCustody.creator || b.VaultStore != a.nativeCustody.vault {
		return empty, fmt.Errorf("native custody store bindings")
	}
	current := func() bool {
		commit := a.LastCommitID()
		return commit.Version == id.StateHeight && hex.EncodeToString(commit.Hash) == id.AppHash
	}
	if !current() {
		return empty, fmt.Errorf("native custody commit mismatch")
	}
	view := a.NewUncachedContext(false, header)
	k, err := money.New(n.key, a.BankKeeper, n.monetaryConfig())
	if err != nil {
		return empty, err
	}
	budget := custodyCollectionBudget{remaining: nativeReviewPayloadLimit}
	read := a.nativeProofReader(ctx, id, &budget, current)
	var proof money.NativeJournalEvidence
	if proof.Creator, err = read(b.CreatorStore.Name(), []byte("journal")); err != nil {
		return empty, err
	}
	if proof.Vault, err = read(b.VaultStore.Name(), []byte("journal")); err != nil {
		return empty, err
	}
	hybrid := money.NativeHybridOwningReader{Policy: profile.Policy, PolicyPin: profile.PolicyPin,
		Accounts: profile.Accounts, Ordinal: profile.Ordinal}
	if hybrid.Row, err = read(money.NativeHybridOwnerReviewStore, money.NativeHybridOwnerReviewKey()); err != nil {
		return empty, err
	}
	_, supplyKey, _, err := money.NativeMonetaryProofKeys()
	if err != nil {
		return empty, err
	}
	hybrid.Bank = money.NativeBankEvidence{Identity: id, Accounts: make(map[string]money.MonetaryStateValue)}
	if hybrid.Bank.Supply, err = read(banktypes.StoreKey, supplyKey); err != nil {
		return empty, err
	}
	// The scan selects keys only. The keeper verifies all amounts and the
	// positive-balance sum against the independently proven supply.
	var addresses []string
	var truncated bool
	a.BankKeeper.IterateAllBalances(view, func(addr sdk.AccAddress, coin sdk.Coin) bool {
		if !budget.visit() {
			truncated = true
			return true
		}
		if coin.Denom == lock.NativeDenom && coin.Amount.IsPositive() {
			addresses = append(addresses, hex.EncodeToString(addr))
		}
		return ctx.Err() != nil || len(addresses) > money.NativeCustodyAccountLimit
	})
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	if truncated {
		return empty, fmt.Errorf("native custody balance scan limit")
	}
	if len(addresses) == 0 || len(addresses) > money.NativeCustodyAccountLimit {
		return empty, fmt.Errorf("native custody bank inventory size")
	}
	sort.Strings(addresses)
	for i, addr := range addresses {
		if i > 0 && addr == addresses[i-1] {
			return empty, fmt.Errorf("duplicate native custody account")
		}
		key, err := money.NativeCustodyBankKey(addr)
		if err != nil {
			return empty, err
		}
		row, err := read(banktypes.StoreKey, key)
		if err != nil {
			return empty, err
		}
		hybrid.Bank.Accounts[addr] = row
	}
	proof.Liquidity = hybrid
	review, err := k.ReviewNativeJournalCustody(view, a.nativeCustody.citizen, id, sources, pin, b, proof)
	if err != nil {
		return empty, err
	}
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	if !current() {
		return empty, fmt.Errorf("native custody commit changed")
	}
	return review, nil
}

// ReviewSignedNativeCustody authenticates the latest local commit before
// collecting proofs. The host supplies a retained anchor, clock policy,
// expected checkpoint pin and local bindings independently of the peer.
// As with ReviewCommittedNativeCustody, serialize access to the pinned app.
// This read-only operation never advances the host's trust anchor.
func (a *App) ReviewSignedNativeCustody(ctx context.Context, anchor money.DynamicHeaderAnchor,
	policy money.DynamicHeaderPolicy, steps []money.DynamicHeaderStep,
	sources []monetary.NativeCustodySource, pin string, profile NativeCustodyProfile) (monetary.NativeCheckpointReview, error) {
	var empty monetary.NativeCheckpointReview
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	n := a.nativeRelease
	if n == nil || n.key == nil || n.genesisPin == "" || n.genesisPin != anchor.GenesisHash ||
		n.network != anchor.ChainID || a.nativeCustody == nil || len(sources) != 5 {
		return empty, fmt.Errorf("signed custody scope mismatch")
	}
	commit := a.LastCommitID()
	id, err := money.VerifyDynamicHeaderWindow(anchor, policy, commit.Version, steps)
	if err != nil {
		return empty, fmt.Errorf("signed custody window: %w", err)
	}
	if id.AppHash != hex.EncodeToString(commit.Hash) {
		return empty, fmt.Errorf("signed custody root mismatch")
	}
	// The verifier requires at least two consecutive headers. H+1 carries
	// the post-H root, while the execution context must use H's timestamp.
	h := steps[len(steps)-2].Header
	header := cmtproto.Header{Height: h.Height, ChainID: h.ChainID, Time: h.Time}
	return a.ReviewCommittedNativeCustody(ctx, header, id, sources, pin, profile)
}

func (a *App) nativeProofReader(ctx context.Context, id monetary.NativeCheckpointIdentity,
	budget *custodyCollectionBudget, current func() bool) func(string, []byte) (money.MonetaryStateValue, error) {
	return func(store string, key []byte) (money.MonetaryStateValue, error) {
		var zero money.MonetaryStateValue
		if err := ctx.Err(); err != nil {
			return zero, err
		}
		if !current() {
			return zero, fmt.Errorf("native custody commit changed")
		}
		q, err := a.Query(ctx, &abci.RequestQuery{Path: "/store/"+store+"/key",
			Data: key, Height: id.StateHeight, Prove: true})
		if err != nil {
			return zero, err
		}
		if q == nil || q.Code != 0 || q.Height != id.StateHeight || !bytes.Equal(q.Key, key) || q.ProofOps == nil || len(q.ProofOps.Ops) != 2 {
			return zero, fmt.Errorf("missing committed custody proof for %s", store)
		}
		// Check before retaining the response. Query itself may allocate
		// transient buffers, so this is not a process memory guarantee.
		if err := budget.charge(len(q.Key)); err != nil {
			return zero, err
		}
		if err := budget.charge(len(q.Value)); err != nil {
			return zero, err
		}
		for _, op := range q.ProofOps.Ops {
			if err := budget.charge(len(op.Data)); err != nil {
				return zero, err
			}
			if len(op.Key) > 256 || len(op.Type) > 256 {
				return zero, fmt.Errorf("native custody proof metadata limit")
			}
			if n := len(op.Key)+len(op.Type); n != 0 {
				if err := budget.charge(n); err != nil {
					return zero, err
				}
			}
		}
		return money.MonetaryStateValue{Key: q.Key, Value: q.Value, Proof: q.ProofOps}, nil
	}
}
