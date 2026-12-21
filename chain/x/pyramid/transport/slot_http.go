package transport

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

// SlotResponse binds the coordinates to numeric digit bytes and the existing
// draft leaf. A proof is membership only, never ownership or chain finality.
type SlotResponse struct {
	geometry.Coordinate
	Schema string `json:"schema"`
	Scope string `json:"scope"`
	DecimalIndex *uint64 `json:"decimal_index,string"`
	Pi byte `json:"pi"`
	Phi byte `json:"phi"`
	GenesisRows uint64 `json:"genesis_rows,string"`
	GenesisSlots uint64 `json:"genesis_slots,string"`
	GenesisRoot string `json:"genesis_root"`
	PiSHA256 string `json:"pi_sha256"`
	PhiSHA256 string `json:"phi_sha256"`
	LeafHash string `json:"leaf_hash"`
	MerkleStatus string `json:"merkle_status"`
	Proof *SlotProof `json:"proof,omitempty"`
}

type SlotProof struct {
	ProofVersion uint32 `json:"proof_version"`
	EncodingVersion uint32 `json:"encoding_version"`
	Siblings []string `json:"siblings"`
}

// SlotService retains at most one immutable tree, shares it between routes,
// rejects concurrent work instead of queueing, and fails closed on descriptor
// drift. Rebuilding after an authorized future migration requires a new process.
type SlotService struct {
	load func(context.Context) (types.SlotSnapshot, error)
	gate chan struct{}
	tree *merkle.GenesisProofTree
	descriptor types.SlotDescriptor
}

func NewSlotService(load func(context.Context) (types.SlotSnapshot, error)) *SlotService {
	return &SlotService{load: load, gate: make(chan struct{}, 1)}
}

func (s *SlotService) Handler(includeProof bool) http.Handler {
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
		select {
		case s.gate <- struct{}{}:
			defer func(){ <-s.gate }()
		default:
			w.Header().Set("Retry-After", "1")
			http.Error(w, "slot service busy", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		snapshot, err := s.load(ctx)
		if err != nil {
			http.Error(w, "Genesis snapshot unavailable", http.StatusServiceUnavailable)
			return
		}
		d, err := snapshot.Descriptor()
		if err != nil || (s.tree != nil && d != s.descriptor) {
			http.Error(w, "Genesis descriptor inconsistent", http.StatusServiceUnavailable)
			return
		}
		if c.Index >= d.Count {
			http.Error(w, "coordinate outside committed Genesis", http.StatusNotFound)
			return
		}
		if ctx.Err() != nil {
			http.Error(w, "slot query expired", http.StatusServiceUnavailable)
			return
		}
		if s.tree == nil {
			tree, err := merkle.BuildGenesisProofTree(snapshot.Pi, snapshot.Phi, d.Count, snapshot.Root)
			if err != nil || ctx.Err() != nil {
				http.Error(w, "Genesis root verification unavailable", http.StatusServiceUnavailable)
				return
			}
			s.tree, s.descriptor = tree, d
		}
		p, err := s.tree.Proof(merkle.Coordinate{Row: c.Row, Position: c.Position})
		if err != nil || merkle.VerifyGenesisProof(p, snapshot.Root, d.Count) != nil {
			http.Error(w, "slot membership verification failed", http.StatusServiceUnavailable)
			return
		}
		leaf, err := merkle.SlotLeafHash(c.Row, c.Position, p.Pi, p.Phi)
		if err != nil {
			http.Error(w, "slot leaf unavailable", http.StatusServiceUnavailable)
			return
		}
		out := SlotResponse{Coordinate: c, Schema: "inpinity.pyramid.slot.v1",
			Scope: "genesis_coordinate", Pi: p.Pi, Phi: p.Phi, GenesisRows: d.Rows,
			GenesisSlots: d.Count, GenesisRoot: hex.EncodeToString(d.Root[:]),
			PiSHA256: hex.EncodeToString(d.PiSHA256[:]), PhiSHA256: hex.EncodeToString(d.PhiSHA256[:]),
			LeafHash: hex.EncodeToString(leaf[:]), MerkleStatus: "DRAFT_NOT_FROZEN"}
		if c.Index != 0 {
			index, err := geometry.DecimalIndex(c.Row, c.Position)
			if err != nil {
				http.Error(w, "decimal index unavailable", http.StatusServiceUnavailable)
				return
			}
			out.DecimalIndex = &index
		}
		if includeProof {
			out.Proof = &SlotProof{ProofVersion: p.ProofVersion, EncodingVersion: p.EncodingVersion,
				Siblings: make([]string, len(p.Siblings))}
			for i, sibling := range p.Siblings {
				out.Proof.Siblings[i] = hex.EncodeToString(sibling[:])
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	})
}
