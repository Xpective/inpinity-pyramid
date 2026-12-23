(() => {
 "use strict";
 const el=id=>document.getElementById(id);
 const uint=v=>{if(typeof v!=="string"||! /^(0|[1-9][0-9]{0,29})$/.test(v))throw Error("invalid integer");return BigInt(v);};
 const amount=v=>{const a=uint(v),u=10n**18n;return (a/u).toLocaleString("en-US")+"."+String(a%u).padStart(18,"0")+" INPI";};
 async function load(){
  const button=el("growth-refresh"),out=el("growth-points"),status=el("growth-status");button.disabled=true;out.replaceChildren();status.textContent="Loading candidate…";
  try{
   const r=await fetch("/api/v1/tokenomics/growth",{cache:"no-store",signal:AbortSignal.timeout(6000)});
   if(!r.ok)throw Error("HTTP "+r.status);
   const v=await r.json(),b=v.body;
   if(b?.schema!=="inpinity.growth-economy.study.v1"||b.production_authorized!==false||b.economic_rights!==false||b.resource_policy_modeled!==false||
      b.genesis_root!=="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"||b.genesis_uinpi!=="100000000000000000000000000"||
      b.reviewed_last_slot_assumption!=="1004004"||!(/^[a-f0-9]{64}$/).test(v.report_sha256)||!Array.isArray(b.points)||b.points.length>128)throw Error("unexpected model");
   let prior=0n;const fragment=document.createDocumentFragment();
   for(const p of b.points){
    const o=uint(p.ordinal),gross=uint(p.gross_uinpi),burn=uint(p.regular_burn_uinpi),net=uint(p.net_uinpi);
    if(o<=prior||gross-burn!==net||gross>10n**29n||p.rarity_claims_verified!==false||p.extension_admitted!==false||p.resource_production!==null)throw Error("model invariant");
    prior=o;
    const section=document.createElement("section"),title=document.createElement("h3"),a=document.createElement("p"),g=document.createElement("p");
    title.textContent="Ordinal "+o.toLocaleString("en-US")+" · row "+uint(p.candidate_row).toLocaleString("en-US")+" · epoch "+uint(p.epoch);
    a.textContent="Issued: "+amount(p.issued_uinpi)+" · Gross: "+amount(p.gross_uinpi)+" · Net: "+amount(p.net_uinpi)+" · Burn: "+amount(p.regular_burn_uinpi);
    g.textContent="Rarity allocation (not claims): "+amount(p.cumulative_rarity_allocation_uinpi)+" · Uncovered complete-row slots: "+uint(p.uncovered_complete_row_slots).toLocaleString("en-US")+(p.mathematical_compute_budget_exceeded?" · Current compute budget exceeded":"");
    section.append(title,a,g);fragment.append(section);
   }
   out.append(fragment);status.textContent="Offline scenarios · report "+v.report_sha256.slice(0,12)+" · browser checks arithmetic, not the report hash or consensus.";
  }catch(e){status.textContent="Unavailable: "+e.message;}
  finally{button.disabled=false;}
 }
 el("growth-refresh").addEventListener("click",load);
})();
