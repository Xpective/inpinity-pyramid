package keeper_test

import (
	"crypto/sha256"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

func TestGenesisInfoReturnsCanonicalStoredMetadata(t *testing.T) {
	ctx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))

	server := keeper.NewQueryServerImpl(k)
	response, err := server.GenesisInfo(ctx, &types.QueryGenesisInfoRequest{})
	require.NoError(t, err)
	require.NotNil(t, response)

	pi := []byte("141")
	phi := []byte("618")
	piHash := sha256.Sum256(pi)
	phiHash := sha256.Sum256(phi)

	require.Equal(t, uint64(2), response.CompleteRows)
	require.Equal(t, uint64(4), response.SlotCount)
	require.Equal(t, uint64(len(pi)), response.PiDigitsLength)
	require.Equal(t, uint64(len(phi)), response.PhiDigitsLength)
	require.Equal(t, piHash[:], response.PiDigitsSha256)
	require.Equal(t, phiHash[:], response.PhiDigitsSha256)

	root, err := k.GenesisSlotRoot.Get(ctx)
	require.NoError(t, err)
	require.Equal(t, root, response.GenesisSlotRoot)
}

func TestGenesisInfoRejectsUninitializedState(t *testing.T) {
	ctx, k := newFixture(t)
	server := keeper.NewQueryServerImpl(k)

	response, err := server.GenesisInfo(ctx, &types.QueryGenesisInfoRequest{})
	require.Nil(t, response)
	require.Error(t, err)
	require.Equal(t, codes.FailedPrecondition, status.Code(err))
}

func TestGenesisInfoRejectsIncompleteState(t *testing.T) {
	ctx, k := newFixture(t)
	require.NoError(t, k.PiDigits.Set(ctx, []byte("141")))

	server := keeper.NewQueryServerImpl(k)
	response, err := server.GenesisInfo(ctx, &types.QueryGenesisInfoRequest{})

	require.Nil(t, response)
	require.Error(t, err)
	require.Equal(t, codes.Internal, status.Code(err))
}

func TestGenesisInfoDoesNotExposeMutableKeeperBytes(t *testing.T) {
	ctx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))

	server := keeper.NewQueryServerImpl(k)
	response, err := server.GenesisInfo(ctx, &types.QueryGenesisInfoRequest{})
	require.NoError(t, err)

	response.GenesisSlotRoot[0] ^= 0xff
	response.PiDigitsSha256[0] ^= 0xff

	pi, err := k.PiDigits.Get(ctx)
	require.NoError(t, err)
	require.Equal(t, []byte("141"), pi)

	root, err := k.GenesisSlotRoot.Get(ctx)
	require.NoError(t, err)
	require.NotEqual(t, response.GenesisSlotRoot, root)
}
