package keeper_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/runtime"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

func TestGenesisInfoRESTGateway(t *testing.T) {
	storeCtx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(storeCtx, validTestGenesis(t)))

	client, _ := startPyramidQueryGRPCServer(t, storeCtx, k)
	mux := runtime.NewServeMux()
	require.NoError(t, types.RegisterQueryHandlerClient(
		t.Context(),
		mux,
		client,
	))

	request := httptest.NewRequest(http.MethodGet, "/inpinity/pyramid/v1/genesis_info", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	t.Logf("REST RESPONSE: status=%d body=%q", recorder.Code, recorder.Body.String())

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.NotEmpty(t, recorder.Body.Bytes(), "REST gateway returned an empty response body")

	var response map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))

	var completeRows string
	require.NoError(t, json.Unmarshal(response["completeRows"], &completeRows))
	require.Equal(t, "2", completeRows)

	var slotCount string
	require.NoError(t, json.Unmarshal(response["slotCount"], &slotCount))
	require.Equal(t, "4", slotCount)

	var piHash string
	require.NoError(t, json.Unmarshal(response["piDigitsSha256"], &piHash))
	require.NotEmpty(t, piHash)

	var phiHash string
	require.NoError(t, json.Unmarshal(response["phiDigitsSha256"], &phiHash))
	require.NotEmpty(t, phiHash)

	var root string
	require.NoError(t, json.Unmarshal(response["genesisSlotRoot"], &root))
	require.NotEmpty(t, root)
}
