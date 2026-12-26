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

// NativeCustodyProfile is trusted local wiring, never decoded from an RPC.
// Supply mounted store keys and the Citizen keeper for this App instance.
type NativeCustodyProfile struct {
	Citizen money.CitizenEconomicReview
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
		header.Time.IsZero() || id.StateHeight < 1 || len(sources) != 5 || profile.Citizen == nil {
		return empty, fmt.Errorf("native custody profile or header mismatch")
	}
	b := profile.Bindings
	if b.CreatorStore == nil || b.VaultStore == nil || b.CreatorStore.Name() == b.VaultStore.Name() {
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
	read := func(store string, key []byte) (money.MonetaryStateValue, error) {
		var zero money.MonetaryStateValue
		if err := ctx.Err(); err != nil {
			return zero, err
		}
		q, err := a.Query(ctx, &abci.RequestQuery{Path: "/store/"+store+"/key",
			Data: key, Height: id.StateHeight, Prove: true})
		if err != nil {
			return zero, err
		}
		if q == nil || q.Code != 0 || q.Height != id.StateHeight || !bytes.Equal(q.Key, key) || q.ProofOps == nil {
			return zero, fmt.Errorf("missing committed custody proof for %s", store)
		}
		return money.MonetaryStateValue{Key: q.Key, Value: q.Value, Proof: q.ProofOps}, nil
	}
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
	a.BankKeeper.IterateAllBalances(view, func(addr sdk.AccAddress, coin sdk.Coin) bool {
		if coin.Denom == lock.NativeDenom && coin.Amount.IsPositive() {
			addresses = append(addresses, hex.EncodeToString(addr))
		}
		return ctx.Err() != nil || len(addresses) > money.NativeCustodyAccountLimit
	})
	if err := ctx.Err(); err != nil {
		return empty, err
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
	review, err := k.ReviewNativeJournalCustody(view, profile.Citizen, id, sources, pin, b, proof)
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
