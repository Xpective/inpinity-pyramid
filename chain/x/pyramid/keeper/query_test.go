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

func TestDigitsReturnsRequestedPiAndPhiRanges(t *testing.T) {
	ctx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
	server := keeper.NewQueryServerImpl(k)

	piResponse, err := server.Digits(ctx, &types.QueryDigitsRequest{
		Sequence: "pi", StartIndex: 1, Limit: 2,
	})
	require.NoError(t, err)
	require.Equal(t, "pi", piResponse.Sequence)
	require.Equal(t, uint64(1), piResponse.StartIndex)
	require.Equal(t, "41", piResponse.Digits)

	phiResponse, err := server.Digits(ctx, &types.QueryDigitsRequest{
		Sequence: "phi", StartIndex: 1, Limit: 2,
	})
	require.NoError(t, err)
	require.Equal(t, "phi", phiResponse.Sequence)
	require.Equal(t, uint64(1), phiResponse.StartIndex)
	require.Equal(t, "18", phiResponse.Digits)
}

func TestDigitsAcceptsExactEndBoundary(t *testing.T) {
	ctx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
	server := keeper.NewQueryServerImpl(k)

	response, err := server.Digits(ctx, &types.QueryDigitsRequest{
		Sequence: "pi", StartIndex: 0, Limit: 3,
	})
	require.NoError(t, err)
	require.Equal(t, "141", response.Digits)
}

func TestDigitsRejectsInvalidSequenceAndLimit(t *testing.T) {
	ctx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
	server := keeper.NewQueryServerImpl(k)

	tests := []struct {
		name string
		req  *types.QueryDigitsRequest
	}{
		{name: "unknown sequence", req: &types.QueryDigitsRequest{Sequence: "e", Limit: 1}},
		{name: "empty sequence", req: &types.QueryDigitsRequest{Sequence: "", Limit: 1}},
		{name: "zero limit", req: &types.QueryDigitsRequest{Sequence: "pi", Limit: 0}},
		{name: "limit above maximum", req: &types.QueryDigitsRequest{Sequence: "pi", Limit: 1025}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response, err := server.Digits(ctx, test.req)
			require.Nil(t, response)
			require.Equal(t, codes.InvalidArgument, status.Code(err))
		})
	}
}

func TestDigitsRejectsOutOfRangeAndOverflowingRanges(t *testing.T) {
	ctx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))
	server := keeper.NewQueryServerImpl(k)

	tests := []struct {
		name       string
		startIndex uint64
		limit      uint64
	}{
		{name: "start at length", startIndex: 3, limit: 1},
		{name: "start beyond length", startIndex: 4, limit: 1},
		{name: "range exceeds length", startIndex: 2, limit: 2},
		{name: "maximum uint64 start", startIndex: ^uint64(0), limit: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response, err := server.Digits(ctx, &types.QueryDigitsRequest{
				Sequence: "pi", StartIndex: test.startIndex, Limit: test.limit,
			})
			require.Nil(t, response)
			require.Equal(t, codes.OutOfRange, status.Code(err))
		})
	}
}

func TestDigitsRejectsUninitializedAndIncompleteState(t *testing.T) {
	t.Run("uninitialized", func(t *testing.T) {
		ctx, k := newFixture(t)
		server := keeper.NewQueryServerImpl(k)
		response, err := server.Digits(ctx, &types.QueryDigitsRequest{
			Sequence: "pi", StartIndex: 0, Limit: 1,
		})
		require.Nil(t, response)
		require.Equal(t, codes.FailedPrecondition, status.Code(err))
	})

	t.Run("incomplete", func(t *testing.T) {
		ctx, k := newFixture(t)
		require.NoError(t, k.PiDigits.Set(ctx, []byte("141")))
		server := keeper.NewQueryServerImpl(k)
		response, err := server.Digits(ctx, &types.QueryDigitsRequest{
			Sequence: "pi", StartIndex: 0, Limit: 1,
		})
		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
	})
}

func TestDigitsQueryDoesNotMutateCanonicalState(t *testing.T) {
	ctx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))

	beforePi, err := k.PiDigits.Get(ctx)
	require.NoError(t, err)
	beforePhi, err := k.PhiDigits.Get(ctx)
	require.NoError(t, err)

	server := keeper.NewQueryServerImpl(k)
	_, err = server.Digits(ctx, &types.QueryDigitsRequest{
		Sequence: "pi", StartIndex: 0, Limit: 2,
	})
	require.NoError(t, err)

	afterPi, err := k.PiDigits.Get(ctx)
	require.NoError(t, err)
	afterPhi, err := k.PhiDigits.Get(ctx)
	require.NoError(t, err)
	require.Equal(t, beforePi, afterPi)
	require.Equal(t, beforePhi, afterPhi)

	_ = sha256.Size
}
