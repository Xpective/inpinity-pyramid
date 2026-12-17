package app

import (
	"encoding/json"
	"testing"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	chainmoduletypes "github.com/xpective/inpinity-pyramid/chain/x/chain/types"
	pyramidtypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

// moduleGenesisCompatibilityContract captures the SDK lifecycle surface that
// the application relies on for genesis validation, state transfer and versioning.
type moduleGenesisCompatibilityContract interface {
	DefaultGenesis(codec.JSONCodec) json.RawMessage
	ValidateGenesis(codec.JSONCodec, client.TxEncodingConfig, json.RawMessage) error
	InitGenesis(sdk.Context, codec.JSONCodec, json.RawMessage)
	ExportGenesis(sdk.Context, codec.JSONCodec) json.RawMessage
	ConsensusVersion() uint64
}

func TestAppModuleGenesisCompatibilityContract(t *testing.T) {
	firstApp, _ := newPyramidGenesisTestApp(t)
	defaultGenesis := firstApp.DefaultGenesis()
	versionMap := firstApp.ModuleManager.GetVersionMap()

	modules := []struct {
		name            string
		expectedVersion uint64
	}{
		{name: chainmoduletypes.ModuleName, expectedVersion: 1},
		{name: pyramidtypes.ModuleName, expectedVersion: 1},
	}

	for _, testCase := range modules {
		t.Run(testCase.name, func(t *testing.T) {
			appModule, found := firstApp.ModuleManager.Modules[testCase.name]
			require.True(t, found, "module must be registered in the application")

			lifecycle, ok := appModule.(moduleGenesisCompatibilityContract)
			require.True(t, ok, "module must implement the required genesis compatibility contract")

			appGenesisJSON, found := defaultGenesis[testCase.name]
			require.True(t, found, "application default genesis must contain the module")

			moduleDefaultJSON := lifecycle.DefaultGenesis(firstApp.AppCodec())
			require.JSONEq(t, string(moduleDefaultJSON), string(appGenesisJSON),
				"application default genesis must match the module's own default")

			require.NoError(t, lifecycle.ValidateGenesis(
				firstApp.AppCodec(),
				firstApp.TxConfig(),
				appGenesisJSON,
			), "module default genesis must validate")

			require.Equal(t, testCase.expectedVersion, lifecycle.ConsensusVersion(),
				"module consensus version must match the reviewed compatibility matrix")
			require.Equal(t, testCase.expectedVersion, versionMap[testCase.name],
				"application module version map must expose the module consensus version")
		})
	}

	// Initialize every registered module through the real application manager.
	firstCtx := firstApp.NewContextLegacy(true, cmtproto.Header{Height: 0})
	initGenesisAllowEmptyValidatorSet(t, firstApp, defaultGenesis)

	firstExport, err := firstApp.ModuleManager.ExportGenesisForModules(
		firstCtx,
		firstApp.AppCodec(),
		[]string{},
	)
	require.NoError(t, err, "application must export initialized module genesis")

	for _, testCase := range modules {
		exportedJSON, found := firstExport[testCase.name]
		require.True(t, found, "application export must contain module %s", testCase.name)

		appModule := firstApp.ModuleManager.Modules[testCase.name]
		lifecycle := appModule.(moduleGenesisCompatibilityContract)
		require.NoError(t, lifecycle.ValidateGenesis(
			firstApp.AppCodec(),
			firstApp.TxConfig(),
			exportedJSON,
		), "exported module genesis must validate")

		require.JSONEq(t, string(defaultGenesis[testCase.name]), string(exportedJSON),
			"module state must survive its first InitGenesis/ExportGenesis cycle")
	}

	// Re-import only the two project modules into a fresh application while
	// retaining the SDK modules' own valid defaults.
	secondApp, _ := newPyramidGenesisTestApp(t)
	secondGenesis := secondApp.DefaultGenesis()
	for _, testCase := range modules {
		exportedJSON, found := firstExport[testCase.name]
		require.True(t, found, "first export must contain module %s", testCase.name)
		secondGenesis[testCase.name] = exportedJSON
	}

	initGenesisAllowEmptyValidatorSet(t, secondApp, secondGenesis)
	secondCtx := secondApp.NewContextLegacy(true, cmtproto.Header{Height: 0})
	secondExport, err := secondApp.ModuleManager.ExportGenesisForModules(
		secondCtx,
		secondApp.AppCodec(),
		[]string{},
	)
	require.NoError(t, err, "fresh application must export re-imported module genesis")

	for _, testCase := range modules {
		firstJSON, firstFound := firstExport[testCase.name]
		secondJSON, secondFound := secondExport[testCase.name]
		require.True(t, firstFound && secondFound,
			"both application exports must contain module %s", testCase.name)
		require.JSONEq(t, string(firstJSON), string(secondJSON),
			"module genesis must remain stable after re-import into a fresh application")
	}
}
