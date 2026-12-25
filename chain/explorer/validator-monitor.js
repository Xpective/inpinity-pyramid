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

(()=>{
 const b=document.getElementById("evm-receipt-refresh"),s=document.getElementById("evm-receipt-status"),o=document.getElementById("evm-receipt-output");
 if(!b||!s||!o)return;
 let busy=false;
 b.addEventListener("click",async()=>{
  if(busy)return;busy=true;b.disabled=true;s.textContent="Rechecking historical proof…";o.textContent="";
  try{
   const response=await fetch("/api/v1/native/evm/receipt",{cache:"no-store",signal:AbortSignal.timeout(15000)});
   if(!response.ok)throw Error("archived proof not selected or unavailable");
   const v=await response.json();
   if(v.schema!=="inpinity.explorer.evm-candidate-receipt.v1"||v.historical_only!==true||
      v.production_authorized!==false||v.independent_operators_authenticated!==false||
      ["fixed_genesis_quorum_verified","receipt_membership_verified","envelope_inclusion_verified"].some(k=>v[k]!==true))throw Error("unexpected proof scope");
   const r=v.receipt;
   if(!r||!["success","reverted"].includes(r.Status)||typeof r.Fee!=="string"||! /^[1-9][0-9]{0,77}$/.test(r.Fee))throw Error("invalid receipt");
   o.textContent=["Genesis: "+v.genesis_sha256,"AppHash: "+v.app_hash,"Block: "+v.block_hash,
    ...Object.entries(r).map(([k,value])=>k+": "+value+(k==="Fee"?" uinpi":""))].join("\n");
   s.textContent="Historical fixed-Genesis quorum, SDK envelope inclusion and receipt membership reverified. Not a live network status or production proof.";
  }catch(e){s.textContent="Unavailable: "+e.message;}
  finally{busy=false;b.disabled=false;}
 });
})();
