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
	if err := k.VerifyRarityCustodyAt(ctx, id, review, pin); err != nil {
		return empty, err
	}
	return review, nil
}

// VerifyRarityCustodyAt compares every reported Rarity obligation with
// the actual owning store, including expired but not yet released funds.
// The host must authenticate the committed root and bank inventory;
// a valid pin alone does not establish finality or other source coverage.
func (k Keeper) VerifyRarityCustodyAt(ctx sdk.Context, id monetary.NativeCheckpointIdentity, review monetary.NativeCheckpointReview, pin string) error {
	if ctx.ChainID() != id.ChainID || ctx.BlockHeight() != id.StateHeight {
		return fmt.Errorf("Rarity custody context")
	}
	if err := monetary.VerifyNativeCheckpoint(review, id, pin); err != nil {
		return err
	}
	actual, err := k.ReviewRarityLiabilities(ctx)
	if err != nil {
		return err
	}
	reported := make(map[string]monetary.NativeCustodyClaim)
	for _, c := range review.State.Claims {
		if c.Module == "rarity" {
			reported[c.ID] = c
		}
	}
	if len(actual) != len(reported) {
		return fmt.Errorf("incomplete Rarity claim roster")
	}
	for _, c := range actual {
		if expected, ok := reported[c.ID]; !ok || expected != c {
			return fmt.Errorf("Rarity claim differs from keeper")
		}
		delete(reported, c.ID)
	}
	return nil
}

// KnownEconomicCustodyReview distinguishes checked owning stores from
// unavailable liability sources. An empty unverified report is not a
// statement of zero liabilities. Never use this as a production approval.
type KnownEconomicCustodyReview struct {
	Checkpoint monetary.NativeCheckpointReview
	VerifiedModules, UnverifiedModules []string
}

// ReviewKnownEconomicCustody is deliberately narrower than the generic
// five-source composition. The three remaining sources may not assert
// native claims until real owning-source readers exist. Settled Creator
// funding is a past payment, Vault earmarks are not owner entitlements,
// and LP voucher balances are not native liabilities.
func (k Keeper) ReviewKnownEconomicCustody(ctx sdk.Context, citizen CitizenEconomicReview, id monetary.NativeCheckpointIdentity, bank monetary.EVMNativeSnapshot, sources []monetary.NativeCustodySource, moduleHash, pin string) (KnownEconomicCustodyReview, error) {
	var empty KnownEconomicCustodyReview
	if len(sources) != 5 {
		return empty, fmt.Errorf("known custody roster scope")
	}
	for _, source := range sources {
		switch source.Module {
		case "citizen", "rarity":
		case "creator", "vault", "liquidity":
			if len(source.Claims) != 0 {
				return empty, fmt.Errorf("unverified native liability source: %s", source.Module)
			}
		default:
			return empty, fmt.Errorf("unknown economic liability source")
		}
	}
	review, err := k.ReviewEconomicCustodyWithRarity(ctx, citizen, id, bank, sources, moduleHash, pin)
	if err != nil {
		return empty, err
	}
	return KnownEconomicCustodyReview{Checkpoint: review,
		VerifiedModules: []string{"citizen", "rarity"},
		UnverifiedModules: []string{"creator", "liquidity", "vault"}}, nil
}
