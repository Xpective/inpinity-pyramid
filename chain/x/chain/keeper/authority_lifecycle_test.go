package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/chain/keeper"
	"github.com/xpective/inpinity-pyramid/chain/x/chain/types"
)

func TestAuthorityLifecycle(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	key := f.keeper.GetAuthority()
	gov, err := f.addressCodec.BytesToString(key)
	require.NoError(t, err)
	key[0] ^= 1
	other, err := f.addressCodec.BytesToString(key)
	require.NoError(t, err)
	update := func(authority string) error {
		_, err := ms.UpdateParams(f.ctx, &types.MsgUpdateParams{
			Authority: authority, Params: types.DefaultParams(),
		})
		return err
	}

	// Identical empty Params values would hide a write. Start with an absent key.
	require.NoError(t, f.keeper.Params.Remove(f.ctx))
	require.Error(t, update("invalid"))
	require.ErrorIs(t, update(other), types.ErrInvalidSigner)
	found, err := f.keeper.Params.Has(f.ctx)
	require.NoError(t, err)
	require.False(t, found)
	require.NoError(t, update(gov))

	exported, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.NoError(t, exported.Params.Validate())
	next := initFixture(t)
	require.NoError(t, next.keeper.Params.Remove(next.ctx))
	require.NoError(t, next.keeper.InitGenesis(next.ctx, *exported))
	again, err := next.keeper.ExportGenesis(next.ctx)
	require.NoError(t, err)
	require.Equal(t, exported, again)
	require.Equal(t, f.keeper.GetAuthority(), next.keeper.GetAuthority())
}
