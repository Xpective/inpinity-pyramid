"use strict";
const el=id=>document.getElementById(id);
(async()=>{try{
 const r=await fetch("/api/v1/events",{cache:"no-store"});
 if(!r.ok)throw Error("HTTP "+r.status+" (capture or import an index first)");
 const d=await r.json();
 if(d.schema!=="inpinity.event-index.v1"||d.scope!=="stored_window_not_live_tip"||d.consensus_mutated!==false||d.reward_reserved!==false)throw Error("Invalid observation");
 el("status").textContent=d.profile.source+" · "+d.first_height+"–"+d.last_height+" · "+d.blocks+" stored blocks";
 el("head").textContent="Journal head: "+d.head;
 for(const row of d.recent){const tr=document.createElement("tr");for(const v of [row.height,row.transactions,row.failed,row.sub_batches,row.event_count??"Unknown"]){const td=document.createElement("td");td.textContent=v;tr.append(td)}el("rows").append(tr)}
}catch(e){el("status").textContent="Unavailable: "+e.message;}})();
