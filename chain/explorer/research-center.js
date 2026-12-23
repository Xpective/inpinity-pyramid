"use strict";
const ResearchCenter=(()=>{
 const hash=x=>typeof x==="string"&&/^[a-f0-9]{64}$/.test(x);
 const integer=x=>Number.isSafeInteger(x)&&x>=0;
 // The report contains only ASCII schema strings, integers, bools,
 // arrays and maps. Reproduce the repository's sorted compact JSON.
 function canonical(x){
  if(x===null||typeof x==="boolean"||typeof x==="number")return JSON.stringify(x);
  if(typeof x==="string"){if(/[^\x20-\x7e]/.test(x))throw Error("non-ASCII report");return JSON.stringify(x);}
  if(Array.isArray(x))return "["+x.map(canonical).join(",")+"]";
  return "{"+Object.keys(x).sort().map(k=>canonical(k)+":"+canonical(x[k])).join(",")+"}";
 }
 function inspect(v){
  const b=v?.body,r=b?.review;
  if(!hash(v?.report_sha256)||b?.schema!=="inpinity.research-center.v1"||!hash(b.history_head)||!integer(b.checkpoints)||b.checkpoints<1||b.checkpoints>64||
    b.archive_recomputed!==true||b.history_externally_pinned!==true||b.learning_mutated!==false||b.economic_rights!==false||b.production_authorized!==false||
    r?.schema!=="inpinity.research-review.v1"||r.genesis_root!=="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"||
    ![r.plan_sha256,r.roster_sha256,r.assignment_sha256].every(hash)||!integer(r.target_digits)||r.target_digits<3||r.target_digits>2000000||
    !integer(r.total_intervals)||r.total_intervals<1||r.total_intervals>256||!integer(r.reviewed_intervals)||r.reviewed_intervals<1||
    r.reviewed_intervals>r.total_intervals||r.all_intervals_covered!==(r.reviewed_intervals===r.total_intervals)||
    r.signatures_verified!==true||r.each_interval_recomputed!==true||
    ["final_prefix_verified","human_identity_authenticated","proof_of_effort","learning_mutated","economic_rights","production_authorized"].some(k=>r[k]!==false)||
    !Array.isArray(r.contributions)||r.contributions.length!==r.reviewed_intervals||!Array.isArray(r.workers)||r.workers.length<1||r.workers.length>64)throw Error("research evidence scope");
  let previous="",assigned=0;const keys=new Map();
  for(const w of r.workers){
   if(!hash(w.worker_public_key)||w.worker_public_key<=previous||![w.assigned_intervals,w.reviewed_intervals,w.reviewed_terms].every(integer)||w.reviewed_intervals>w.assigned_intervals)throw Error("worker counts");
   keys.set(w.worker_public_key,{n:0,t:0});previous=w.worker_public_key;assigned+=w.assigned_intervals;
  }
  if(assigned!==r.total_intervals)throw Error("assignment total");
  let prior=-1;
  for(const p of r.contributions){
   const x=keys.get(p.worker_public_key);
   if(!x||!integer(p.index)||p.index<=prior||p.index>=r.total_intervals||!Array.isArray(p.range)||p.range.length!==2||
      !p.range.every(integer)||p.range[1]<=p.range[0]||p.range[1]>150000||!hash(p.part_sha256)||!hash(p.contribution_sha256))throw Error("interval inventory");
   x.n++;x.t+=p.range[1]-p.range[0];prior=p.index;
  }
  for(const w of r.workers){const x=keys.get(w.worker_public_key);if(x.n!==w.reviewed_intervals||x.t!==w.reviewed_terms)throw Error("worker totals mismatch");}
  return b;
 }
 return {canonical,inspect};
})();
if(typeof module!=="undefined")module.exports=ResearchCenter;
if(typeof document!=="undefined")(()=>{
 const el=x=>document.getElementById("research-"+x);
 function clear(){el("workers").replaceChildren();el("context").textContent="";el("count").textContent="";el("progress").max=1;el("progress").value=0;}
 el("load").onclick=async()=>{
  clear();el("load").disabled=true;
  try{
   const f=el("file").files[0],pin=el("pin").value.trim();
   if(!f||f.size>524288||!(/^[a-f0-9]{64}$/).test(pin))throw Error("report and retained digest required");
   const v=JSON.parse(await f.text()),b=ResearchCenter.inspect(v);
   const raw=new TextEncoder().encode(ResearchCenter.canonical(b));
   const digest=Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",raw)),x=>x.toString(16).padStart(2,"0")).join("");
   if(digest!==pin||v.report_sha256!==pin)throw Error("report digest mismatch");
   const r=b.review;el("progress").max=r.total_intervals;el("progress").value=r.reviewed_intervals;
   el("count").textContent=r.reviewed_intervals+" / "+r.total_intervals+" intervals · "+r.target_digits.toLocaleString("en-US")+" target decimal digits · final prefix not verified";
   for(const w of r.workers){const p=document.createElement("p");p.textContent=w.worker_public_key.slice(0,16)+"… · "+w.reviewed_intervals+" / "+w.assigned_intervals+" intervals · "+w.reviewed_terms+" reviewed terms";el("workers").append(p);}
   el("context").textContent=JSON.stringify({history_head:b.history_head,checkpoints:b.checkpoints,plan_sha256:r.plan_sha256,assignment_sha256:r.assignment_sha256,learning_mutated:false,economic_rights:false},null,2);
   el("status").textContent="Pinned report digest matched · CLI reported recomputation · browser did not reverify arithmetic or signatures.";
  }catch(e){clear();el("status").textContent="Rejected: "+e.message;}
  finally{el("load").disabled=false;}
 };
})();
