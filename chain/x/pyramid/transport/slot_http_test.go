package transport

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

func slotFixture(t *testing.T) types.SlotSnapshot {
	t.Helper()
	v, err := types.ValidateGenesisState(types.DefaultGenesis())
	require.NoError(t, err)
	return types.SlotSnapshot{Rows: v.CompleteRows, Count: v.SlotCount,
		Root: v.GenesisSlotRoot, Pi: v.PiDigits, Phi: v.PhiDigits}
}

func TestSlotServiceProofAndBoundaries(t *testing.T) {
	snapshot := slotFixture(t)
	s := NewSlotService(func(context.Context) (types.SlotSnapshot, error) { return snapshot, nil })
	request := func(query string, proof bool, want int) SlotResponse {
		t.Helper()
		w := httptest.NewRecorder()
		s.Handler(proof).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/?"+query, nil))
		require.Equal(t, want, w.Code, w.Body.String())
		var out SlotResponse
		if want == http.StatusOK {
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
		}
		return out
	}
	for i, pair := range [][2]byte{{3,1},{1,6},{4,1},{1,8}} {
		out := request("index="+string(rune('0'+i)), true, 200)
		require.Equal(t, uint64(i), out.Index)
		require.Equal(t, pair, [2]byte{out.Pi, out.Phi})
		require.Equal(t, hex.EncodeToString(snapshot.Root[:]), out.GenesisRoot)
		if i == 0 {
			require.Nil(t, out.DecimalIndex)
		} else {
			require.NotNil(t, out.DecimalIndex)
			require.Equal(t, uint64(i-1), *out.DecimalIndex)
		}
		require.NotNil(t, out.Proof)
		p := merkle.GenesisProof{ProofVersion: out.Proof.ProofVersion, EncodingVersion: out.Proof.EncodingVersion,
			SlotCount: out.GenesisSlots, Root: snapshot.Root, Coordinate: merkle.Coordinate{Row: out.Row, Position: out.Position},
			Pi: out.Pi, Phi: out.Phi}
		for _, raw := range out.Proof.Siblings {
			b, err := hex.DecodeString(raw)
			require.NoError(t, err)
			require.Len(t, b, 32)
			var hash merkle.Hash
			copy(hash[:], b)
			p.Siblings = append(p.Siblings, hash)
		}
		require.NoError(t, merkle.VerifyGenesisProof(p, snapshot.Root, snapshot.Count))
		p.Pi = (p.Pi+1)%10
		require.Error(t, merkle.VerifyGenesisProof(p, snapshot.Root, snapshot.Count))
	}
	tree := s.tree
	require.Nil(t, request("row=2&position=2", false, 200).Proof)
	require.Same(t, tree, s.tree)
	request("index=4", true, 404)
	request("index=18446744073709551615", false, 404)
	request("index=1&index=2", true, 400)
	s.gate <- struct{}{}
	request("index=0", true, 503)
	<-s.gate
	snapshot.Pi[0] = '9'
	request("index=0", false, 503)
	require.Same(t, tree, s.tree)
}

func TestSlotServiceRejectsCorruptColdSnapshot(t *testing.T) {
	for _, mutate := range []func(*types.SlotSnapshot){
		func(s *types.SlotSnapshot){s.Phi[0]='x'},
		func(s *types.SlotSnapshot){s.Root[0]^=1},
		func(s *types.SlotSnapshot){s.Pi=append(s.Pi,'9')},
		func(s *types.SlotSnapshot){s.Rows=3},
	} {
		snapshot := slotFixture(t)
		mutate(&snapshot)
		service := NewSlotService(func(context.Context) (types.SlotSnapshot, error) { return snapshot, nil })
		w := httptest.NewRecorder()
		service.Handler(true).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/?index=0", nil))
		require.Equal(t, 503, w.Code)
		require.Nil(t, service.tree)
	}
}

func TestProductionProfileRejectsOtherRoot(t *testing.T) {
	s := types.SlotSnapshot{Rows:1000,Count:1000000,Pi:make([]byte,999999),Phi:make([]byte,999999)}
	_, err := s.Descriptor()
	require.ErrorContains(t, err, "pinned profile")
}
