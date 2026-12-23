"use strict";
const KnowledgeHealth=(()=>{
 const SCHEMA="inpinity.private-knowledge-health.v1",MAX=16*1024;
 const h=typeof module!=="undefined"?require("./knowledge-history.js"):KnowledgeHistory;
 const ok=(v,m)=>{if(!v)throw Error(m);};
 const hash=s=>typeof s==="string"&&/^[a-f0-9]{64}$/.test(s);
 const keys=(v,k)=>v&&typeof v==="object"&&!Array.isArray(v)&&Object.keys(v).sort().join(",")===k.split(",").sort().join(",");
 const count=s=>typeof s==="string"&&/^(0|[1-9][0-9]{0,18})$/.test(s)&&BigInt(s)<2n**63n;
 const fields={dictionary:["sources","accepted","rejected"],lessons:["version","conflicts"],
  memory:["records","recall_artifacts","unresolved_other_records"],models:["reports","baselines","evolved"]};
 const flags=["full_ai_state","live_state_verified","learning_improvement_verified",
  "historical_capture_time_independently_verified","chain_binding_verified",
  "continuous_backup_availability_verified","live_activation","stored_on_chain"];
 async function load(subtle,raw,expected){
  ok(typeof raw==="string"&&raw.length<=MAX&&hash(expected),"report budget or external pin");
  const b=JSON.parse(raw);
  ok(keys(b,"schema,classification,source_mode,reviewed_at,components,selected_components_replayed,encrypted_archive_authenticated,"+flags.join(","))&&
   b.schema===SCHEMA&&b.classification==="private-local-aggregate"&&["coordinated","encrypted"].includes(b.source_mode)&&
   typeof b.reviewed_at==="string"&&/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\+00:00$/.test(b.reviewed_at)&&
   Number.isFinite(Date.parse(b.reviewed_at))&&b.selected_components_replayed===true&&
   b.encrypted_archive_authenticated===(b.source_mode==="encrypted")&&flags.every(k=>b[k]===false)&&
   h.canonical(b)===raw&&await h.pin(subtle,SCHEMA,b)===expected,"report profile, encoding or pin");
  const c=b.components;
  ok(keys(c,"dictionary,lessons,memory,models,visual"),"component coverage");
  for(const [kind,metrics] of Object.entries(fields)){
   ok(keys(c[kind],metrics.join(","))&&metrics.every(k=>count(c[kind][k])),"metric profile");
  }
  ok(BigInt(c.models.reports)===BigInt(c.models.baselines)+BigInt(c.models.evolved),"model totals");
  ok(keys(c.visual,"server_included,browser_examples")&&c.visual.server_included===true&&
   (c.visual.browser_examples===null||count(c.visual.browser_examples)),"visual coverage");
  return b;
 }
 return {load,MAX};
})();
if(typeof module!=="undefined")module.exports=KnowledgeHealth;
if(typeof document!=="undefined")(()=>{
 const e=id=>document.getElementById(id);let seq=0;
 const metrics=[
  ["Dictionary","dictionary",[["sources","Selected sources"],["accepted","Accepted entries"],["rejected","Rejected entries"]]],
  ["Lesson Core","lessons",[["version","Ledger version"],["conflicts","Conflicting labels"]]],
  ["Knowledge Memory","memory",[["records","Memory records"],["recall_artifacts","Recall artifacts"],["unresolved_other_records","Other unresolved records"]]],
  ["Visual DNA","visual",[["server_included","Server store included"],["browser_examples","Selected browser examples"]]],
  ["Model artifacts","models",[["reports","Selected model reports"],["baselines","Baseline reports"],["evolved","Evolved reports"]]]
 ];
 function clear(message){
  seq++;e("health-view").hidden=true;e("health-components").replaceChildren();
  e("health-mode").textContent="";e("health-reviewed").textContent="";e("health-status").textContent=message;
 }
 e("health-file").onchange=()=>clear("Report changed. Check again.");
 e("health-pin").oninput=()=>clear("Expected pin changed. Check again.");
 e("health-clear").onclick=()=>{e("health-file").value="";e("health-pin").value="";clear("No local health report loaded.");};
 e("health-load").onclick=async()=>{
  clear("Checking report bytes…");const turn=seq;
  try{
   const f=e("health-file").files[0];
   if(!f||f.size>KnowledgeHealth.MAX)throw Error("select a bounded health report");
   const b=await KnowledgeHealth.load(crypto.subtle,await f.text(),e("health-pin").value.trim());if(turn!==seq)return;
   e("health-mode").textContent=b.source_mode==="encrypted"?"Encrypted archive replay reported":"Coordinated plaintext replay reported";
   e("health-reviewed").textContent=b.reviewed_at+" (reported local clock)";
   for(const [label,kind,rows] of metrics){
    const section=document.createElement("section"),title=document.createElement("h3"),dl=document.createElement("dl");
    section.className="health-component";title.textContent=label;section.append(title,dl);
    for(const [key,name] of rows){
     const dt=document.createElement("dt"),dd=document.createElement("dd"),v=b.components[kind][key];
     dt.textContent=name;dd.textContent=v===null?"Not selected":v===true?"Yes":v;
     dd.dataset.metric=kind+"."+key;dl.append(dt,dd);
    }
    e("health-components").append(section);
   }
   e("health-view").hidden=false;
   e("health-status").textContent="Report integrity checked. Browser did NOT decrypt or replay the archive.";
  }catch(err){if(turn===seq)clear("Health report rejected: "+err.message);}
 };
})();
