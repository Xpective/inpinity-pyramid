package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/chain/keeper"
	"github.com/xpective/inpinity-pyramid/chain/x/chain/types"
)

func TestMsgUpdateParams(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)

	params := types.DefaultParams()
	require.NoError(t, f.keeper.Params.Set(f.ctx, params))

	authorityStr, err := f.addressCodec.BytesToString(f.keeper.GetAuthority())
	require.NoError(t, err)

	// default params
	testCases := []struct {
		name      string
		input     *types.MsgUpdateParams
		expErr    bool
		expErrMsg string
	}{
		{
			name: "invalid authority",
			input: &types.MsgUpdateParams{
				Authority: "invalid",
				Params:    params,
			},
			expErr:    true,
			expErrMsg: "invalid authority",
		},
		{
			name: "send enabled param",
			input: &types.MsgUpdateParams{
				Authority: authorityStr,
				Params:    types.Params{},
			},
			expErr: false,
		},
		{
			name: "all good",
			input: &types.MsgUpdateParams{
				Authority: authorityStr,
				Params:    params,
			},
			expErr: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ms.UpdateParams(f.ctx, tc.input)

			if tc.expErr {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.expErrMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestMsgUpdateParamsRejectsUnauthorizedValidAddress(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)

	unauthorized := make([]byte, len(f.keeper.GetAuthority()))
	for i := range unauthorized {
		unauthorized[i] = 0x42
	}
	unauthorizedAddress, err := f.addressCodec.BytesToString(unauthorized)
	require.NoError(t, err)

	before, err := f.keeper.Params.Get(f.ctx)
	require.NoError(t, err)

	_, err = ms.UpdateParams(f.ctx, &types.MsgUpdateParams{
		Authority: unauthorizedAddress,
		Params:    types.DefaultParams(),
	})
	require.ErrorIs(t, err, types.ErrInvalidSigner)

	after, err := f.keeper.Params.Get(f.ctx)
	require.NoError(t, err)
	require.Equal(t, before, after, "unauthorized request must not modify module parameters")
}

func TestGetAuthorityReturnsDefensiveCopy(t *testing.T) {
	f := initFixture(t)

	original := f.keeper.GetAuthority()
	require.NotEmpty(t, original)

	original[0] ^= 0xff

	require.NotEqual(t, original, f.keeper.GetAuthority(),
		"mutating a returned authority slice must not mutate keeper authority")
}

