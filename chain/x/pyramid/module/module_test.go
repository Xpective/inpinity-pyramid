package pyramid_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cosmos/cosmos-sdk/client"
	sdkruntime "github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	gatewayruntime "github.com/grpc-ecosystem/grpc-gateway/runtime"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
	pyramidmodule "github.com/xpective/inpinity-pyramid/chain/x/pyramid/module"
	pyramidtypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

const testGRPCBufferSize = 1024 * 1024

func newModuleTestFixture(t *testing.T) (context.Context, keeper.Keeper) {
	t.Helper()

	storeKey := storetypes.NewKVStoreKey(pyramidtypes.StoreKey)
	transientKey := storetypes.NewTransientStoreKey("pyramid_module_test")

	ctx := testutil.DefaultContextWithDB(t, storeKey, transientKey).Ctx
	storeService := sdkruntime.NewKVStoreService(storeKey)

	return ctx, keeper.NewKeeper(storeService)
}

func compressModuleTestDigits(t *testing.T, digits []byte) []byte {
	t.Helper()

	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)

	_, err := writer.Write(digits)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	return buffer.Bytes()
}

func validModuleTestGenesis(t *testing.T) *pyramidtypes.GenesisState {
	t.Helper()

	pi := []byte("1415")
	phi := []byte("6180")

	root, err := merkle.GenesisRoot(pi, phi, 4)
	require.NoError(t, err)

	piHash := sha256.Sum256(pi)
	phiHash := sha256.Sum256(phi)

	return &pyramidtypes.GenesisState{
		SchemaVersion:               1,
		PiIntegerPart:               "3",
		PhiIntegerPart:              "1",
		GenesisCompleteRows:         2,
		GenesisSlotCount:            4,
		PiDigitsGzip:                compressModuleTestDigits(t, pi),
		PhiDigitsGzip:               compressModuleTestDigits(t, phi),
		PiDigitsUncompressedLength:  4,
		PhiDigitsUncompressedLength: 4,
		PiDigitsSha256:              piHash[:],
		PhiDigitsSha256:             phiHash[:],
		GenesisSlotRoot:             root[:],
	}
}

func startModuleGRPCServer(
	t *testing.T,
	storeCtx context.Context,
	appModule pyramidmodule.AppModule,
) (*grpc.ClientConn, *grpc.Server) {
	t.Helper()

	sdkCtx := sdk.UnwrapSDKContext(storeCtx)
	listener := bufconn.Listen(testGRPCBufferSize)

	server := grpc.NewServer(grpc.UnaryInterceptor(
		func(
			ctx context.Context,
			req any,
			info *grpc.UnaryServerInfo,
			handler grpc.UnaryHandler,
		) (any, error) {
			rpcSDKContext := sdkCtx.WithContext(ctx)
			return handler(sdk.WrapSDKContext(rpcSDKContext), req)
		},
	))

	require.NoError(t, appModule.RegisterServices(server))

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
		"passthrough:///pyramid-module-test",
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

	return conn, server
}

func TestAppModuleRegisterServices(t *testing.T) {
	storeCtx, k := newModuleTestFixture(t)
	appModule := pyramidmodule.NewAppModule(nil, k)

	_, server := startModuleGRPCServer(t, storeCtx, appModule)

	serviceInfo := server.GetServiceInfo()
	queryService, found := serviceInfo["inpinity.pyramid.v1.Query"]

	require.True(t, found, "Pyramid Query gRPC service must be registered")

	foundGenesisInfo := false
	for _, method := range queryService.Methods {
		if method.Name == "GenesisInfo" {
			foundGenesisInfo = true
			break
		}
	}

	require.True(t, foundGenesisInfo, "GenesisInfo RPC method must be registered")
}

func TestAppModuleRegisterGRPCGatewayRoutes(t *testing.T) {
	storeCtx, k := newModuleTestFixture(t)

	require.NoError(t, k.InitGenesis(storeCtx, validModuleTestGenesis(t)))

	appModule := pyramidmodule.NewAppModule(nil, k)
	conn, _ := startModuleGRPCServer(t, storeCtx, appModule)

	clientCtx := client.Context{}.
		WithCmdContext(context.Background()).
		WithGRPCClient(conn)

	mux := gatewayruntime.NewServeMux()
	appModule.RegisterGRPCGatewayRoutes(clientCtx, mux)

	request := httptest.NewRequest(
		http.MethodGet,
		"/inpinity/pyramid/v1/genesis_info",
		nil,
	)
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.NotEmpty(t, recorder.Body.Bytes())

	require.Contains(t, recorder.Body.String(), `"complete_rows":"2"`)
	require.Contains(t, recorder.Body.String(), `"slot_count":"4"`)
	require.Contains(t, recorder.Body.String(), `"pi_digits_sha256"`)
	require.Contains(t, recorder.Body.String(), `"phi_digits_sha256"`)
	require.Contains(t, recorder.Body.String(), `"genesis_slot_root"`)
}
