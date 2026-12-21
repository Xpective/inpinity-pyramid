"use strict";
const el=id=>document.getElementById(id);
const labels={age_under_48h:"Token younger than 48 hours",liquidity_under_100_inpi:"Native reserve below 100 INPI",creator_over_90pct:"Creator share above 90%",supply_change_over_half:"Hourly supply change above 50%",supply_flow_mismatch:"Supply and claimed mint/burn disagree",reserve_shortfall:"Observed native reserve below nominal reserve",lp_lock_insufficient:"Partial or expired LP lock (review candidate)"};
(async()=>{try{
 const r=await fetch("/api/v1/creator/security/demo",{cache:"no-store"});
 if(!r.ok)throw Error("HTTP "+r.status);
 const d=await r.json();
 if(d.schema!=="inpinity.creator-security.study.v1"||d.status!=="SYNTHETIC_OFFLINE_ONLY"||d.authenticated!==false||d.automatic_sanction!==false)throw Error("Invalid fixture");
 el("status").textContent=d.project+" · "+(d.stale?"Stale observation":d.review_required?"Review candidate":"No fixture flags");
 el("passport").textContent=d.passport_status+" · "+(d.passport_score===null?"Not scored":d.passport_score+"/100");
 for(const [k,label] of Object.entries(labels)){
  const dt=document.createElement("dt"),dd=document.createElement("dd");
  dt.textContent=label;dd.textContent=d.checks[k]===true?"Review signal":d.checks[k]===false?"Not observed":"Unknown";
  el("checks").append(dt,dd);
 }
 el("details").textContent=JSON.stringify(d,null,2);
}catch(e){el("status").textContent="Unavailable: "+e.message;}})();
