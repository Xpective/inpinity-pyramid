package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

func TestGenesisExportImportExportPreservesCanonicalSemantics(t *testing.T) {
	ctx1, keeper1 := newFixture(t)
	require.NoError(t, keeper1.InitGenesis(ctx1, validTestGenesis(t)))

	export1, err := keeper1.ExportGenesis(ctx1)
	require.NoError(t, err)
	validated1, err := types.ValidateGenesisState(export1)
	require.NoError(t, err)

	ctx2, keeper2 := newFixture(t)
	require.NoError(t, keeper2.InitGenesis(ctx2, export1))

	export2, err := keeper2.ExportGenesis(ctx2)
	require.NoError(t, err)
	validated2, err := types.ValidateGenesisState(export2)
	require.NoError(t, err)

	require.Equal(t, validated1.PiDigits, validated2.PiDigits)
	require.Equal(t, validated1.PhiDigits, validated2.PhiDigits)
	require.Equal(t, validated1.GenesisSlotRoot, validated2.GenesisSlotRoot)
	require.Equal(t, validated1.CompleteRows, validated2.CompleteRows)
	require.Equal(t, validated1.SlotCount, validated2.SlotCount)
	require.Equal(t, export1.PiDigitsSha256, export2.PiDigitsSha256)
	require.Equal(t, export1.PhiDigitsSha256, export2.PhiDigitsSha256)
	require.Equal(t, export1.PiDigitsUncompressedLength, export2.PiDigitsUncompressedLength)
	require.Equal(t, export1.PhiDigitsUncompressedLength, export2.PhiDigitsUncompressedLength)
	require.Equal(t, export1.GenesisSlotRoot, export2.GenesisSlotRoot)
}

// Keep keeper imported explicitly to ensure this test remains tied to the
// keeper export/import boundary rather than a types-only serialization test.
var _ = keeper.ErrGenesisNotInitialized
