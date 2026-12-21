package transport

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/analysis"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
)

// SymmetryHandler shares the single slot-proof gate and immutable tree.
// No new Merkle tree, store, reward, or consensus rule is introduced.
func (s *SlotService) SymmetryHandler(census bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Cache-Control","no-store")
		if r.Method!=http.MethodGet {
			w.Header().Set("Allow",http.MethodGet)
			http.Error(w,"method not allowed",405)
			return
		}
		var row uint64
		if census {
			if r.URL.RawQuery!="" {http.Error(w,"unexpected query",400);return}
		} else {
			if len(r.URL.RawQuery)>32 {http.Error(w,"invalid row",400);return}
			q,err:=url.ParseQuery(r.URL.RawQuery)
			if err!=nil || len(q)!=1 || len(q["row"])!=1 {http.Error(w,"invalid row",400);return}
			row,err=decimal(q.Get("row"))
			if err!=nil || row==0 || row>1000 {http.Error(w,"invalid row",400);return}
		}
		select {
		case s.gate<-struct{}{}:
			defer func(){<-s.gate}()
		default:
			w.Header().Set("Retry-After","1")
			http.Error(w,"slot service busy",503)
			return
		}
		ctx,cancel:=context.WithTimeout(r.Context(),15*time.Second)
		defer cancel()
		snap,err:=s.load(ctx)
		if err!=nil {http.Error(w,"Genesis snapshot unavailable",503);return}
		d,err:=snap.Descriptor()
		if err!=nil || (s.tree!=nil && d!=s.descriptor) {
			http.Error(w,"Genesis descriptor inconsistent",503);return
		}
		if row>d.Rows {http.Error(w,"row outside Genesis",404);return}
		if s.tree==nil {
			tree,err:=merkle.BuildGenesisProofTree(snap.Pi,snap.Phi,d.Count,snap.Root)
			if err!=nil || ctx.Err()!=nil {http.Error(w,"Genesis root verification unavailable",503);return}
			s.tree,s.descriptor=tree,d
		}
		var result any
		if census {result,err=analysis.CountGenesis(d.Rows,snap.Pi,snap.Phi)
		} else {result,err=analysis.ObserveRow(row,snap.Pi,snap.Phi)}
		if err!=nil || ctx.Err()!=nil {http.Error(w,"symmetry unavailable",503);return}
		w.Header().Set("Content-Type","application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"schema":"inpinity.pyramid.symmetry.v1","genesis_root":hex.EncodeToString(d.Root[:]),
			"genesis_slots":d.Count,"classification":"deterministic_observation",
			"consensus_mutated":false,"reward_reserved":false,"result":result,
		})
	})
}
