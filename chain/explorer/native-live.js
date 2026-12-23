(() => {
 "use strict";
 const b=document.getElementById("native-local-refresh"),s=document.getElementById("native-local-status"),o=document.getElementById("native-local-output");
 let busy=false;
 const fmt=v=>{if(typeof v!=="string"||! /^(0|[1-9][0-9]{0,77})$/.test(v))throw Error("amount");const n=BigInt(v),base=10n**18n;return (n/base).toLocaleString("en-US")+"."+(n%base).toString().padStart(18,"0")+" INPI";};
 async function refresh(){
  if(busy)return;busy=true;b.disabled=true;s.textContent="Reading local checkpoint…";o.textContent="";
  try{
   const r=await fetch("/api/v1/native/monetary",{cache:"no-store",signal:AbortSignal.timeout(6000)});
   if(!r.ok)throw Error("native node not selected or unavailable");
   const v=await r.json();
   if(v.schema!=="inpinity.explorer.native-local.v1"||v.independently_verified!==false||v.production_authorized!==false)throw Error("unexpected report");
   o.textContent=[v.network,"Genesis: "+v.genesis_sha256,"Historical height: "+v.height,"AppHash: "+v.app_hash,
    "Observed: "+v.observed_at,...Object.entries(v.amounts).map(([k,a])=>k+": "+fmt(a)),
    "Candidate ordinal "+v.ordinal+" · row "+v.row+" · position "+v.position,"Geometry: "+v.geometry_status].join("\n");
   s.textContent="Local development observation · 3 memberships reported by node · not independently authenticated.";
  }catch(e){s.textContent="Unavailable: "+e.message;}
  finally{busy=false;b.disabled=false;}
 }
 b.addEventListener("click",refresh);
})();
