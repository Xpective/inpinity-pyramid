"use strict";
const KnowledgeEvolution=(()=>{
 const SCHEMA="inpinity.knowledge-evolution.dashboard.v1",MAX=128*1024;
 const ok=(v,m)=>{if(!v)throw Error(m);};
 const hash=s=>typeof s==="string"&&/^[a-f0-9]{64}$/.test(s);
 const keys=(v,k)=>v&&typeof v==="object"&&!Array.isArray(v)&&Object.keys(v).sort().join(",")===k.split(",").sort().join(",");
 const n=s=>{ok(typeof s==="string"&&/^(0|[1-9][0-9]{0,18})$/.test(s),"height encoding");let v=BigInt(s);ok(v<2n**63n,"height bound");return v;};
 const h=typeof module!=="undefined"?require("./knowledge-history.js"):KnowledgeHistory;
 const flags=["complete_history","independent_anchor_authenticated","latest_network_tip_verified","private_opening_verified","backup_availability_verified","semantic_replay_verified","active_knowledge","execution_authorized"];
 async function load(subtle,raw,expected){
  ok(typeof raw==="string"&&raw.length<=MAX&&hash(expected),"report budget or external pin");
  const b=JSON.parse(raw);
  ok(keys(b,"schema,network,genesis,authority,anchor,anchor_height,rows,signed_observations_replayed_locally,"+flags.join(","))&&b.schema===SCHEMA&&
     /^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$/.test(b.network)&&/^[a-z0-9]{1,255}$/.test(b.authority)&&hash(b.genesis)&&hash(b.anchor)&&
     b.signed_observations_replayed_locally===true&&flags.every(k=>b[k]===false)&&
     h.canonical(b)===raw&&await h.pin(subtle,SCHEMA,b)===expected,"report profile, encoding or pin");
  ok(Array.isArray(b.rows)&&b.rows.length>=1&&b.rows.length<=8,"observation count");
  let prevHeight=n(b.anchor_height);ok(prevHeight>0n,"anchor height");
  let old={public:null,private:null},sets={public:new Set(),private:new Set()},gaps={public:0n,private:0n};
  for(const r of b.rows){
   ok(keys(r,"header,state_height,block,app_hash,public,private")&&hash(r.block)&&hash(r.app_hash),"observation shape");
   const height=n(r.header);ok(height>prevHeight&&height-prevHeight<=128n&&n(r.state_height)===height-1n,"observation height");
   for(const k of ["public","private"]){
    const x=r[k],p=old[k];
    if(x===null){ok(p===null,"head rollback");continue;}
    ok(keys(x,"window,included,previous_window,missing_before,record,previous_record,content")&&hash(x.record)&&hash(x.content),"record shape");
    const w=n(x.window),i=n(x.included),before=n(x.previous_window),g=n(x.missing_before);
    ok(w>before&&w%100n===0n&&before%100n===0n&&w<i&&i<=height-1n&&g===(w-before)/100n-1n&&(before?hash(x.previous_record):x.previous_record===""),"record chronology");
    if(p){ok(w>=n(p.window),"head rollback");
     if(w===n(p.window))ok(h.canonical(x)===h.canonical(p),"changed head");
     else ok(i>n(p.included)&&before>=n(p.window)&&(before!==n(p.window)||x.previous_record===p.record),"predecessor mismatch");}
    if(!sets[k].has(x.record)){sets[k].add(x.record);gaps[k]+=g;}
    old[k]=x;
   }
   prevHeight=height;
  }
  return {body:b,observed_public:sets.public.size,observed_private:sets.private.size,
          declared_public_gaps:String(gaps.public),declared_private_gaps:String(gaps.private)};
 }
 return {load,MAX};
})();
if(typeof module!=="undefined")module.exports=KnowledgeEvolution;
if(typeof document!=="undefined")(()=>{
 const e=id=>document.getElementById(id);let seq=0;
 function clear(message){seq++;e("ke-view").hidden=true;e("ke-rows").replaceChildren();e("ke-status").textContent=message;}
 e("ke-file").onchange=()=>clear("Report changed. Check again.");
 e("ke-pin").oninput=()=>clear("Expected pin changed. Check again.");
 e("ke-clear").onclick=()=>{e("ke-file").value="";e("ke-pin").value="";clear("No evolution report loaded.");};
 e("ke-load").onclick=async()=>{
  clear("Checking report bytes…");const turn=seq;
  try{
   const f=e("ke-file").files[0];if(!f||f.size>KnowledgeEvolution.MAX)throw Error("select a bounded report");
   const r=await KnowledgeEvolution.load(crypto.subtle,await f.text(),e("ke-pin").value.trim());if(turn!==seq)return;
   const b=r.body,last=b.rows.at(-1);
   for(const [id,v] of Object.entries({"ke-network":b.network,"ke-height":last.state_height,
      "ke-public":r.observed_public,"ke-private":r.observed_private,"ke-public-gaps":r.declared_public_gaps,
      "ke-private-gaps":r.declared_private_gaps}))e(id).textContent=String(v);
   for(const row of b.rows){
    const tr=document.createElement("tr");
    for(const v of [row.header,row.public?.window??"Empty",row.private?.window??"Empty",row.public?.record??"—",row.private?.record??"—"]){
     const td=document.createElement("td");td.textContent=v;tr.append(td);}
    e("ke-rows").append(tr);
   }
   e("ke-view").hidden=false;e("ke-status").textContent="Report integrity checked against supplied pin. Browser did NOT replay signed proofs.";
  }catch(err){if(turn===seq)clear("Report rejected: "+err.message);}
 };
})();
