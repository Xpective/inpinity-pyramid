"use strict";
const KnowledgeLegacy=(()=>{
 const enc=new TextEncoder();const ok=(v,m)=>{if(!v)throw Error(m);};
 const pin=s=>typeof s==="string"&&/^[a-f0-9]{64}$/.test(s)&&s!=="0".repeat(64);
 const fields=(v,k)=>v&&typeof v==="object"&&!Array.isArray(v)&&Object.keys(v).sort().join(",")===k.split(",").sort().join(",");
 const canonical=v=>Array.isArray(v)?"["+v.map(canonical).join(",")+"]":v&&typeof v==="object"?"{"+Object.keys(v).sort().map(k=>canonical(k)+":"+canonical(v[k])).join(",")+"}":JSON.stringify(v).replace(/[\u007f-\uffff]/g,c=>"\\u"+c.charCodeAt(0).toString(16).padStart(4,"0"));
 async function verify(s,report,expected){
  ok(pin(expected)&&fields(report,"body,report_sha256")&&report.report_sha256===expected,"report identity");const b=report.body;
  ok(fields(b,"schema,visibility,as_of,items,chain_anchor_verified,payment_authorized")&&b.schema==="inpinity.public-knowledge-legacy.study.v1"&&b.visibility==="public"&&b.chain_anchor_verified===false&&b.payment_authorized===false&&Number.isSafeInteger(b.as_of)&&b.as_of>0&&Array.isArray(b.items)&&b.items.length>=1&&b.items.length<=64,"public legacy only");
  let roots=new Set();for(const r of b.items){
   ok(fields(r,"publication,root,publisher,title,first_published,expires_at,reward_bps")&&pin(r.publication)&&pin(r.root)&&!roots.has(r.root)&&typeof r.publisher==="string"&&/^[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}$/.test(r.publisher)&&typeof r.title==="string"&&r.title.length>0&&r.title.length<=320&&Number.isSafeInteger(r.first_published)&&Number.isSafeInteger(r.expires_at)&&r.first_published>0&&r.expires_at>r.first_published&&r.expires_at<=b.as_of&&r.reward_bps===0,"legacy row");roots.add(r.root);
   const start=new Date(r.first_published*1000),end=new Date(start);end.setUTCFullYear(start.getUTCFullYear()+10);if(end.getUTCMonth()!==start.getUTCMonth())end.setUTCDate(0);ok(end.getTime()/1000===r.expires_at,"ten year term");
  }
  const h=Array.from(new Uint8Array(await s.digest("SHA-256",enc.encode(canonical(b)))),x=>x.toString(16).padStart(2,"0")).join("");ok(h===expected,"report hash mismatch");return b;
 }
 return {verify,canonical};
})();
if(typeof module!=="undefined")module.exports=KnowledgeLegacy;
if(typeof document!=="undefined")(()=>{
 const el=id=>document.getElementById(id);let seq=0;
 function reset(){seq++;el("kl-rows").replaceChildren();el("kl-status").textContent="No verified public legacy report.";}
 for(const id of ["kl-file","kl-pin"])el(id).addEventListener("input",reset);
 el("kl-check").onclick=async()=>{reset();const turn=seq;try{
  const f=el("kl-file").files[0];if(!f||f.size>262144)throw Error("bounded public report required");const report=JSON.parse(await f.text()),b=await KnowledgeLegacy.verify(crypto.subtle,report,el("kl-pin").value.trim());if(turn!==seq)return;
  for(const item of b.items){const tr=document.createElement("tr");for(const v of [item.title,item.publisher,new Date(item.expires_at*1000).toISOString(),"0%",item.root]){const td=document.createElement("td");td.textContent=v;tr.append(td);}el("kl-rows").append(tr);}
  el("kl-status").textContent="Report integrity checked. Not live eligibility, publisher authentication, chain inclusion or a ranking.";
 }catch(e){if(turn===seq)el("kl-status").textContent="Rejected: "+e.message;}};
})();
