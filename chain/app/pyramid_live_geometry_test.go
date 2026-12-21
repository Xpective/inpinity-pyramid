package app

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/transport"
)

// Opt-in read-only test of the actual daemon HTTP route.
func TestLivePyramidGeometryProduction(t *testing.T) {
	if os.Getenv("INPINITY_LIVE_GEOMETRY") != "1" {
		t.Skip("set INPINITY_LIVE_GEOMETRY=1 with the local million-slot testchain running")
	}
	_, expected := loadProductionGenesis(t)
	client := &http.Client{Timeout: 10 * time.Second}
	const endpoint = "http://127.0.0.1:1317/inpinity/pyramid/v1/geometry?"
	for _, tc := range []struct {
		query string
		index uint64
		within bool
	}{
		{"row=1&position=1", 0, true},
		{"row=1000&position=1", 998001, true},
		{"row=1000&position=1000", 999000, true},
		{"row=1000&position=1999", 999999, true},
		{"index=1000000", 1000000, false},
		{"index=18446744073709551615", ^uint64(0), false},
	} {
		resp, err := client.Get(endpoint + tc.query)
		require.NoError(t, err)
		var data transport.GeometryResponse
		err = json.NewDecoder(resp.Body).Decode(&data)
		resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.NoError(t, err)
		require.Equal(t, tc.index, data.Index)
		require.Equal(t, tc.within, data.WithinGenesis)
		require.Equal(t, int64(data.Position)-int64(data.Row), data.Distance)
		require.Equal(t, data.Row*(data.Row-1), data.AxisIndex)
		require.Equal(t, data.FirstIndex+data.Mirror-1, data.MirrorIndex)
		require.Equal(t, data.Position == data.Row, data.Axis)
		if data.Row < 1<<32 {
			require.NotNil(t, data.NextAxisIndex)
			require.Equal(t, data.Row*(data.Row+1), *data.NextAxisIndex)
		} else {
			require.Nil(t, data.NextAxisIndex)
		}
		require.Equal(t, tc.index == 0, data.Origin)
		require.Equal(t, 2*data.Row-1, data.Width)
		require.Equal(t, (data.Row-1)*(data.Row-1), data.FirstIndex)
		require.Equal(t, data.Width-1, data.LastIndex-data.FirstIndex)
		require.Equal(t, expected.SlotCount, data.GenesisSlots)
		require.Equal(t, hex.EncodeToString(expected.GenesisSlotRoot[:]), data.GenesisRoot)
		t.Logf("PASS %s: %s (%d,%d), row width=%d", tc.query, data.Scope, data.Row, data.Position, data.Width)
	}
	for _, query := range []string{"row=1&position=2", "row=2&position=0", "row=2&position=4"} {
		resp, err := client.Get(endpoint + query)
		require.NoError(t, err)
		resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	}
}
