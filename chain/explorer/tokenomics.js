"use strict";
const el=id=>document.getElementById(id);
let report=null;
function amount(units,scale){
 const v=BigInt(units),u=BigInt(scale);
 return (v/u).toLocaleString("en-US")+"."+((v%u).toString().padStart(u.toString().length-1,"0").slice(0,6))+" INPI";
}
function bar(parent,value,cap,color,label){
 const p=document.createElement("progress");p.max=10000;
 p.value=Number(BigInt(value)*10000n/BigInt(cap));p.setAttribute("aria-label",label);p.style.accentColor=color;p.style.width="100%";parent.append(p);
}
function render(){
 if(!report)return;
 const s=report.scenarios.find(x=>x.interval_ms===el("interval").value&&x.decimals===el("decimals").value&&x.policy===el("policy").value);
 if(!s){el("status").textContent="Scenario unavailable";return;}
 el("summary").textContent="Cap: "+amount(s.cap_units,s.unit_scale)+" | Genesis: "+amount(s.genesis_units,s.unit_scale)+"\nFirst epoch duration (exact rational years): "+s.first_epoch_duration_years_exact+" | First capped ordinal: "+(s.first_cap_ordinal??"never");
 el("chart").replaceChildren();
 for(const p of s.points){
  const section=document.createElement("section"),label=document.createElement("p");
  label.textContent=p.years+" years · "+p.reward_ordinals+" ordinals\nGross: "+amount(p.gross_units,s.unit_scale)+" · Net: "+amount(p.net_units,s.unit_scale)+" · Burn: "+amount(p.burn_units,s.unit_scale);
  section.append(label);bar(section,p.gross_units,s.cap_units,"#3284cf","Gross issuance");bar(section,p.net_units,s.cap_units,"#25845c","Net supply");el("chart").append(section);
 }
 el("details").textContent="Amounts above display up to six decimal places; exact smallest-unit values:\n"+JSON.stringify(s,null,2);
}
for(const id of ["interval","decimals","policy"])el(id).addEventListener("change",render);
(async()=>{try{const r=await fetch("/api/v1/tokenomics",{cache:"no-store"});if(!r.ok)throw Error("HTTP "+r.status);const d=await r.json();if(d.schema!=="inpinity.economy-millennium.v1"||d.status!=="DRAFT_OFFLINE_ONLY"||d.live_supply!==null||d.integer_encoding!=="decimal-string")throw Error("Invalid model profile");report=d;render();el("status").textContent="Offline scenarios loaded";}catch(e){el("status").textContent="Unavailable: "+e.message;}})();
