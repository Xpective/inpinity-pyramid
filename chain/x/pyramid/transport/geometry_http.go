package transport

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

// GeometryResponse distinguishes mathematical coordinates from the finite
// Genesis commitment. All integer fields use strings for lossless JSON.
type GeometryResponse struct {
	geometry.Coordinate
	geometry.AxisRelations
	Schema        string `json:"schema"`
	GenesisRows   uint64 `json:"genesis_rows,string"`
	GenesisSlots  uint64 `json:"genesis_slots,string"`
	GenesisRoot   string `json:"genesis_root"`
	WithinGenesis bool   `json:"within_genesis"`
	Scope         string `json:"scope"`
	FirstIndex    uint64 `json:"row_first_index,string"`
	LastIndex     uint64 `json:"row_last_index,string"`
	Origin        bool   `json:"origin"`
}

func decimal(s string) (uint64, error) {
	if len(s) == 0 || len(s) > 20 || (len(s) > 1 && s[0] == '0') {
		return 0, errors.New("invalid canonical decimal")
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errors.New("invalid canonical decimal")
		}
	}
	return strconv.ParseUint(s, 10, 64)
}

func geometryRequest(raw string) (geometry.Coordinate, error) {
	if len(raw) > 128 {
		return geometry.Coordinate{}, errors.New("query too long")
	}
	q, err := url.ParseQuery(raw)
	if err != nil {
		return geometry.Coordinate{}, err
	}
	if len(q) == 1 && len(q["index"]) == 1 {
		index, err := decimal(q.Get("index"))
		if err != nil {
			return geometry.Coordinate{}, err
		}
		row, pos := geometry.FromGlobalIndex(index)
		return geometry.Describe(row, pos)
	}
	if len(q) == 2 && len(q["row"]) == 1 && len(q["position"]) == 1 {
		row, err := decimal(q.Get("row"))
		if err != nil {
			return geometry.Coordinate{}, err
		}
		pos, err := decimal(q.Get("position"))
		if err != nil {
			return geometry.Coordinate{}, err
		}
		return geometry.Describe(row, pos)
	}
	return geometry.Coordinate{}, errors.New("provide index OR row and position")
}

// GeometryHTTPHandler is an HTTP adapter to the existing native GenesisInfo
// query. It never writes state, trusts no caller-supplied Genesis parameters,
// and provides no Merkle proof, allocation right or digit beyond Genesis.
func GeometryHTTPHandler(load func(context.Context) (*types.QueryGenesisInfoResponse, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		c, err := geometryRequest(r.URL.RawQuery)
		if err != nil {
			http.Error(w, "invalid geometry coordinate", http.StatusBadRequest)
			return
		}
		bounds, err := geometry.DescribeRow(c.Row)
		if err != nil {
			http.Error(w, "invalid row bounds", http.StatusBadRequest)
			return
		}
		axis, err := geometry.DescribeAxis(c.Row, c.Position)
		if err != nil {
			http.Error(w, "invalid axis relations", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		info, err := load(ctx)
		if err != nil || info == nil || len(info.GenesisSlotRoot) != sha256.Size {
			http.Error(w, "Genesis metadata unavailable", http.StatusServiceUnavailable)
			return
		}
		within, err := geometry.WithinGenesis(c.Index, info.CompleteRows, info.SlotCount)
		if err != nil || info.PiDigitsLength != info.SlotCount-1 || info.PhiDigitsLength != info.SlotCount-1 {
			http.Error(w, "Genesis metadata inconsistent", http.StatusServiceUnavailable)
			return
		}
		scope := "virtual_coordinate"
		if within {
			scope = "genesis_coordinate"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(GeometryResponse{
			Coordinate: c, AxisRelations: axis, Schema: "inpinity.pyramid.geometry.v1",
			GenesisRows: info.CompleteRows, GenesisSlots: info.SlotCount,
			GenesisRoot: hex.EncodeToString(info.GenesisSlotRoot), WithinGenesis: within, Scope: scope,
			FirstIndex: bounds.FirstIndex, LastIndex: bounds.LastIndex, Origin: c.Index == 0,
		})
	})
}
