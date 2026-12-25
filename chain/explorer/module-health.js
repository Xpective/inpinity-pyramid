"use strict";
const ModuleHealth=(()=>{
 const flags=["coach","research","inbox","visual"];
 const decimal=x=>typeof x==="string"&&/^(0|[1-9][0-9]{0,19})$/.test(x)&&BigInt(x)<2n**64n;
 function inspect(v){
  if(v?.chain_id!=="inpinity-pyramid-1"||v.production_authorized!==false||!decimal(v.observed_height)||v.observed_height==="0"||
    !v.sdk_module_versions||Array.isArray(v.sdk_module_versions)||typeof v.sdk_module_versions!=="object"||
    !v.studio_flags||flags.some(k=>typeof v.studio_flags[k]!=="boolean"))throw Error("observation scope");
  const rows=Object.entries(v.sdk_module_versions);
  if(!rows.length||rows.length>256||rows.some(([k,n])=>!(/^[a-zA-Z0-9_.-]{1,100}$/).test(k)||!decimal(n)))throw Error("version inventory");
  if(["auth","bank","staking","gov","upgrade","ibc","transfer","pyramid","chain"].some(k=>!Object.hasOwn(v.sdk_module_versions,k)))throw Error("core inventory");
  return {height:v.observed_height,rows:rows.sort(([a],[b])=>a<b?-1:a>b?1:0),flags:flags.map(k=>[k,v.studio_flags[k]])};
 }
 return {inspect};
})();
if(typeof module!=="undefined")module.exports=ModuleHealth;
if(typeof document!=="undefined")(()=>{
 const el=k=>document.getElementById("module-"+k);
 async function refresh(){
  el("refresh").disabled=true;el("rows").replaceChildren();el("flags").replaceChildren();el("status").textContent="Reading local observations…";
  try{
   const r=await fetch("/api/v1/module-health",{cache:"no-store",signal:AbortSignal.timeout(20000)});
   if(!r.ok)throw Error("HTTP "+r.status);
   const v=ModuleHealth.inspect(await r.json());
   for(const [name,version] of v.rows){const tr=document.createElement("tr");for(const value of [name,version,"Version observed; functionality not tested"]){const td=document.createElement("td");td.textContent=value;tr.append(td);}el("rows").append(tr);}
   for(const [name,enabled] of v.flags){const p=document.createElement("p");p.textContent=name+" · "+(enabled?"Enabled":"Disabled")+" (configuration only)";el("flags").append(p);}
   el("status").textContent="Height "+v.height+" · "+v.rows.length+" version entries · "+v.flags.filter(x=>x[1]).length+"/4 Studio options enabled · no production authorization";
  }catch(e){el("rows").replaceChildren();el("flags").replaceChildren();el("status").textContent="Unavailable: "+e.message;}
  finally{el("refresh").disabled=false;}
 }
 el("refresh").onclick=refresh;refresh();
})();
