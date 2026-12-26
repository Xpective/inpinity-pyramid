"use strict";
const MainnetReadiness=(()=>{
 const hash=x=>typeof x==="string"&&/^[a-f0-9]{64}$/.test(x);
 const workflows=["repository-checks","go-ci","sc-reference"];
 const ids=[...Array.from({length:6},(_,i)=>"F"+(i+1)),...Array.from({length:10},(_,i)=>"H"+(i+1))];
 // Python block_evidence.digest uses ensure_ascii=True. Escape UTF-16
 // code units separately, including surrogate pairs and DEL.
 const ascii=x=>JSON.stringify(x).replace(/[\x7f-\uffff]/g,ch=>"\\u"+ch.charCodeAt(0).toString(16).padStart(4,"0"));
 function canonical(x){
  if(x===null||typeof x==="boolean"||typeof x==="string")return ascii(x);
  if(typeof x==="number"){if(!Number.isSafeInteger(x))throw Error("integer field");return JSON.stringify(x);}
  if(Array.isArray(x))return "["+x.map(canonical).join(",")+"]";
  return "{"+Object.keys(x).sort().map(k=>canonical(k)+":"+canonical(x[k])).join(",")+"}";
 }
 function inspect(v){
  const b=v?.body;
  if(!hash(v?.report_sha256)||b?.schema!=="inpinity.mainnet-readiness.review.v1"||!(/^[a-f0-9]{40}$/).test(b.revision)||
    b.genesis_root!=="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"||!hash(b.masterplan_sha256)||!hash(b.ai_source_review_sha256)||
    typeof b.tracked_checkout_clean!=="boolean"||b.gate_count!==94||b.formal_acceptance_verified!==0||b.status!=="REVIEW_REQUIRED"||
    ["ci_source_authenticated","public_testnet_authorized","mainnet_authorized","migration_authorized","production_authorized","live_state_inspected","formal_gate_closure_inferred"].some(k=>b[k]!==false)||
    !Array.isArray(b.groups)||b.groups.length!==ids.length||!Array.isArray(b.ci)||b.ci.length!==workflows.length||!Array.isArray(b.ai_gates)||b.ai_gates.length!==10||
    !Array.isArray(b.tracked_module_directories)||b.tracked_module_directories.length>128)throw Error("readiness scope");
  let checked=0;
  b.groups.forEach((g,i)=>{
   const id=ids[i],count=id[0]==="F"?4:7;
   if(g.id!==id||g.source_presence_is_acceptance!==false||!Number.isSafeInteger(g.tracked_path_count)||g.tracked_path_count<0||!Array.isArray(g.gates)||g.gates.length!==count)throw Error("gate group");
   g.gates.forEach((r,j)=>{if(r.id!==id+"."+(j+1)||typeof r.document_checked!=="boolean"||r.acceptance_verified!==false)throw Error("gate scope");checked+=Number(r.document_checked);});
  });
  if(checked!==b.document_checked)throw Error("gate counts");
  // Older v1 reports may not contain the advisory review queue.
  if(b.review_priorities!==undefined){
   const p=b.review_priorities;
   if(p?.schema!=="inpinity.production-review-priorities.v1"||p.priority_order_proposed!==true||
      ["release_scope_approved","formal_acceptance_verified","automatic_activation"].some(k=>p[k]!==false)||
      !Array.isArray(p.queue)||p.queue.length!==16)throw Error("review priority scope");
   const seen=new Set();
   for(const q of p.queue){
    const g=b.groups.find(g=>g.id===q.group);
    if(!g||seen.has(q.group)||!["decision","security","runtime","operator","release"].includes(q.review_kind)||
       q.status!=="REVIEW_REQUIRED"||q.formal_acceptance_verified!==false||typeof q.next_acceptance!=="string"||q.next_acceptance.length<1||q.next_acceptance.length>500||
       !Array.isArray(q.gate_ids)||q.gate_ids.length!==g.gates.length||q.gate_ids.some((x,i)=>x!==g.gates[i].id))throw Error("review priority coverage");
    seen.add(q.group);
   }
  }
  const runs=new Set(),blockers=[];
  let success=0;
  b.ci.forEach((r,i)=>{
   const name=workflows[i],c=r.reported;
   if(r.name!==name||r.source_authenticated!==false||(c!==null&&(Object.keys(c).sort().join()!=='conclusion,head_sha,id,name,status'||runs.has(c.id)||c.name!==name||c.head_sha!==b.revision||!Number.isSafeInteger(c.id)||c.id<=0||!["queued","in_progress","completed"].includes(c.status)||
      (c.status==="completed"?!["success","failure","cancelled","skipped","timed_out","neutral","action_required","stale","startup_failure"].includes(c.conclusion):c.conclusion!==null))))throw Error("CI scope");
   if(c===null){blockers.push(name+":missing");return;}
   runs.add(c.id);
   if(c.status!=="completed")blockers.push(name+":"+c.status);
   else if(c.conclusion!=="success")blockers.push(name+":"+c.conclusion);
   else success++;
  });
  if(success!==b.reported_successful_workflows)throw Error("CI counts");
  if(!Array.isArray(b.reported_ci_blockers)||b.reported_ci_blockers.length!==blockers.length||
     blockers.some((reason,i)=>b.reported_ci_blockers[i]!==reason))throw Error("CI blockers");
  b.ai_gates.forEach((g,i)=>{if(g.id!=="AI-P0-"+String(i+1).padStart(2,"0")||!["open","blocked"].includes(g.status))throw Error("AI gates");});
  if(b.compiled_legacy_profile!==null&&(b.compiled_legacy_profile?.denom!=="stake"||b.compiled_legacy_profile.live_verified!==false||b.compiled_legacy_profile.scope!=="supplied-legacy-compiled-report-not-reexecuted"))throw Error("compiled scope");
  return b;
 }
 return {canonical,inspect};
})();
if(typeof module!=="undefined")module.exports=MainnetReadiness;
if(typeof document!=="undefined")(()=>{
 const el=x=>document.getElementById("ready-"+x);let current=null,busy=false;
 const clear=()=>{current=null;el("group").replaceChildren();el("group").disabled=true;el("gates").replaceChildren();el("ai").replaceChildren();el("release").textContent="";};
 const row=(parent,text)=>{const p=document.createElement("p");p.textContent=text;parent.append(p);};
 function render(){
  el("gates").replaceChildren();if(!current)return;
  const g=current.groups[Number(el("group").value)];
  row(el("gates"),g.tracked_path_count+" matching tracked paths (overlapping source inventory, not acceptance).");
  const q=current.review_priorities?.queue.find(x=>x.group===g.id);
  if(q)row(el("gates"),"Proposed review priority "+(current.review_priorities.queue.indexOf(q)+1)+"/16 · "+q.review_kind+" · "+q.next_acceptance);
  else row(el("gates"),"No review priority recorded in this report.");
  for(const r of g.gates)row(el("gates"),r.id+" · "+(r.document_checked?"document checked":"document open")+" · formal acceptance not verified");
 }
 el("group").onchange=render;
 async function run(local){
  if(busy)return;busy=true;clear();el("refresh").disabled=true;el("import").disabled=true;
  try{
   let v,pin=null;
   if(local){const r=await fetch("/api/v1/mainnet-readiness",{cache:"no-store",signal:AbortSignal.timeout(20000)});if(!r.ok)throw Error("HTTP "+r.status);v=await r.json();}
   else{const f=el("file").files[0];pin=el("pin").value.trim();if(!f||f.size>1048576||!(/^[a-f0-9]{64}$/).test(pin))throw Error("file and retained hash required");v=JSON.parse(await f.text());}
   const b=MainnetReadiness.inspect(v),sha=Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",new TextEncoder().encode(MainnetReadiness.canonical(b)))),x=>x.toString(16).padStart(2,"0")).join("");
   if(sha!==v.report_sha256||(pin!==null&&sha!==pin))throw Error("report digest mismatch");
   current=b;el("release").textContent=JSON.stringify({revision:b.revision,tracked_checkout_clean:b.tracked_checkout_clean,ci:b.ci,reported_ci_blockers:b.reported_ci_blockers,compiled_legacy_profile:b.compiled_legacy_profile,tracked_module_directories:b.tracked_module_directories},null,2);
   b.groups.forEach((g,i)=>el("group").add(new Option(g.id+" · "+g.label,i)));el("group").disabled=false;render();
   for(const g of b.ai_gates)row(el("ai"),g.id+" · "+g.status+" · "+g.reason);
   el("status").textContent="Review required · 0 / 94 formal acceptances verified · "+(local?"local checkout":"pinned imported report")+" · "+b.reported_successful_workflows+"/"+b.ci.length+" CI successes reported · unauthenticated · no activation.";
  }catch(e){clear();el("status").textContent="Unavailable: "+e.message;}
  finally{busy=false;el("refresh").disabled=false;el("import").disabled=false;}
 }
 el("refresh").onclick=()=>run(true);el("import").onclick=()=>run(false);run(true);
})();
