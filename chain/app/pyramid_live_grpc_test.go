package app

import (
	"context"
	"crypto/sha256"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	pyramidtypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// TestLivePyramidGRPCProduction is opt-in. It sends read-only requests to the
// existing local production-geometry testchain, never starts a second node,
// signs transactions, or alters the running application's state.
func TestLivePyramidGRPCProduction(t *testing.T) {
	if os.Getenv("INPINITY_LIVE_GRPC") != "1" {
		t.Skip("set INPINITY_LIVE_GRPC=1 with the local million-slot testchain running")
	}
	_, expected := loadProductionGenesis(t)
	require.Equal(t, uint64(1_000_000), expected.SlotCount)
	require.Equal(t, 999999, len(expected.PiDigits))
	require.Equal(t, 999999, len(expected.PhiDigits))

	conn, err := grpc.NewClient("passthrough:///127.0.0.1:9090",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithNoProxy(),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(64*1024)))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	client := pyramidtypes.NewQueryClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	checkIdentity := func() {
		t.Helper()
		got, err := client.GenesisInfo(ctx, &pyramidtypes.QueryGenesisInfoRequest{})
		require.NoError(t, err)
		require.NotNil(t, got)
		piHash := sha256.Sum256(expected.PiDigits)
		phiHash := sha256.Sum256(expected.PhiDigits)
		require.Equal(t, expected.CompleteRows, got.CompleteRows)
		require.Equal(t, expected.SlotCount, got.SlotCount)
		require.Equal(t, uint64(len(expected.PiDigits)), got.PiDigitsLength)
		require.Equal(t, uint64(len(expected.PhiDigits)), got.PhiDigitsLength)
		require.Equal(t, piHash[:], got.PiDigitsSha256)
		require.Equal(t, phiHash[:], got.PhiDigitsSha256)
		require.Equal(t, expected.GenesisSlotRoot[:], got.GenesisSlotRoot)
	}
	checkIdentity()
	t.Log("PASS seven GenesisInfo fields match validated Git artifacts")

	for _, seq := range []struct {
		name string
		digits []byte
	}{
		{"pi", expected.PiDigits},
		{"phi", expected.PhiDigits},
	} {
		n := uint64(len(seq.digits))
		for _, span := range [][2]uint64{{0,1},{0,1024},{499999,1024},{n-1024,1024},{n-1,1}} {
			start, limit := span[0], span[1]
			got, err := client.Digits(ctx, &pyramidtypes.QueryDigitsRequest{
				Sequence: seq.name, StartIndex: start, Limit: limit,
			})
			require.NoError(t, err)
			require.NotNil(t, got)
			require.Equal(t, seq.name, got.Sequence)
			require.Equal(t, start, got.StartIndex)
			require.Equal(t, string(seq.digits[start:start+limit]), got.Digits)
			t.Logf("PASS %s start=%d limit=%d", seq.name, start, limit)
		}
		for _, tc := range []struct {
			start, limit uint64
			want codes.Code
		}{
			{0,0,codes.InvalidArgument},
			{0,1025,codes.InvalidArgument},
			{n,1,codes.OutOfRange},
			{n-1,2,codes.OutOfRange},
			{^uint64(0),1,codes.OutOfRange},
		} {
			_, err := client.Digits(ctx, &pyramidtypes.QueryDigitsRequest{
				Sequence: seq.name, StartIndex: tc.start, Limit: tc.limit,
			})
			require.Error(t, err)
			require.Equal(t, tc.want, status.Code(err))
			t.Logf("PASS %s start=%d limit=%d rejected: %s", seq.name, tc.start, tc.limit, tc.want)
		}
	}
	_, err = client.Digits(ctx, &pyramidtypes.QueryDigitsRequest{
		Sequence: "PI", StartIndex: 0, Limit: 1,
	})
	require.Error(t, err)
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	checkIdentity()
	t.Log("PASS unchanged GenesisInfo after 10 valid and 11 rejected digit requests")
}
