package store

import (
	"fmt"
	"reflect"

	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// ClaimFundedBlock joins the two fixture stores in a single SDK cache.
// Recheck the bank on every batch, including previously seen signers.
func (k Keeper) ClaimFundedBlock(ctx sdk.Context, deposits escrow.Keeper, batch []SignedClaim) error {
	if len(batch) == 0 || len(batch) > MaxClaimsPerBlock {
		return fmt.Errorf("invalid funded claim count")
	}
	cache, publish := ctx.CacheContext()
	g, err := k.Store.load(cache)
	if err != nil {
		return err
	}
	if g.Evidence.Locks == nil {
		g.Evidence.Locks = make(map[string]lock.History)
	}
	for _, item := range batch {
		if len(item.PublicKey) != 33 {
			return fmt.Errorf("invalid public key length")
		}
		pub := &secp256k1.PubKey{Key: item.PublicKey}
		h, err := deposits.Eligible(cache, sdk.AccAddress(pub.Address()))
		if err != nil {
			return err
		}
		if old, found := g.Evidence.Locks[h.Owner]; found && !reflect.DeepEqual(old, h) {
			return fmt.Errorf("conflicting citizen history")
		}
		g.Evidence.Locks[h.Owner] = h
		g.Evidence.Now = max(g.Evidence.Now, h.Events[0].At)
	}
	// The deposit can be newer than the previous creator snapshot.
	if ctx.BlockTime().Unix() <= g.Evidence.Now {
		return fmt.Errorf("non-increasing claim time")
	}
	if err := k.Store.save(cache, g); err != nil {
		return err
	}
	if err := k.ClaimBlock(cache, batch); err != nil {
		return err
	}
	publish()
	return nil
}
