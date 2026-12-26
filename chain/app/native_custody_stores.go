package app

import (
	"encoding/hex"
	"fmt"
	"strings"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const (
	creatorReviewStore = "creator-claim-review"
	vaultReviewStore   = "vault-deposit-review"
	jointMovementStore = "joint_movement_review"
)

// One set of keys per App. Rarity uses the already registered Monetary
// store. Retain the existing database names and encoding on every reopen.
type nativeCustodyStores struct {
	citizen escrow.Keeper
	creator, vault, hybrid, movements *storetypes.KVStoreKey
}

// Called before Load only for the explicitly selected native review DB.
// Registration grants no transaction route, bank permission or genesis
// allocation. An existing ordinary DB would need a separate migration.
func (a *App) installNativeCustodyStores() error {
	n := a.nativeRelease
	if n == nil || !n.reviewCustody || n.network != nativeReleaseNetwork ||
		n.key == nil || n.key.Name() != money.ModuleName || a.nativeCustody != nil {
		return fmt.Errorf("invalid native custody assembly")
	}
	raw, err := hex.DecodeString(n.genesisPin)
	if err != nil || len(raw) != 32 || hex.EncodeToString(raw) != n.genesisPin ||
		n.genesisPin == strings.Repeat("0", 64) {
		return fmt.Errorf("native custody requires a canonical genesis pin")
	}
	key := storetypes.NewKVStoreKey(escrow.NativeFixtureStore)
	citizen, err := escrow.NewNativeFixture(key, a.BankKeeper, n.network)
	if err != nil {
		return err
	}
	stores := &nativeCustodyStores{
		citizen: citizen,
		creator: storetypes.NewKVStoreKey(creatorReviewStore),
		vault: storetypes.NewKVStoreKey(vaultReviewStore),
		hybrid: storetypes.NewKVStoreKey(money.NativeHybridOwnerReviewStore),
		movements: storetypes.NewKVStoreKey(jointMovementStore),
	}
	for _, k := range []*storetypes.KVStoreKey{key, stores.creator, stores.vault, stores.hybrid, stores.movements} {
		if err := a.RegisterStores(k); err != nil {
			return fmt.Errorf("register native custody store %s: %w", k.Name(), err)
		}
	}
	a.BankKeeper.AppendSendRestriction(stores.observeFlow)
	a.nativeCustody = stores
	return nil
}
