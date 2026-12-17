package keeper_test

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

const grpcBufferSize = 1024 * 1024

func startPyramidQueryGRPCServer(t *testing.T, k keeper.Keeper) types.QueryClient {
	t.Helper()

	listener := bufconn.Listen(grpcBufferSize)
	server := grpc.NewServer()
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

	return types.NewQueryClient(conn)
}

func TestGenesisInfoGRPCTransport(t *testing.T) {
	ctx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(ctx, validTestGenesis(t)))

	client := startPyramidQueryGRPCServer(t, k)
	response, err := client.GenesisInfo(context.Background(), &types.QueryGenesisInfoRequest{})
	require.NoError(t, err)
	require.NotNil(t, response)

	require.Equal(t, uint64(2), response.CompleteRows)
	require.Equal(t, uint64(4), response.SlotCount)
	require.Equal(t, uint64(3), response.PiDigitsLength)
	require.Equal(t, uint64(3), response.PhiDigitsLength)
	require.Len(t, response.PiDigitsSha256, 32)
	require.Len(t, response.PhiDigitsSha256, 32)
	require.Len(t, response.GenesisSlotRoot, 32)
}

func TestGenesisInfoGRPCTransportRejectsUninitializedState(t *testing.T) {
	_, k := newFixture(t)
	client := startPyramidQueryGRPCServer(t, k)

	response, err := client.GenesisInfo(context.Background(), &types.QueryGenesisInfoRequest{})
	require.Nil(t, response)
	require.Error(t, err)
	require.Equal(t, "FailedPrecondition", grpc.Code(err).String())
}
