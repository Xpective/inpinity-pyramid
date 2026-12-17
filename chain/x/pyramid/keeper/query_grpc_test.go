package keeper_test

import (
	"context"
	"crypto/sha256"
	"net"
	"testing"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

const grpcBufferSize = 1024 * 1024

func startPyramidQueryGRPCServer(t *testing.T, storeCtx context.Context, k keeper.Keeper) (types.QueryClient, *grpc.ClientConn) {
	t.Helper()

	// Cosmos SDK keepers require the SDK context to be present in the
	// context passed to gRPC query handlers. A plain gRPC server context
	// does not contain it, so the test interceptor restores it while
	// retaining the incoming RPC context's cancellation and metadata.
	sdkCtx := sdk.UnwrapSDKContext(storeCtx)
	listener := bufconn.Listen(grpcBufferSize)
	server := grpc.NewServer(grpc.UnaryInterceptor(
		func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			rpcSDKContext := sdkCtx.WithContext(ctx)
			return handler(sdk.WrapSDKContext(rpcSDKContext), req)
		},
	))
	types.RegisterQueryServer(server, keeper.NewQueryServerImpl(k))

	go func() {
		_ = server.Serve(listener)
	}()

	t.Cleanup(func() {
		server.Stop()
		_ = listener.Close()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(
		ctx,
		"passthrough:///pyramid-query-test",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = conn.Close()
	})

	return types.NewQueryClient(conn), conn
}

func TestGenesisInfoGRPCTransport(t *testing.T) {
	storeCtx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(storeCtx, validTestGenesis(t)))

	client, _ := startPyramidQueryGRPCServer(t, storeCtx, k)
	response, err := client.GenesisInfo(context.Background(), &types.QueryGenesisInfoRequest{})
	require.NoError(t, err)
	require.NotNil(t, response)

	require.Equal(t, uint64(2), response.CompleteRows)
	require.Equal(t, uint64(4), response.SlotCount)
	require.Equal(t, uint64(3), response.PiDigitsLength)
	require.Equal(t, uint64(3), response.PhiDigitsLength)
	piHash := sha256.Sum256([]byte("141"))
	phiHash := sha256.Sum256([]byte("618"))
	expectedRoot := validTestGenesis(t).GenesisSlotRoot
	require.Equal(t, piHash[:], response.PiDigitsSha256)
	require.Equal(t, phiHash[:], response.PhiDigitsSha256)
	require.Equal(t, expectedRoot, response.GenesisSlotRoot)
}

func TestGenesisInfoGRPCTransportRejectsUninitializedState(t *testing.T) {
	storeCtx, k := newFixture(t)
	client, _ := startPyramidQueryGRPCServer(t, storeCtx, k)

	response, err := client.GenesisInfo(context.Background(), &types.QueryGenesisInfoRequest{})
	require.Nil(t, response)
	require.Error(t, err)
	require.Equal(t, codes.FailedPrecondition, status.Code(err))
}

func TestGenesisInfoGRPCTransportRejectsIncompleteState(t *testing.T) {
	storeCtx, k := newFixture(t)
	require.NoError(t, k.PiDigits.Set(storeCtx, []byte("141")))
	client, _ := startPyramidQueryGRPCServer(t, storeCtx, k)

	response, err := client.GenesisInfo(context.Background(), &types.QueryGenesisInfoRequest{})
	require.Nil(t, response)
	require.Error(t, err)
	require.Equal(t, codes.Internal, status.Code(err))
}

func TestDigitsGRPCTransport(t *testing.T) {
	storeCtx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(storeCtx, validTestGenesis(t)))

	client, _ := startPyramidQueryGRPCServer(t, storeCtx, k)
	response, err := client.Digits(context.Background(), &types.QueryDigitsRequest{
		Sequence: "phi", StartIndex: 1, Limit: 2,
	})
	require.NoError(t, err)
	require.NotNil(t, response)
	require.Equal(t, "phi", response.Sequence)
	require.Equal(t, uint64(1), response.StartIndex)
	require.Equal(t, "18", response.Digits)
}

func TestDigitsGRPCTransportRejectsOutOfRange(t *testing.T) {
	storeCtx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(storeCtx, validTestGenesis(t)))

	client, _ := startPyramidQueryGRPCServer(t, storeCtx, k)
	response, err := client.Digits(context.Background(), &types.QueryDigitsRequest{
		Sequence: "pi", StartIndex: 2, Limit: 2,
	})
	require.Nil(t, response)
	require.Equal(t, codes.OutOfRange, status.Code(err))
}
