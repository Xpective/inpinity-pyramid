package keeper_test

import (
	"crypto/sha256"
	"encoding/base64"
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

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.NotEmpty(t, recorder.Body.Bytes(), "REST gateway returned an empty response body")

	var response map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))

	var completeRows string
	require.NoError(t, json.Unmarshal(response["complete_rows"], &completeRows))
	require.Equal(t, "2", completeRows)

	var slotCount string
	require.NoError(t, json.Unmarshal(response["slot_count"], &slotCount))
	require.Equal(t, "4", slotCount)

	var piHash string
	require.NoError(t, json.Unmarshal(response["pi_digits_sha256"], &piHash))
	expectedPiHash := sha256.Sum256([]byte("141"))
		require.Equal(t, base64.StdEncoding.EncodeToString(expectedPiHash[:]), piHash)

	var phiHash string
	require.NoError(t, json.Unmarshal(response["phi_digits_sha256"], &phiHash))
	expectedPhiHash := sha256.Sum256([]byte("618"))
		require.Equal(t, base64.StdEncoding.EncodeToString(expectedPhiHash[:]), phiHash)

	var root string
	require.NoError(t, json.Unmarshal(response["genesis_slot_root"], &root))
	require.Equal(t, base64.StdEncoding.EncodeToString(validTestGenesis(t).GenesisSlotRoot), root)
}

func TestDigitsRESTGateway(t *testing.T) {
	storeCtx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(storeCtx, validTestGenesis(t)))

	client, _ := startPyramidQueryGRPCServer(t, storeCtx, k)
	mux := runtime.NewServeMux()
	require.NoError(t, types.RegisterQueryHandlerClient(
		t.Context(),
		mux,
		client,
	))

	request := httptest.NewRequest(
		http.MethodGet,
		"/inpinity/pyramid/v1/digits/pi/1/2",
		nil,
	)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var response map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))

	var sequence string
	require.NoError(t, json.Unmarshal(response["sequence"], &sequence))
	require.Equal(t, "pi", sequence)

	var startIndex string
	require.NoError(t, json.Unmarshal(response["start_index"], &startIndex))
	require.Equal(t, "1", startIndex)

	var digits string
	require.NoError(t, json.Unmarshal(response["digits"], &digits))
	require.Equal(t, "41", digits)
}
