"use strict";
const MathKnowledge=(()=>{
 const hash=x=>typeof x==="string"&&/^[a-f0-9]{64}$/.test(x);
 function canonical(x){
  if(x===null||typeof x==="boolean")return JSON.stringify(x);
  if(typeof x==="number"){if(!Number.isSafeInteger(x))throw Error("integer scope");return JSON.stringify(x);}
  if(typeof x==="string"){if(/[^\x20-\x7e]/.test(x))throw Error("ASCII scope");return JSON.stringify(x);}
  if(Array.isArray(x))return "["+x.map(canonical).join(",")+"]";
  return "{"+Object.keys(x).sort().map(k=>canonical(k)+":"+canonical(x[k])).join(",")+"}";
 }
 const kinds=["fibonacci-v1","prime-list-v1","sqrt2-prefix-v1","e-prefix-v1","pi-phi-prefix-v1","strict-interval"];
 const relations=["bounds-phi-by-consecutive-ratios","establishes-strict-decimal-interval","recomputed-short-prefix-interval","listed-primes-dividing-fibonacci","strictly-less-than-by-disjoint-bounds"];
 function inspect(v){
  const b=v?.body;
  if(!hash(v?.graph_sha256)||b?.schema!=="inpinity.mathematical-graph.v1"||b.genesis_root!=="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"||!hash(b.selection_sha256)||
    b.all_selected_certificates_recomputed!==true||["inferred_unverified_relations","model_weights_mutated","economic_rights","production_authorized"].some(k=>b[k]!==false)||
    !Array.isArray(b.nodes)||b.nodes.length<1||b.nodes.length>36||!Array.isArray(b.edges)||b.edges.length>700||!Array.isArray(b.certificates)||b.certificates.length<1||b.certificates.length>12)throw Error("graph scope");
  const tasks=new Set(),ids=new Set();
  for(const c of b.certificates){if(![c.task_sha256,c.authority_sha256,c.certificate_sha256,c.result_sha256].every(hash)||tasks.has(c.task_sha256))throw Error("certificate inventory");tasks.add(c.task_sha256);}
  for(const n of b.nodes){if(!hash(n.id)||ids.has(n.id)||!tasks.has(n.task_sha256)||!kinds.includes(n.kind))throw Error("node inventory");ids.add(n.id);}
  for(const e of b.edges){if(!ids.has(e.from)||!ids.has(e.to)||e.from===e.to||!relations.includes(e.relation))throw Error("edge inventory");}
  return b;
 }
 function connected(b,id){return b.edges.filter(e=>e.from===id||e.to===id);}
 function inspectHypothesis(v,b,graphPin){
  const r=v?.body;
  if(!hash(v?.report_sha256)||r?.schema!=="inpinity.mathematical-hypothesis.review.v1"||r.graph_sha256!==graphPin||!hash(r.request_sha256)||
    r.bounded_question_only!==true||["automatic_learning","economic_rights","production_authorized"].some(k=>r[k]!==false)||
    !["established","refuted","inconclusive"].includes(r.verdict)||
    !["constant-less-than-v1","fibonacci-prime-v1","fibonacci-divisible-v1","all-listed-primes-odd-v1"].includes(r.request?.kind)||
    !r.witness||typeof r.witness!=="object"||Array.isArray(r.witness)||
    !Array.isArray(r.evidence_nodes)||r.evidence_nodes.length>2||new Set(r.evidence_nodes).size!==r.evidence_nodes.length||
    r.evidence_nodes.some(id=>!b.nodes.some(n=>n.id===id))||(r.verdict!=="inconclusive"&&r.evidence_nodes.length===0))throw Error("hypothesis scope or graph mismatch");
  return r;
 }
 return {canonical,inspect,connected,inspectHypothesis};
})();
if(typeof module!=="undefined")module.exports=MathKnowledge;
if(typeof document!=="undefined")(()=>{
 const el=x=>document.getElementById("math-"+x);let b=null,graphPin=null,generation=0;
 function clearHyp(){el("hyp-detail").textContent="";el("hyp-nodes").replaceChildren();el("hyp-status").textContent="No report loaded."}
 function clear(){generation++;b=null;graphPin=null;clearHyp();el("hyp-load").disabled=true;el("node").replaceChildren();el("filter").replaceChildren(new Option("All",""));el("detail").textContent="";el("edges").replaceChildren();}
 function render(){
  el("edges").replaceChildren();const n=b?.nodes.find(x=>x.id===el("node").value);
  el("detail").textContent=n?JSON.stringify(n,null,2):"";
  if(!n)return;
  for(const e of MathKnowledge.connected(b,n.id)){
   const other=b.nodes.find(x=>x.id===(e.from===n.id?e.to:e.from));
   const row=document.createElement("p"),button=document.createElement("button");
   row.textContent=(e.from===n.id?"→ ":"← ")+e.relation+" ";
   button.textContent=other.kind+" · "+other.id.slice(0,10);
   button.onclick=()=>{el("filter").value="";fill(other.id);};row.append(button);el("edges").append(row);
  }
 }
 function fill(id){el("node").replaceChildren();for(const n of b.nodes.filter(n=>!el("filter").value||n.kind===el("filter").value))el("node").add(new Option(n.kind+" · "+n.id.slice(0,12),n.id));if(id)el("node").value=id;render();}
 el("filter").onchange=()=>{if(b)fill();};el("node").onchange=render;
 const sha=async x=>Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",new TextEncoder().encode(MathKnowledge.canonical(x)))),v=>v.toString(16).padStart(2,"0")).join("");
 el("hyp-load").onclick=async()=>{
  if(!b)return;
  clearHyp();el("hyp-load").disabled=true;const observed=generation,loaded=b,pinned=graphPin;
  try{
   const f=el("hyp-file").files[0],pin=el("hyp-pin").value.trim();
   if(!f||f.size>524288||!(/^[a-f0-9]{64}$/).test(pin))throw Error("report and retained digest required");
   const v=JSON.parse(await f.text()),r=MathKnowledge.inspectHypothesis(v,loaded,pinned);
   if(await sha(r)!==pin||v.report_sha256!==pin||await sha(r.request)!==r.request_sha256)throw Error("hypothesis digest mismatch");
   if(observed!==generation)return;
   el("hyp-detail").textContent=JSON.stringify({verdict:r.verdict,request:r.request,witness:r.witness},null,2);
   for(const id of r.evidence_nodes){const button=document.createElement("button");button.type="button";button.textContent="Evidence "+id.slice(0,12);button.onclick=()=>{el("filter").value="";fill(id);};el("hyp-nodes").append(button);}
   el("hyp-status").textContent="Pinned hypothesis report · "+r.verdict+" · matches graph; CLI arithmetic not repeated here.";
  }catch(e){if(observed===generation){clearHyp();el("hyp-status").textContent="Rejected: "+e.message;}}
  finally{if(observed===generation)el("hyp-load").disabled=false;}
 };
 el("load").onclick=async()=>{
  clear();el("load").disabled=true;
  try{
   const f=el("file").files[0],pin=el("pin").value.trim();
   if(!f||f.size>2097152||!(/^[a-f0-9]{64}$/).test(pin))throw Error("graph file and retained digest required");
   const v=JSON.parse(await f.text()),body=MathKnowledge.inspect(v);
   const sha=async x=>Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",new TextEncoder().encode(MathKnowledge.canonical(x)))),v=>v.toString(16).padStart(2,"0")).join("");
   if(await sha(body)!==pin||v.graph_sha256!==pin)throw Error("graph digest mismatch");
   for(const n of body.nodes){const {id,...value}=n;if(await sha(value)!==id)throw Error("node digest mismatch");}
   b=body;graphPin=pin;el("hyp-load").disabled=false;for(const k of [...new Set(b.nodes.map(n=>n.kind))].sort())el("filter").add(new Option(k,k));fill();
   el("status").textContent=b.nodes.length+" nodes · "+b.edges.length+" relations · digest matched; arithmetic verification remains in CLI.";
  }catch(e){clear();el("status").textContent="Rejected: "+e.message;}
  finally{el("load").disabled=false;}
 };
})();
