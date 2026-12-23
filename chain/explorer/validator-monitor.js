"use strict";
(()=>{
 const el=x=>document.getElementById("validator-"+x),status=el("status"),nodes=el("nodes"),warnings=el("warnings");
 let busy=false;
 function line(parent,value){const p=document.createElement("p");p.textContent=value;parent.append(p);}
 async function refresh(){
  if(busy)return;busy=true;el("refresh").disabled=true;
  nodes.replaceChildren();warnings.replaceChildren();
  try{
   const res=await fetch("/api/v1/local-validator-monitor",{cache:"no-store",signal:AbortSignal.timeout(30000)});
   if(!res.ok)throw Error("HTTP "+res.status);
   const v=await res.json();
   if(v.schema!=="inpinity.local-validator-monitor.v1"||v.local_files_only!==true||
      ["signatures_reverified","quorum_verified","independent_operators_authenticated","production_authorized"].some(k=>v[k]!==false)||
      !Array.isArray(v.nodes)||v.nodes.length!==4||!Array.isArray(v.warnings)||v.warnings.length>8)throw Error("unsupported scope");
   for(const [i,n] of v.nodes.entries()){
    if(n.slot!==i+1||!["unobserved","invalid","stopped","stale","syncing","observed"].includes(n.status))throw Error("invalid slot");
    const box=document.createElement("section"),title=document.createElement("h2");title.textContent="Validator "+n.slot+" · "+n.status;box.append(title);
    if(n.network)line(box,"Network: "+n.network+" · latest height "+n.latest_height);
    if(n.checkpoint)line(box,"Height "+n.checkpoint.height+" · AppHash "+n.checkpoint.app_hash);
    if(n.checkpoint)line(box,n.proof_reverified===true?"Historical quorum signatures and monetary memberships reverified by local pinned verifier.":"Historical proof not independently reverified.");
    nodes.append(box);
   }
   for(const w of v.warnings)line(warnings,w);
   status.textContent=v.fresh_observations+" / 4 fresh observations · "+v.checkpoint_agreement+" · "+v.verified_checkpoint_count+" historical proofs reverified · no live quorum assertion";
  }catch(e){nodes.replaceChildren();warnings.replaceChildren();status.textContent="Unavailable: "+e.message;}
  finally{busy=false;el("refresh").disabled=false;}
 }
 el("refresh").onclick=refresh;refresh();
})();
