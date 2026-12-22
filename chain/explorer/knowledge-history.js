"use strict";
const KnowledgeHistory=(()=>{
 const PAGE="inpinity.knowledge-continuity.page.v1",CONTENT="inpinity.knowledge-continuity.content.v1",
       STUDY="inpinity.knowledge-continuity.study.v1",INDEX="inpinity.knowledge-continuity.index.v1",
       ROW="inpinity.knowledge-continuity.index-row.v1",MAX=8*1024*1024;
 const enc=new TextEncoder(),dec=new TextDecoder("utf-8",{fatal:true,ignoreBOM:true});
 const ok=(v,m)=>{if(!v)throw Error(m);};
 const hashOK=x=>typeof x==="string"&&/^[a-f0-9]{64}$/.test(x);
 const obj=x=>x!==null&&typeof x==="object"&&!Array.isArray(x);
 const keys=(x,ks)=>obj(x)&&Object.keys(x).sort().join(",")===ks.split(",").sort().join(",");
 function canonical(v,depth=0){
  ok(depth<=64,"JSON depth");
  if(Array.isArray(v))return "["+v.map(x=>canonical(x,depth+1)).join(",")+"]";
  if(obj(v))return "{"+Object.keys(v).sort().map(k=>canonical(k,depth+1)+":"+canonical(v[k],depth+1)).join(",")+"}";
  ok(v===null||typeof v==="boolean"||typeof v==="number"&&Number.isSafeInteger(v)&&!Object.is(v,-0)||
     typeof v==="string"&&/^[\x20-\x7e]*$/.test(v),"unsupported ASCII/integer JSON profile");
  return JSON.stringify(v);
 }
 const hex=b=>Array.from(b,x=>x.toString(16).padStart(2,"0")).join("");
 const unhex=s=>{ok(hashOK(s),"hash encoding");return Uint8Array.from(s.match(/../g),x=>parseInt(x,16));};
 const join=(...parts)=>{let b=new Uint8Array(parts.reduce((n,p)=>n+p.length,0)),at=0;for(const p of parts){b.set(p,at);at+=p.length;}return b;};
 async function digest(subtle,...parts){return new Uint8Array(await subtle.digest("SHA-256",join(...parts)));}
 async function pin(subtle,domain,v){return hex(await digest(subtle,enc.encode(domain+"\x00"),enc.encode(canonical(v))));}
 function height(s){ok(typeof s==="string"&&/^[1-9][0-9]{0,19}$/.test(s),"window encoding");let n=BigInt(s);ok(n<=18446744073709551615n&&n%100n===0n,"window bounds");return n;}
 async function receipt(subtle,p,previous){
  ok(obj(p)&&typeof p.chain_id==="string"&&/^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$/.test(p.chain_id)&&hashOK(p.genesis_root)&&hashOK(p.content_sha256),"passport identity");
  let n=height(p.window_end),before=previous?height(previous.window_end):0n;
  ok(n>before&&(!previous||p.chain_id===previous.chain_id&&p.genesis_root===previous.genesis_root),"passport order or lineage");
  let body={schema:STUDY,chain_id:p.chain_id,genesis_root:p.genesis_root,window_start:String(n-99n),window_end:String(n),
   missing_windows_before:String((n-before)/100n-1n),previous_sha256:previous?previous.passport_sha256:"",
   content_sha256:p.content_sha256,change:previous?(previous.content_sha256===p.content_sha256?"unchanged":"changed"):"initial",
   status:"offline-study-only",chain_anchor_verified:false,stored_on_chain:false,active_knowledge:false,learning_mutated:false};
  body.passport_sha256=await pin(subtle,STUDY,body);
  ok(canonical(body)===canonical(p),"passport reconstruction mismatch");
 }
 async function load(subtle,files,tail){
  ok(hashOK(tail)&&Array.isArray(files)&&files.length>=2&&files.length<=256,"external tail or file count");
  let pages=new Map(),content=new Map(),total=0;
  for(const f of files){
   ok(f.bytes instanceof Uint8Array&&f.bytes.length>0&&(total+=f.bytes.length)<=MAX&&/^[a-f0-9]{64}\.json$/.test(f.name),"file name or byte budget");
   const s=dec.decode(f.bytes),v=JSON.parse(s);ok(canonical(v)===s,"noncanonical JSON");
   ok(obj(v)&&[PAGE,CONTENT].includes(v.schema),"unsupported archive object");
   const h=f.name.slice(0,-5),map=v.schema===PAGE?pages:content;
   ok(!map.has(h)&&await pin(subtle,v.schema,v)===h,"duplicate object or hash mismatch");
   if(v.schema===PAGE)ok(f.bytes.length<=256*1024&&pages.size<64,"page budget");
   else ok(v.classification==="public-study-candidate"&&v.active_knowledge===false,"content classification");
   map.set(h,v);
  }
  const chain=[];let next=tail,index;
  while(next){
   const p=pages.get(next);
   ok(p&&keys(p,"schema,index,previous_page_sha256,passports")&&Number.isSafeInteger(p.index)&&p.index>0&&
      Array.isArray(p.passports)&&p.passports.length>=1&&p.passports.length<=128,"missing or invalid page");
   if(index===undefined)index=p.index;
   ok(p.index===index&&chain.length<64&&(p.index===1?p.previous_page_sha256==="":hashOK(p.previous_page_sha256)),"page order");
   chain.push({pin:next,page:p});index--;next=p.previous_page_sha256;
  }
  ok(index===0&&chain.length===pages.size,"incomplete or unrelated page set");
  const rows=[],used=new Set();let previous=null,gaps=0n,changed=0,unchanged=0;
  for(const item of chain.reverse())for(const p of item.page.passports){
   await receipt(subtle,p,previous);
   ok(content.has(p.content_sha256),"missing content object");
   used.add(p.content_sha256);gaps+=BigInt(p.missing_windows_before);
   changed+=Number(p.change==="changed");unchanged+=Number(p.change==="unchanged");
   rows.push({passport:p,page:item.pin});previous=p;
  }
  ok(used.size===content.size,"unrelated content object");
  return {tail,rows,content,pages:pages.size,gaps:String(gaps),changed,unchanged,tip:previous};
 }
 // The witness is optional. Verify against an independently supplied index
 // manifest pin and the exact selected archive row, not a root in isolation.
 async function witness(subtle,b,expected,archive,selected){
  ok(hashOK(expected)&&keys(b,"manifest,proof"),"index proof envelope");
  const m=b.manifest,p=b.proof,r=selected.passport;
  ok(keys(m,"schema,algorithm,tail_page_sha256,chain_id,genesis_root,tip_passport_sha256,last_window,count,root,stored_on_chain,active_knowledge")&&
   m.schema===INDEX&&m.algorithm==="sha256-ordered-v1"&&m.tail_page_sha256===archive.tail&&m.chain_id===r.chain_id&&m.genesis_root===r.genesis_root&&
   m.tip_passport_sha256===archive.tip.passport_sha256&&m.last_window===archive.tip.window_end&&m.count===archive.rows.length&&
   m.active_knowledge===false&&m.stored_on_chain===false&&hashOK(m.root)&&await pin(subtle,INDEX,m)===expected,"index identity or pin");
  const index=archive.rows.indexOf(selected);
  ok(index>=0&&keys(p,"record,index,count,siblings,root")&&p.index===index&&p.count===m.count&&p.root===m.root&&
   canonical(p.record)===canonical([ROW,r.window_end,r.passport_sha256,r.content_sha256,selected.page])&&
   Array.isArray(p.siblings)&&p.siblings.length<=32,"witness row");
  let sides=[],n=p.count,i=p.index;
  while(n>1){let split=1;while(split*2<n)split*=2;
   if(i<split){sides.push("right");n=split;}else{sides.push("left");i-=split;n-=split;}
  }
  ok(sides.length===p.siblings.length,"proof depth");
  let node=await digest(subtle,Uint8Array.of(0),enc.encode(canonical(p.record)));
  for(const [j,s] of p.siblings.entries()){
   ok(Array.isArray(s)&&s.length===2&&s[0]===sides[sides.length-1-j]&&hashOK(s[1]),"proof direction");
   const other=unhex(s[1]);node=await digest(subtle,Uint8Array.of(1),...(s[0]==="left"?[other,node]:[node,other]));
  }
  ok(hex(node)===m.root,"Merkle membership mismatch");
  return {index_sha256:expected,root:m.root,window_end:r.window_end,siblings:p.siblings.length,membership_verified:true};
 }
 return {load,witness,canonical,pin,MAX};
})();
if(typeof module!=="undefined")module.exports=KnowledgeHistory;
if(typeof document!=="undefined")(()=>{
 const el=id=>document.getElementById(id);
 let archive=null,selected=null,proof=null,seq=0,proofSeq=0,page=0;
 function clearProof(){proofSeq++;proof=null;el("kh-proof-status").textContent="No membership witness verified.";el("kh-proof-result").textContent="—";}
 function invalidate(message){seq++;archive=null;selected=null;el("kh-view").hidden=true;el("kh-status").textContent=message;el("kh-export").disabled=true;clearProof();}
 function row(cells){let tr=document.createElement("tr");for(const v of cells){let td=document.createElement("td");td.textContent=v;tr.append(td);}return tr;}
 function showRows(){
  const rows=archive.rows.slice(page*128,(page+1)*128);
  el("kh-rows").replaceChildren(...rows.map(x=>{let p=x.passport,tr=row([p.window_end,p.change,p.missing_windows_before,p.passport_sha256.slice(0,12)+"…"]);
    let td=document.createElement("td"),b=document.createElement("button");b.type="button";b.textContent="Inspect";b.onclick=()=>select(x);td.append(b);tr.append(td);return tr;}));
  el("kh-page").textContent=String(page+1)+" / "+Math.ceil(archive.rows.length/128);
  el("kh-prev").disabled=page===0;el("kh-next").disabled=(page+1)*128>=archive.rows.length;
 }
 function select(x){
  selected=x;clearProof();
  const p=x.passport,c=archive.content.get(p.content_sha256);
  for(const [id,v] of Object.entries({"kh-window":p.window_end,"kh-change":p.change,"kh-gap":p.missing_windows_before,
    "kh-passport":p.passport_sha256,"kh-content":p.content_sha256,"kh-page-pin":x.page,"kh-catalogue":c.catalogue_sha256??"—",
    "kh-extent":c.celestial_request?.slots??"—","kh-symmetry":c.flower_report?.pattern_sha256??"—"}))el(id).textContent=String(v);
  el("kh-search").value=p.window_end;
 }
 el("kh-files").onchange=()=>invalidate("Archive files changed. Verify again.");
 el("kh-tail").oninput=()=>invalidate("Expected tail changed. Verify again.");
 el("kh-clear").onclick=()=>{el("kh-files").value="";el("kh-tail").value="";el("kh-witness").value="";el("kh-index").value="";invalidate("No archive loaded.");};
 el("kh-load").onclick=async()=>{
  invalidate("Checking archive bytes and lineage…");const turn=seq;
  try{
   const files=Array.from(el("kh-files").files);if(files.length>256||files.reduce((n,f)=>n+f.size,0)>KnowledgeHistory.MAX)throw Error("file budget");
   const items=[];for(const f of files)items.push({name:f.name,bytes:new Uint8Array(await f.arrayBuffer())});
   const result=await KnowledgeHistory.load(crypto.subtle,items,el("kh-tail").value.trim());if(turn!==seq)return;
   archive=result;page=0;el("kh-view").hidden=false;el("kh-export").disabled=false;
   for(const [id,v] of Object.entries({"kh-count":result.rows.length,"kh-pages":result.pages,"kh-unique":result.content.size,"kh-gaps":result.gaps,
      "kh-changed":result.changed,"kh-unchanged":result.unchanged,"kh-tip":result.tip.window_end,"kh-network":result.tip.chain_id}))el(id).textContent=String(v);
   showRows();select(result.rows.at(-1));el("kh-status").textContent="Archive integrity checked against supplied tail · semantic replay and chain state NOT verified.";
  }catch(e){if(turn===seq)invalidate("Archive rejected: "+e.message);}
 };
 el("kh-prev").onclick=()=>{if(archive&&page>0){page--;showRows();}};
 el("kh-next").onclick=()=>{if(archive&&(page+1)*128<archive.rows.length){page++;showRows();}};
 el("kh-find").onclick=()=>{if(!archive)return;const x=archive.rows.find(x=>x.passport.window_end===el("kh-search").value.trim());
  if(!x){el("kh-search-status").textContent="Window not present in this verified prefix; not a chain absence proof.";return;}
  el("kh-search-status").textContent="";page=Math.floor(archive.rows.indexOf(x)/128);showRows();select(x);};
 el("kh-witness").onchange=clearProof;el("kh-index").oninput=clearProof;
 el("kh-verify-proof").onclick=async()=>{
  clearProof();const turn=seq,pt=proofSeq,chosen=selected,a=archive;
  try{
   const f=el("kh-witness").files[0];if(!a||!chosen||!f||f.size>65536)throw Error("select an archive row and bounded witness");
   const b=JSON.parse(await f.text()),r=await KnowledgeHistory.witness(crypto.subtle,b,el("kh-index").value.trim(),a,chosen);
   if(turn!==seq||pt!==proofSeq)return;
   proof=r;el("kh-proof-status").textContent="Membership verified relative to supplied index pin.";el("kh-proof-result").textContent=r.root+" · "+r.siblings+" sibling hashes";
  }catch(e){if(turn===seq&&pt===proofSeq)el("kh-proof-status").textContent="Witness rejected: "+e.message;}
 };
 el("kh-export").onclick=()=>{
  if(!archive||!selected)return;
  const body={schema:"inpinity.knowledge-history.browser-study.v1",tail_page_sha256:archive.tail,passport:selected.passport,page_sha256:selected.page,
   archive_integrity_verified:true,membership:proof,semantic_replay_verified:false,chain_anchor_verified:false,stored_on_chain:false,active_knowledge:false};
  const u=URL.createObjectURL(new Blob([JSON.stringify(body,null,2)],{type:"application/json"})),a=document.createElement("a");
  a.href=u;a.download="knowledge-history-review.json";a.click();setTimeout(()=>URL.revokeObjectURL(u),1000);
 };
})();
