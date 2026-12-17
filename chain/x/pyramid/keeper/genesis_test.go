package keeper_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

func newFixture(t *testing.T) (context.Context, keeper.Keeper) {
	t.Helper()

	storeKey := storetypes.NewKVStoreKey(types.StoreKey)
	transientKey := storetypes.NewTransientStoreKey("pyramid_test_transient")

	ctx := testutil.DefaultContextWithDB(t, storeKey, transientKey).Ctx
	storeService := runtime.NewKVStoreService(storeKey)

	return ctx, keeper.NewKeeper(storeService)
}

func compressTestDigits(t *testing.T, digits []byte) []byte {
	t.Helper()

	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)

	_, err := writer.Write(digits)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	return buffer.Bytes()
}

func validTestGenesis(t *testing.T) *types.GenesisState {
	t.Helper()

	// Four transport digits are supplied for four slots. Only the first
	// three decimal digits map to non-genesis slots and are persisted.
	pi := []byte("1415")
	phi := []byte("6180")

	root, err := merkle.GenesisRoot(pi, phi, 4)
	require.NoError(t, err)

	piHash := sha256.Sum256(pi)
	phiHash := sha256.Sum256(phi)

	return &types.GenesisState{
		SchemaVersion:               1,
		PiIntegerPart:               "3",
		PhiIntegerPart:              "1",
		GenesisCompleteRows:         2,
		GenesisSlotCount:            4,
		PiDigitsGzip:                compressTestDigits(t, pi),
		PhiDigitsGzip:               compressTestDigits(t, phi),
		PiDigitsUncompressedLength:  4,
		PhiDigitsUncompressedLength: 4,
		PiDigitsSha256:              piHash[:],
		PhiDigitsSha256:             phiHash[:],
		GenesisSlotRoot:             root[:],
	}
}

func TestGenesisRoundTrip(t *testing.T) {
	ctx, k := newFixture(t)
	input := validTestGenesis(t)

	err := k.InitGenesis(ctx, input)
	require.NoError(t, err)

	exported, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.NotNil(t, exported)

	// Export must contain only the canonical digits persisted in state.
	require.Equal(t, uint64(3), exported.PiDigitsUncompressedLength)
	require.Equal(t, uint64(3), exported.PhiDigitsUncompressedLength)

	validated, err := types.ValidateGenesisState(exported)
	require.NoError(t, err)

	require.Equal(t, []byte("141"), validated.PiDigits)
	require.Equal(t, []byte("618"), validated.PhiDigits)
	require.Equal(t, uint64(2), validated.CompleteRows)
	require.Equal(t, uint64(4), validated.SlotCount)
	require.Equal(t, input.GenesisSlotRoot, exported.GenesisSlotRoot)
}

func TestGenesisRejectsInvalidInputWithoutInitialization(t *testing.T) {
	ctx, k := newFixture(t)
	input := validTestGenesis(t)

	input.GenesisSlotRoot[0] ^= 0xff

	err := k.InitGenesis(ctx, input)
	require.Error(t, err)

	_, err = k.ExportGenesis(ctx)
	require.ErrorIs(t, err, keeper.ErrGenesisNotInitialized)
}

func TestGenesisRejectsSecondInitialization(t *testing.T) {
	ctx, k := newFixture(t)
	input := validTestGenesis(t)

	require.NoError(t, k.InitGenesis(ctx, input))

	err := k.InitGenesis(ctx, input)
	require.ErrorIs(t, err, keeper.ErrGenesisAlreadyInitialized)
}

func TestExportGenesisRejectsUninitializedStore(t *testing.T) {
	ctx, k := newFixture(t)

	_, err := k.ExportGenesis(ctx)
	require.ErrorIs(t, err, keeper.ErrGenesisNotInitialized)
}

func TestPartialGenesisStateIsRejected(t *testing.T) {
	ctx, k := newFixture(t)

	// Simulate interrupted/corrupt state with only one of five entries present.
	require.NoError(t, k.PiDigits.Set(ctx, []byte("141")))

	err := k.InitGenesis(ctx, validTestGenesis(t))
	require.ErrorIs(t, err, keeper.ErrIncompleteGenesisState)

	_, err = k.ExportGenesis(ctx)
	require.ErrorIs(t, err, keeper.ErrIncompleteGenesisState)
}

func TestGenesisStateInvariantRegistryRejectsEveryMissingEntry(t *testing.T) {
	tests := []struct {
		name   string
		remove func(context.Context, keeper.Keeper) error
	}{
		{
			name: "Pi digits",
			remove: func(ctx context.Context, k keeper.Keeper) error {
				return k.PiDigits.Remove(ctx)
			},
		},
		{
			name: "Phi digits",
			remove: func(ctx context.Context, k keeper.Keeper) error {
				return k.PhiDigits.Remove(ctx)
			},
		},
		{
			name: "genesis slot root",
			remove: func(ctx context.Context, k keeper.Keeper) error {
				return k.GenesisSlotRoot.Remove(ctx)
			},
		},
		{
			name: "complete rows",
			remove: func(ctx context.Context, k keeper.Keeper) error {
				return k.CompleteRows.Remove(ctx)
			},
		},
		{
			name: "slot count",
			remove: func(ctx context.Context, k keeper.Keeper) error {
				return k.SlotCount.Remove(ctx)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, k := newFixture(t)
			require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
			require.NoError(t, test.remove(ctx, k))

			err := k.InitGenesis(ctx, validTestGenesis(t))
			require.ErrorIs(t, err, keeper.ErrIncompleteGenesisState)

			_, err = k.ExportGenesis(ctx)
			require.ErrorIs(t, err, keeper.ErrIncompleteGenesisState)
		})
	}
}

func TestExportGenesisRejectsEveryCorruptedCanonicalField(t *testing.T) {
	tests := []struct {
		name string
		set  func(context.Context, keeper.Keeper) error
	}{
		{
			name: "Pi digits",
			set: func(ctx context.Context, k keeper.Keeper) error {
				return k.PiDigits.Set(ctx, []byte("142"))
			},
		},
		{
			name: "Phi digits",
			set: func(ctx context.Context, k keeper.Keeper) error {
				return k.PhiDigits.Set(ctx, []byte("619"))
			},
		},
		{
			name: "genesis slot root",
			set: func(ctx context.Context, k keeper.Keeper) error {
				root := make([]byte, sha256.Size)
				root[0] = 1
				return k.GenesisSlotRoot.Set(ctx, root)
			},
		},
		{
			name: "complete rows",
			set: func(ctx context.Context, k keeper.Keeper) error {
				return k.CompleteRows.Set(ctx, uint64(3))
			},
		},
		{
			name: "slot count",
			set: func(ctx context.Context, k keeper.Keeper) error {
				return k.SlotCount.Set(ctx, uint64(9))
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, k := newFixture(t)
			require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
			require.NoError(t, test.set(ctx, k))

			_, err := k.ExportGenesis(ctx)
			require.ErrorIs(t, err, types.ErrInvalidGenesis)
		})
	}
}

