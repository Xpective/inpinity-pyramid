"use strict";
const BundleKnowledge=(()=>{
 const enc=new TextEncoder(),hex=b=>Array.from(new Uint8Array(b),v=>v.toString(16).padStart(2,"0")).join("");
 const ok=(v,m)=>{if(!v)throw Error(m);};
 const pin=s=>typeof s==="string"&&/^[0-9a-f]{64}$/.test(s)&&s!=="0".repeat(64);
 const id=s=>typeof s==="string"&&/^[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}$/.test(s);
 const fields=(v,k)=>v&&typeof v==="object"&&!Array.isArray(v)&&Object.keys(v).sort().join(",")===k.split(",").sort().join(",");
 const canonical=v=>"{"+Object.keys(v).sort().map(k=>JSON.stringify(k)+":"+JSON.stringify(v[k])).join(",")+"}";
 const hash=async(s,b)=>hex(await s.digest("SHA-256",b));
 const unhex=s=>Uint8Array.from(s.match(/../g),v=>parseInt(v,16));
 const join=(...parts)=>{let b=new Uint8Array(parts.reduce((n,x)=>n+x.length,0)),i=0;for(const p of parts){b.set(p,i);i+=p.length;}return b;};
 async function verify(s,report,expected){
  ok(pin(expected)&&fields(report,"candidate,candidate_pin,manifest_json,stored_on_chain,registration_authorized,chain_anchor_verified")&&report.candidate_pin===expected&&report.stored_on_chain===false&&report.registration_authorized===false&&report.chain_anchor_verified===false,"public candidate report only");
  const c=report.candidate;
  ok(fields(c,"count,fork,listing,manifest_pin,previous,publication,publisher,revision,root,schema")&&c.schema==="inpinity.public-bundle-anchor.candidate.v1"&&id(c.listing)&&id(c.publisher)&&pin(c.publication)&&pin(c.manifest_pin)&&pin(c.root)&&Number.isSafeInteger(c.revision)&&c.revision>=1&&Number.isInteger(c.count)&&c.count>=1&&c.count<=32&&(c.revision===1?c.previous==="":pin(c.previous))&&(c.fork===""||pin(c.fork))&&c.previous!==c.publication&&c.fork!==c.publication,"anchor fields");
  ok(await hash(s,enc.encode(canonical(c)))===expected,"candidate pin mismatch");
  ok(typeof report.manifest_json==="string"&&report.manifest_json.length<=2048,"manifest size");
  const m=JSON.parse(report.manifest_json);
  ok(fields(m,"algorithm,count,publication,root,schema")&&m.algorithm==="sha256-ordered-v1"&&m.schema==="inpinity.code-merkle.study.v1"&&m.count===c.count&&m.root===c.root&&m.publication===c.publication&&canonical(m)===report.manifest_json&&await hash(s,enc.encode(report.manifest_json))===c.manifest_pin,"manifest mismatch");
  return {candidate:c,manifest:m};
 }
 async function verifyFile(s,report,expected,w,source){
  const {candidate:c,manifest:m}=await verify(s,report,expected);
  ok(fields(w,"file,index,manifest_pin,siblings")&&w.manifest_pin===c.manifest_pin&&Number.isInteger(w.index)&&w.index>=0&&w.index<m.count&&Array.isArray(w.siblings),"witness fields");
  const f=w.file;
  ok(fields(f,"bytes,name,sha256")&&typeof f.name==="string"&&/^[A-Za-z0-9_-][A-Za-z0-9_.-]{0,79}\.(py|js|mjs|ts|sol|json|md)$/.test(f.name)&&!f.name.includes("..")&&pin(f.sha256)&&Number.isInteger(f.bytes)&&f.bytes>0&&f.bytes<=262144&&source instanceof Uint8Array&&source.length===f.bytes&&await hash(s,source)===f.sha256,"source mismatch");
  let sides=[],n=m.count,i=w.index;
  while(n>1){let k=1;while(k*2<n)k*=2;if(i<k){sides.push(false);n=k;}else{sides.push(true);i-=k;n-=k;}}
  ok(w.siblings.length===sides.length&&w.siblings.every(pin),"witness depth");
  let node=unhex(await hash(s,join(Uint8Array.of(0),enc.encode(canonical(f)))));
  for(const [j,h] of w.siblings.entries()){const other=unhex(h);node=unhex(await hash(s,join(Uint8Array.of(1),...(sides[sides.length-1-j]?[other,node]:[node,other]))));}
  ok(hex(node)===m.root,"file proof mismatch");return f;
 }
 return {verify,verifyFile};
})();
if(typeof module!=="undefined")module.exports=BundleKnowledge;
if(typeof document!=="undefined")(()=>{
 const el=id=>document.getElementById(id);let seq=0;
 function reset(){seq++;el("bk-detail").replaceChildren();el("bk-status").textContent="No verified bundle report.";}
 for(const id of ["bk-report","bk-pin","bk-witness","bk-source"])el(id).addEventListener("input",reset);
 el("bk-check").onclick=async()=>{
  reset();const turn=seq;
  try{const r=el("bk-report").files[0],w=el("bk-witness").files[0],f=el("bk-source").files[0],p=el("bk-pin").value.trim();
   if(!r||r.size>16384||Boolean(w)!==Boolean(f)||w&&w.size>4096||f&&f.size>262144)throw Error("select bounded public report and optional witness/source pair");
   const report=JSON.parse(await r.text()),verified=await BundleKnowledge.verify(crypto.subtle,report,p);let file=null;
   if(w)file=await BundleKnowledge.verifyFile(crypto.subtle,report,p,JSON.parse(await w.text()),new Uint8Array(await f.arrayBuffer()));
   if(turn!==seq)return;
   for(const [k,v] of Object.entries(verified.candidate)){const dt=document.createElement("dt"),dd=document.createElement("dd");dt.textContent=k;dd.textContent=String(v);el("bk-detail").append(dt,dd);}
   el("bk-status").textContent=(file?"Source membership verified for "+file.name+". ":"")+"Candidate integrity relative to supplied pin only; no chain inclusion or publisher authentication.";
  }catch(e){if(turn===seq)el("bk-status").textContent="Rejected: "+e.message;}
 };
})();
