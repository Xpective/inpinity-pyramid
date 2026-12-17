package app

import (
	"encoding/json"
	"testing"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/stretchr/testify/require"

	chainmoduletypes "github.com/xpective/inpinity-pyramid/chain/x/chain/types"
	pyramidtypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

// moduleGenesisCompatibilityContract captures the SDK lifecycle surface that
// the application relies on for genesis validation and module versioning.
type moduleGenesisCompatibilityContract interface {
	DefaultGenesis(codec.JSONCodec) json.RawMessage
	ValidateGenesis(codec.JSONCodec, client.TxEncodingConfig, json.RawMessage) error
	ConsensusVersion() uint64
}

func TestAppModuleGenesisCompatibilityContract(t *testing.T) {
	chainApp, _ := newPyramidGenesisTestApp(t)
	appGenesis := chainApp.DefaultGenesis()
	versionMap := chainApp.ModuleManager.GetVersionMap()

	modules := []struct {
		name            string
		expectedVersion uint64
	}{
		{name: chainmoduletypes.ModuleName, expectedVersion: 1},
		{name: pyramidtypes.ModuleName, expectedVersion: 1},
	}

	for _, testCase := range modules {
		t.Run(testCase.name, func(t *testing.T) {
			appModule, found := chainApp.ModuleManager.Modules[testCase.name]
			require.True(t, found, "module must be registered in the application")

			lifecycle, ok := appModule.(moduleGenesisCompatibilityContract)
			require.True(t, ok, "module must implement the required genesis compatibility contract")

			appGenesisJSON, found := appGenesis[testCase.name]
			require.True(t, found, "application default genesis must contain the module")

			moduleDefaultJSON := lifecycle.DefaultGenesis(chainApp.AppCodec())
			require.JSONEq(t, string(moduleDefaultJSON), string(appGenesisJSON),
				"application default genesis must match the module's own default")

			require.NoError(t, lifecycle.ValidateGenesis(
				chainApp.AppCodec(),
				chainApp.TxConfig(),
				appGenesisJSON,
			), "module default genesis must validate")

			require.Equal(t, testCase.expectedVersion, lifecycle.ConsensusVersion(),
				"module consensus version must match the reviewed compatibility matrix")
			require.Equal(t, testCase.expectedVersion, versionMap[testCase.name],
				"application module version map must expose the module consensus version")
		})
	}
}
