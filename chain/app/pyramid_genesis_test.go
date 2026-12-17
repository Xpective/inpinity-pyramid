package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client/flags"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	"github.com/stretchr/testify/require"
	pyramidtypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

func TestAppPyramidGenesisInitExportRoundTrip(t *testing.T) {
	db := dbm.NewMemDB()
	defer func() {
		require.NoError(t, db.Close())
	}()

	appOptions := simtestutil.AppOptionsMap{
		flags.FlagHome: t.TempDir(),
	}
	chainApp := New(
		log.NewNopLogger(),
		db,
		true,
		appOptions,
		baseapp.SetChainID("inpinity-pyramid-genesis-test"),
	)

	genesisState := chainApp.DefaultGenesis()
	require.Contains(t, genesisState, pyramidtypes.ModuleName)

	ctx := chainApp.NewContextLegacy(true, cmtproto.Header{Height: 0})
	_, err := chainApp.ModuleManager.InitGenesis(ctx, chainApp.AppCodec(), genesisState)

	// The SDK completes module initialization before reporting that the default
	// app genesis has no validator with sufficient delegated power. This test
	// focuses on Pyramid's module lifecycle, so accept only that known app-level
	// validator-set error and reject every other initialization error.
	if err != nil {
		require.ErrorContains(t, err, "validator set is empty after InitGenesis")
	}

	exportedState, err := chainApp.ModuleManager.ExportGenesisForModules(
		ctx,
		chainApp.AppCodec(),
		[]string{},
	)
	require.NoError(t, err, "application module export must succeed")

	pyramidGenesisJSON, found := exportedState[pyramidtypes.ModuleName]
	require.True(t, found, "application export must include the Pyramid module")

	var exportedGenesis pyramidtypes.GenesisState
	require.NoError(t, chainApp.AppCodec().UnmarshalJSON(pyramidGenesisJSON, &exportedGenesis))

	expected, err := pyramidtypes.ValidateGenesisState(pyramidtypes.DefaultGenesis())
	require.NoError(t, err)

	actual, err := pyramidtypes.ValidateGenesisState(&exportedGenesis)
	require.NoError(t, err, "exported Pyramid genesis must remain valid")

	require.Equal(t, expected.PiDigits, actual.PiDigits)
	require.Equal(t, expected.PhiDigits, actual.PhiDigits)
	require.Equal(t, expected.GenesisSlotRoot, actual.GenesisSlotRoot)
	require.Equal(t, expected.CompleteRows, actual.CompleteRows)
	require.Equal(t, expected.SlotCount, actual.SlotCount)
}
