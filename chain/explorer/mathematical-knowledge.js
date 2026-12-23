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
 return {canonical,inspect,connected};
})();
if(typeof module!=="undefined")module.exports=MathKnowledge;
if(typeof document!=="undefined")(()=>{
 const el=x=>document.getElementById("math-"+x);let b=null;
 function clear(){b=null;el("node").replaceChildren();el("filter").replaceChildren(new Option("All",""));el("detail").textContent="";el("edges").replaceChildren();}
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
 el("load").onclick=async()=>{
  clear();el("load").disabled=true;
  try{
   const f=el("file").files[0],pin=el("pin").value.trim();
   if(!f||f.size>2097152||!(/^[a-f0-9]{64}$/).test(pin))throw Error("graph file and retained digest required");
   const v=JSON.parse(await f.text()),body=MathKnowledge.inspect(v);
   const sha=async x=>Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",new TextEncoder().encode(MathKnowledge.canonical(x)))),v=>v.toString(16).padStart(2,"0")).join("");
   if(await sha(body)!==pin||v.graph_sha256!==pin)throw Error("graph digest mismatch");
   for(const n of body.nodes){const {id,...value}=n;if(await sha(value)!==id)throw Error("node digest mismatch");}
   b=body;for(const k of [...new Set(b.nodes.map(n=>n.kind))].sort())el("filter").add(new Option(k,k));fill();
   el("status").textContent=b.nodes.length+" nodes · "+b.edges.length+" relations · digest matched; arithmetic verification remains in CLI.";
  }catch(e){clear();el("status").textContent="Rejected: "+e.message;}
  finally{el("load").disabled=false;}
 };
})();
