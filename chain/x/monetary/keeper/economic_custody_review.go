package keeper

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// CitizenEconomicReview is the read-only existing escrow keeper review.
// The host supplies the actual owning keeper and a trusted committed
// context. No new bank capability or module registration is introduced.
type CitizenEconomicReview interface {
	ReviewEconomicCustody(sdk.Context, monetary.NativeCheckpointIdentity, monetary.EVMNativeSnapshot, []monetary.NativeCustodySource, string, string) (monetary.NativeCheckpointReview, error)
}

// ReviewEconomicCustodyWithRarity adds an exact Rarity keeper comparison
// to the existing Citizen/roster gate. Creator, Vault and Liquidity
// reports still require independent owning-source authentication.
// The supplied AppHash and bank snapshot must be authenticated upstream.
func (k Keeper) ReviewEconomicCustodyWithRarity(ctx sdk.Context, citizen CitizenEconomicReview, id monetary.NativeCheckpointIdentity, bank monetary.EVMNativeSnapshot, sources []monetary.NativeCustodySource, moduleHash, pin string) (monetary.NativeCheckpointReview, error) {
	var empty monetary.NativeCheckpointReview
	if citizen == nil || ctx.ChainID() != id.ChainID || ctx.BlockHeight() != id.StateHeight {
		return empty, fmt.Errorf("economic custody context")
	}
	review, err := citizen.ReviewEconomicCustody(ctx, id, bank, sources, moduleHash, pin)
	if err != nil {
		return empty, err
	}
	if err := monetary.VerifyNativeCheckpoint(review, id, pin); err != nil {
		return empty, err
	}
	actual, err := k.ReviewRarityLiabilities(ctx)
	if err != nil {
		return empty, err
	}
	reported := make(map[string]monetary.NativeCustodyClaim)
	for _, c := range review.State.Claims {
		if c.Module == "rarity" {
			reported[c.ID] = c
		}
	}
	if len(actual) != len(reported) {
		return empty, fmt.Errorf("incomplete Rarity claim roster")
	}
	for _, c := range actual {
		if expected, ok := reported[c.ID]; !ok || expected != c {
			return empty, fmt.Errorf("Rarity claim differs from keeper")
		}
		delete(reported, c.ID)
	}
	return review, nil
}
