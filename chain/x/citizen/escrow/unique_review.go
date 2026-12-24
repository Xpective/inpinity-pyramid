package escrow

import (
	"encoding/hex"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// UniqueAccessView is a read-only observation from the existing native
// Citizen fixture. It does not authenticate a wallet or committed app hash,
// issue a session, grant authority, or register a new chain message.
type UniqueAccessView struct {
	Owner, ChainID, Denom, VaultUnits string
	Height, BlockTime, LockSince      int64
	Eligible                          bool
}

// ReviewUniqueAccess deliberately uses the same maturity and bank coverage
// rules as other native Citizen operations. Historical eligibility does not
// grant current access. The host must authenticate owner and independently
// bind this observation to a current committed height, genesis and app hash.
func (k Keeper) ReviewUniqueAccess(ctx sdk.Context, owner sdk.AccAddress) (UniqueAccessView, error) {
	if k.Key == nil || k.Key.Name() != NativeFixtureStore {
		return UniqueAccessView{}, fmt.Errorf("Unique requires native Citizen custody")
	}
	h, err := k.nativeEligible(ctx, owner)
	if err != nil {
		return UniqueAccessView{}, err
	}
	now := ctx.BlockTime().Unix()
	balance, err := lock.Replay(h, now)
	if err != nil || !balance.Eligible {
		return UniqueAccessView{}, fmt.Errorf("Unique requires mature Citizen")
	}
	snapshot, err := k.nativeSnapshot(ctx, owner)
	if err != nil {
		return UniqueAccessView{}, err
	}
	return UniqueAccessView{Owner: hex.EncodeToString(owner), ChainID: ctx.ChainID(), Denom: lock.NativeDenom,
		VaultUnits: snapshot.Vault, Height: ctx.BlockHeight(), BlockTime: now, LockSince: balance.Since, Eligible: true}, nil
}
