package app

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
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
		{"row=1000&position=1999", 999999, true},
		{"index=1000000", 1000000, false},
		{"index=18446744073709551615", ^uint64(0), false},
	} {
		resp, err := client.Get(endpoint + tc.query)
		require.NoError(t, err)
		var data keeper.GeometryResponse
		err = json.NewDecoder(resp.Body).Decode(&data)
		resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.NoError(t, err)
		require.Equal(t, tc.index, data.Index)
		require.Equal(t, tc.within, data.WithinGenesis)
		require.Equal(t, expected.SlotCount, data.GenesisSlots)
		require.Equal(t, hex.EncodeToString(expected.GenesisSlotRoot[:]), data.GenesisRoot)
		t.Logf("PASS %s: %s (%d,%d)", tc.query, data.Scope, data.Row, data.Position)
	}
}
