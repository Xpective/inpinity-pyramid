package rangestore

import(
 "context"
 "encoding/json"
 "net/http"
 "strconv"
 "time"
)
// ProofHandler is an unregistered read-only candidate for Explorer/AI.
// The injected loader must read a committed SDK snapshot, never a request
// selected mutable context. Rate gate limits expensive proof construction.
func ProofHandler(load func(context.Context,uint64)(SlotProof,error))http.Handler{
 gate:=make(chan struct{},1)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  if r.Method!=http.MethodGet{w.Header().Set("Allow","GET");http.Error(w,"method not allowed",405);return}
  q:=r.URL.Query();if len(q)!=1||len(q["slot"])!=1{http.Error(w,"invalid slot",400);return}
  raw:=q.Get("slot");slot,err:=strconv.ParseUint(raw,10,64)
  if err!=nil||strconv.FormatUint(slot,10)!=raw||slot<=1000000{http.Error(w,"invalid extension slot",400);return}
  select{case gate<-struct{}{}:defer func(){<-gate}();default:http.Error(w,"busy",503);return}
  ctx,cancel:=context.WithTimeout(r.Context(),15*time.Second);defer cancel()
  if load==nil{http.Error(w,"unavailable",503);return}
  proof,err:=load(ctx,slot)
  if err!=nil||ctx.Err()!=nil||proof.Slot!=slot||VerifyProof(proof,proof.ManifestPin)!=nil{http.Error(w,"unverified or unavailable",503);return}
  w.Header().Set("Content-Type","application/json")
  // Encode all uint64 values as strings in the external response to avoid
  // JS precision loss. The manifest pin uses the original integer schema.
  _=json.NewEncoder(w).Encode(map[string]any{"schema":"inpinity.range-proof.study.v1","slot":raw,
   "manifest_pin":proof.ManifestPin,"first":strconv.FormatUint(proof.Manifest.First,10),
   "last":strconv.FormatUint(proof.Manifest.Last,10),"count":strconv.FormatUint(proof.Manifest.Count,10),
   "range_root":proof.Manifest.RangeRoot,"pi":proof.Pi,"phi":proof.Phi,"siblings":proof.Siblings,
   "score":proof.Score,"score_authenticated_by_path":false,"independent_chain_trust":false,"economic_rights":false})
 })
}
