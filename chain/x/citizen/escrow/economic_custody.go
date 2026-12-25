package escrow

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// ReviewEconomicCustody cross-checks the roster against every owner and
// reverse binding in the escrow fixture, including released vaults.
// The caller supplies the committed context for the trusted checkpoint,
// the proven bank inventory and independently collected other reports.
func (k Keeper) ReviewEconomicCustody(ctx sdk.Context, id monetary.NativeCheckpointIdentity,
	bank monetary.EVMNativeSnapshot, reports []monetary.NativeCustodySource,
	moduleHash, pin string) (monetary.NativeCheckpointReview, error) {
	var empty monetary.NativeCheckpointReview
	if ctx.ChainID() != id.ChainID || ctx.BlockHeight() != id.StateHeight {
		return empty, fmt.Errorf("escrow checkpoint context")
	}
	review, err := monetary.VerifyEconomicCustodyRoster(bank, id, reports, moduleHash, pin)
	if err != nil {
		return empty, err
	}
	other := []monetary.NativeCustodyClaim{}
	reported := map[string]monetary.NativeCustodyClaim{}
	for _, c := range review.State.Claims {
		if c.Module == "citizen" {
			reported[c.ID] = c
		} else {
			other = append(other, c)
		}
	}
	owned, err := k.ReviewNativeLiabilities(ctx, other)
	if err != nil {
		return empty, err
	}
	if len(owned) != len(reported) {
		return empty, fmt.Errorf("incomplete Citizen claim roster")
	}
	for _, c := range owned {
		if reported[c.ID] != c {
			return empty, fmt.Errorf("Citizen claim differs from keeper")
		}
	}
	return review, nil
}
