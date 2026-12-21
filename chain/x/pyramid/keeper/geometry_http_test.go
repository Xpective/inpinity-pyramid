package keeper_test

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/transport"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

func TestGeometryHTTPAgainstGenesisQuery(t *testing.T) {
	storeCtx, k := newFixture(t)
	require.NoError(t, k.InitGenesis(storeCtx, validTestGenesis(t)))
	client, _ := startPyramidQueryGRPCServer(t, storeCtx, k)
	calls := 0
	h := transport.GeometryHTTPHandler(func(ctx context.Context) (*types.QueryGenesisInfoResponse, error) {
		calls++
		return client.GenesisInfo(ctx, &types.QueryGenesisInfoRequest{})
	})
	before, err := k.ExportGenesis(storeCtx)
	require.NoError(t, err)
	for _, tc := range []struct {
		query string
		row, position, index uint64
		within bool
	}{
		{"row=1&position=1", 1, 1, 0, true},
		{"index=3", 2, 3, 3, true},
		{"index=4", 3, 1, 4, false},
		{"index=18446744073709551615", 1<<32, (1<<33)-1, ^uint64(0), false},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/?"+tc.query, nil))
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var result transport.GeometryResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
		require.Equal(t, tc.row, result.Row)
		require.Equal(t, tc.position, result.Position)
		require.Equal(t, tc.index, result.Index)
		require.Equal(t, tc.within, result.WithinGenesis)
		require.Equal(t, int64(tc.position)-int64(tc.row), result.Distance)
		require.Equal(t, tc.row*(tc.row-1), result.AxisIndex)
		require.Equal(t, result.FirstIndex+result.Mirror-1, result.MirrorIndex)
		require.Equal(t, tc.row == tc.position, result.Axis)
		if tc.row == 1 {
			require.Nil(t, result.PreviousAxisIndex)
		} else {
			require.NotNil(t, result.PreviousAxisIndex)
			require.Equal(t, (tc.row-1)*(tc.row-2), *result.PreviousAxisIndex)
		}
		if tc.row == 1<<32 {
			require.Nil(t, result.NextAxisIndex)
		} else {
			require.NotNil(t, result.NextAxisIndex)
			require.Equal(t, tc.row*(tc.row+1), *result.NextAxisIndex)
		}
		require.Equal(t, tc.index == 0, result.Origin)
		require.Equal(t, tc.row+(tc.row-1), result.Width)
		require.Equal(t, (tc.row-1)*(tc.row-1), result.FirstIndex)
		require.Equal(t, result.Width-1, result.LastIndex-result.FirstIndex)
		require.Equal(t, uint64(4), result.GenesisSlots)
		require.Equal(t, hex.EncodeToString(before.GenesisSlotRoot), result.GenesisRoot)
		if tc.within {
			require.Equal(t, "genesis_coordinate", result.Scope)
		} else {
			require.Equal(t, "virtual_coordinate", result.Scope)
		}
	}
	for _, query := range []string{"", "index=01", "index=+1", "index=1&index=2",
		"index=18446744073709551616", "row=0&position=1", "row=2&position=4",
		"row=2&position=1&index=1", "index=0&genesis_slots=1000000"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/?"+query, nil))
		require.Equal(t, http.StatusBadRequest, rec.Code, query)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/?index=0", nil))
	require.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	require.Equal(t, 4, calls)
	after, err := k.ExportGenesis(storeCtx)
	require.NoError(t, err)
	require.Equal(t, before, after)
}

func TestGeometryHTTPRejectsInconsistentGenesis(t *testing.T) {
	h := transport.GeometryHTTPHandler(func(context.Context) (*types.QueryGenesisInfoResponse, error) {
		return &types.QueryGenesisInfoResponse{CompleteRows: 2, SlotCount: 5, GenesisSlotRoot: make([]byte, 32)}, nil
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/?index=0", nil))
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
}
