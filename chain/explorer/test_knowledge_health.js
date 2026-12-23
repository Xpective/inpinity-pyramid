"use strict";
const assert=require("node:assert/strict"),{webcrypto}=require("node:crypto");
const health=require("./knowledge-health.js"),h=require("./knowledge-history.js");
const schema="inpinity.private-knowledge-health.v1";
const flags=["full_ai_state","live_state_verified","learning_improvement_verified",
"historical_capture_time_independently_verified","chain_binding_verified","continuous_backup_availability_verified","live_activation","stored_on_chain"];
const fixture=()=>({schema,classification:"private-local-aggregate",source_mode:"encrypted",
 reviewed_at:"2026-01-01T00:00:00+00:00",selected_components_replayed:true,encrypted_archive_authenticated:true,
 components:{dictionary:{sources:"1",accepted:"9007199254740993",rejected:"0"},
 lessons:{version:"1",conflicts:"0"},memory:{records:"2",recall_artifacts:"1",unresolved_other_records:"0"},
 models:{reports:"2",baselines:"1",evolved:"1"},visual:{server_included:true,browser_examples:null}},
 ...Object.fromEntries(flags.map(k=>[k,false]))});
async function load(b){return health.load(webcrypto.subtle,h.canonical(b),await h.pin(webcrypto.subtle,schema,b));}
(async()=>{
 const b=fixture();assert.deepEqual(await load(b),b);
 const plain=fixture();plain.source_mode="coordinated";plain.encrypted_archive_authenticated=false;assert.deepEqual(await load(plain),plain);
 for(const change of [x=>x.live_state_verified=true,x=>x.encrypted_archive_authenticated=false,
 x=>x.components.dictionary.accepted="01",x=>x.components.models.reports="3",
 x=>x.components.visual.browser_examples=-1,x=>x.components.memory.private_pin="a".repeat(64),
 x=>x.components.dictionary.accepted="9223372036854775808",x=>delete x.components.lessons]){
  const altered=fixture();change(altered);await assert.rejects(load(altered));
 }
 await assert.rejects(health.load(webcrypto.subtle,h.canonical(b),"0".repeat(64)));
 console.log("PASS private health allowlist, exact counts, mode checks and limitation flags");
})().catch(err=>{console.error(err);process.exitCode=1;});
