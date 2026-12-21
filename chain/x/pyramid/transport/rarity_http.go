package transport

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)

// RarityHandler is descriptive only and shares the existing proof-tree gate.
func (s *SlotService) RarityHandler(mode string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Cache-Control","no-store")
		if r.Method!="GET" {w.Header().Set("Allow","GET");http.Error(w,"method not allowed",405);return}
		if len(r.URL.RawQuery)>180 {http.Error(w,"invalid query",400);return}
		var index uint64
		tier,feature:="all","all"
		var min,max uint64=0,uint64(rarity.MaxScoreV1)
		switch mode {
		case "slot":
			c,err:=geometryRequest(r.URL.RawQuery)
			if err!=nil {http.Error(w,"invalid coordinate",400);return}
			index=c.Index
		case "census":
			if r.URL.RawQuery!="" {http.Error(w,"unexpected query",400);return}
		case "search":
			q,err:=url.ParseQuery(r.URL.RawQuery)
			if err!=nil {http.Error(w,"invalid query",400);return}
			for k,v:=range q {
				if len(v)!=1 {http.Error(w,"duplicate query",400);return}
				switch k {
				case "start": index,err=decimal(v[0])
				case "tier": tier=v[0]
				case "feature": feature=v[0]
				case "min": min,err=decimal(v[0])
				case "max": max,err=decimal(v[0])
				default: http.Error(w,"unknown query",400);return
				}
				if err!=nil {http.Error(w,"invalid query",400);return}
			}
			if min>max||max>uint64(rarity.MaxScoreV1) {http.Error(w,"invalid score range",400);return}
		default: http.Error(w,"unknown mode",404);return
		}
		select {
		case s.gate<-struct{}{}: defer func(){<-s.gate}()
		default: w.Header().Set("Retry-After","1");http.Error(w,"slot service busy",503);return
		}
		ctx,cancel:=context.WithTimeout(r.Context(),15*time.Second)
		defer cancel()
		snap,err:=s.load(ctx)
		if err!=nil {http.Error(w,"Genesis snapshot unavailable",503);return}
		d,err:=snap.Descriptor()
		if err!=nil||(s.tree!=nil&&d!=s.descriptor) {http.Error(w,"Genesis descriptor inconsistent",503);return}
		if index>=d.Count {http.Error(w,"outside committed Genesis",404);return}
		if s.tree==nil {
			tree,err:=merkle.BuildGenesisProofTree(snap.Pi,snap.Phi,d.Count,snap.Root)
			if err!=nil||ctx.Err()!=nil {http.Error(w,"Genesis root verification unavailable",503);return}
			s.tree,s.descriptor=tree,d
		}
		var result any
		switch mode {
		case "slot": result,err=rarity.AnalyzeV1(index,snap.Pi,snap.Phi)
		case "census": result,err=rarity.CountV1(d.Rows,snap.Pi,snap.Phi)
		case "search":
			result,err=rarity.SearchV1(index,tier,feature,uint32(min),uint32(max),snap.Pi,snap.Phi)
			if err!=nil {http.Error(w,"invalid search",400);return}
		}
		if err!=nil||ctx.Err()!=nil {http.Error(w,"rarity unavailable",503);return}
		w.Header().Set("Content-Type","application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"schema":"inpinity.pyramid.rarity.v1","policy":rarity.PolicyV1,
			"genesis_root":hex.EncodeToString(d.Root[:]),"genesis_slots":d.Count,
			"classification":"descriptive_only","economic_rights":false,"result":result})
	})
}
