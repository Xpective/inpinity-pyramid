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
 function inspectQueue(v){
  const b=v?.body;
  if(!hash(v?.report_sha256)||b?.schema!=="inpinity.research-queue.v1"||!hash(b.inventory_sha256)||b.all_journals_recomputed!==true||
    b.priority_policy!=="more-dependent-questions-then-smaller-prime-limit-then-task-pin-v1"||
    ["automatic_task_execution","automatic_learning","economic_rights","production_authorized"].some(k=>b[k]!==false)||
    !Array.isArray(b.findings)||b.findings.length<1||b.findings.length>8||!Array.isArray(b.tasks)||b.tasks.length>8)throw Error("queue scope");
  const pending=new Map(),findings=new Set();
  for(const f of b.findings){
   if(!hash(f.question_sha256)||findings.has(f.question_sha256)||!hash(f.head)||!Array.isArray(f.revisions)||f.revisions.length<1||f.revisions.length>16)throw Error("finding inventory");
   findings.add(f.question_sha256);
   let previous=null;
   for(const [i,r] of f.revisions.entries()){
    const c=r.cycle?.body,h=c?.hypothesis_review?.body;
    if(r.sequence!==i+1||!hash(r.revision_sha256)||!hash(r.cycle?.cycle_sha256)||c?.schema!=="inpinity.mathematical-research-cycle.v1"||
       c.question_sha256!==f.question_sha256||!hash(c.selection_sha256)||!hash(c.hypothesis_review?.report_sha256)||
       h?.schema!=="inpinity.mathematical-hypothesis.review.v1"||!["established","refuted","inconclusive"].includes(h.verdict)||
       ["automatic_task_execution","automatic_learning","economic_rights","production_authorized","model_weights_mutated"].some(k=>c[k]!==false)||
       (previous&&previous!=="inconclusive"&&previous!==h.verdict))throw Error("revision scope");
    previous=h.verdict;
   }
   const last=f.revisions.at(-1),c=last.cycle.body;
   if(last.revision_sha256!==f.head||previous!==f.verdict||f.state!==(previous!=="inconclusive"?"resolved":c.next_task_proposal?"proposal-ready":"blocked"))throw Error("finding head");
   if(f.state==="proposal-ready"){
    if(!hash(c.next_task_sha256)||c.next_task_proposal?.kind!=="prime-list-v1")throw Error("proposal");
    const a=pending.get(c.next_task_sha256)||[];a.push(f.question_sha256);pending.set(c.next_task_sha256,a);
   }
  }
  if(pending.size!==b.tasks.length)throw Error("task coverage");
  let prior=null;const taskIds=new Set();
  for(const [i,t] of b.tasks.entries()){
   if(t.priority!==i+1||!hash(t.task_sha256)||taskIds.has(t.task_sha256)||t.task?.kind!=="prime-list-v1"||t.task.parameters?.limit!==t.estimated_limit||
      !integer(t.estimated_limit)||t.estimated_limit<2||t.estimated_limit>10000||!pending.has(t.task_sha256)||
      canonical(t.questions)!==canonical(pending.get(t.task_sha256).sort()))throw Error("task inventory");
   if(prior&&(prior.questions.length<t.questions.length||(prior.questions.length===t.questions.length&&(prior.estimated_limit>t.estimated_limit||
       (prior.estimated_limit===t.estimated_limit&&prior.task_sha256>=t.task_sha256)))))throw Error("priority order");
   prior=t;taskIds.add(t.task_sha256);
  }
  return b;
 }
 function inspectDashboard(v){
  const b=v?.body,g=b?.graph,gen=b?.genome,c=b?.control_census;
  if(!hash(v?.report_sha256)||b?.schema!=="inpinity.unified-research-dashboard.v1"||!hash(b.request_inventory_sha256)||
    b.genesis_root!=="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"||b.all_components_recomputed!==true||
    ["cross_store_atomic_capture","physical_inference","automatic_learning","economic_rights","production_authorized"].some(k=>b[k]!==false)||
    !hash(g?.graph_sha256)||g.body?.schema!=="inpinity.mathematical-graph.v1"||g.body.production_authorized!==false||
    !Array.isArray(b.geometry)||b.geometry.length!==3||!hash(gen?.companion_sha256)||gen.body?.schema!=="inpinity.mathematical-genome-companion.v1"||
    gen.body.graph_sha256!==g.graph_sha256||gen.body.production_authorized!==false||gen.body.base_replayed!==true||
    !hash(c?.report_sha256)||c.body?.schema!=="inpinity.pattern-control-census.v1"||c.body.graph_sha256!==g.graph_sha256||
    ["p_value_computed","independent_controls","physical_inference","production_authorized"].some(k=>c.body[k]!==false))throw Error("dashboard scope");
  for(const [i,x] of b.geometry.entries())if(!hash(x.report_sha256)||x.body?.schema!=="inpinity.mathematical-geometry-review.v1"||
    x.body.kind!==["pyramid-row-v1","flower-distance-v1","celestial-triangle-v1"][i]||x.body.graph_sha256!==g.graph_sha256||
    x.body.physical_inference!==false||x.body.production_authorized!==false)throw Error("geometry scope");
  if(c.body.request_sha256!==b.geometry[2].body.request_sha256||c.body.catalog_sha256!==b.geometry[2].body.source.catalog_sha256||
    c.body.celestial_report_sha256!==b.geometry[2].body.source.celestial_report_sha256)throw Error("celestial evidence mismatch");
  return b;
 }
 return {canonical,inspect,inspectQueue,inspectDashboard};
})();
if(typeof module!=="undefined")module.exports=ResearchCenter;
if(typeof document!=="undefined")(()=>{
 const el=x=>document.getElementById("research-"+x);
 function clear(){el("workers").replaceChildren();el("context").textContent="";el("count").textContent="";el("progress").max=1;el("progress").value=0;}
 let queue=null;
 function clearQueue(){queue=null;el("queue-tasks").replaceChildren();el("finding-detail").textContent="";for(const k of ["finding","revision"]){el(k).replaceChildren();el(k).disabled=true;}}
 function renderRevision(){if(queue){const f=queue.findings[Number(el("finding").value)],r=f.revisions[Number(el("revision").value)];el("finding-detail").textContent=JSON.stringify(r,null,2);}}
 function selectFinding(){if(!queue)return;el("revision").replaceChildren();queue.findings[Number(el("finding").value)].revisions.forEach((v,i)=>el("revision").add(new Option("Revision "+v.sequence+" · "+v.cycle.body.hypothesis_review.body.verdict,i)));el("revision").disabled=false;renderRevision();}
 el("finding").onchange=selectFinding;el("revision").onchange=renderRevision;
 el("queue-load").onclick=async()=>{
  clearQueue();el("queue-load").disabled=true;
  try{
   const f=el("queue-file").files[0],pin=el("queue-pin").value.trim();
   if(!f||f.size>4*1024*1024||!(/^[a-f0-9]{64}$/).test(pin))throw Error("queue report and retained hash required");
   const v=JSON.parse(await f.text()),b=ResearchCenter.inspectQueue(v);
   const sha=async x=>Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",new TextEncoder().encode(ResearchCenter.canonical(x)))),x=>x.toString(16).padStart(2,"0")).join("");
   if(await sha(b)!==pin||v.report_sha256!==pin)throw Error("queue digest mismatch");
   for(const t of b.tasks)if(await sha(t.task)!==t.task_sha256)throw Error("task digest mismatch");
   for(const f of b.findings)for(const r of f.revisions){const c=r.cycle;if(await sha(c.body)!==c.cycle_sha256||await sha(c.body.hypothesis_review.body)!==c.body.hypothesis_review.report_sha256)throw Error("cycle digest mismatch");}
   queue=b;
   for(const t of b.tasks){const p=document.createElement("p");p.textContent=t.priority+". Prime inventory to "+t.estimated_limit+" · "+t.questions.length+" dependent questions · "+t.task_sha256.slice(0,12);el("queue-tasks").append(p);}
   if(!b.tasks.length)el("queue-tasks").textContent="No actionable proposals.";
   b.findings.forEach((f,i)=>el("finding").add(new Option(f.verdict+" · "+f.question_sha256.slice(0,12),i)));el("finding").disabled=false;selectFinding();
   el("queue-status").textContent="Pinned queue digest matched · CLI reported full journal replay. No tasks executed.";
  }catch(e){clearQueue();el("queue-status").textContent="Rejected: "+e.message;}
  finally{el("queue-load").disabled=false;}
 };
 let dashboardItems=[];
 el("dashboard-select").onchange=()=>{el("dashboard-detail").textContent=JSON.stringify(dashboardItems[Number(el("dashboard-select").value)]?.[1],null,2);};
 el("dashboard-load").onclick=async()=>{
  const select=el("dashboard-select");select.replaceChildren();select.disabled=true;dashboardItems=[];el("dashboard-detail").textContent="";el("dashboard-load").disabled=true;
  try{
   const f=el("dashboard-file").files[0],pin=el("dashboard-pin").value.trim();
   if(!f||f.size>8*1024*1024||!(/^[a-f0-9]{64}$/).test(pin))throw Error("report and retained digest required");
   const v=JSON.parse(await f.text()),b=ResearchCenter.inspectDashboard(v);
   const sha=async x=>Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",new TextEncoder().encode(ResearchCenter.canonical(x)))),x=>x.toString(16).padStart(2,"0")).join("");
   if(await sha(b)!==pin||v.report_sha256!==pin)throw Error("dashboard digest mismatch");
   for(const [item,key] of [[b.graph,"graph_sha256"],[b.genome,"companion_sha256"],[b.control_census,"report_sha256"],...b.geometry.map(x=>[x,"report_sha256"])])if(await sha(item.body)!==item[key])throw Error("component digest mismatch");
   dashboardItems=[["Pyramid",b.geometry[0].body],["Flower of Life",b.geometry[1].body],["Celestial",b.geometry[2].body],["Control census",b.control_census.body],["AI Genome",b.genome.body],["Knowledge graph",b.graph.body]];
   dashboardItems.forEach((v,i)=>select.add(new Option(v[0],i)));select.disabled=false;select.onchange();
   el("dashboard-status").textContent="Dashboard and component digests matched · CLI replay reported · no physical inference.";
  }catch(e){el("dashboard-status").textContent="Rejected: "+e.message;}
  finally{el("dashboard-load").disabled=false;}
 };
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
