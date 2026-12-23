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
 // These derived views take only a report returned by load().
 // No expansion of large historical gaps or Number conversion of heights.
 const PAGE=12n;
 function lastWindow(body){return n(body.rows.at(-1).state_height)/100n*100n;}
 function classify(body,kind,window){
  ok(kind==="public"||kind==="private","namespace");
  const w=n(window);ok(w>0n&&w%100n===0n&&w<=lastWindow(body),"window outside observed range");
  const rows=body.rows.filter(r=>r[kind]!==null);
  const seen=rows.find(r=>n(r[kind].window)===w);
  if(seen)return {status:"observed",record:seen[kind],observation:seen.header,block:seen.block,app_hash:seen.app_hash};
  const link=rows.find(r=>n(r[kind].previous_window)===w);
  if(link)return {status:"referenced",record_pin:link[kind].previous_record,source_window:link[kind].window,observation:link.header};
  const gap=rows.find(r=>n(r[kind].previous_window)<w&&w<n(r[kind].window));
  if(gap)return {status:"declared-gap",source_window:gap[kind].window,record_pin:gap[kind].record,observation:gap.header};
  return {status:"unknown"};
 }
 function timeline(body,window){
  const max=lastWindow(body);
  if(max===0n)return {first:"0",last:"0",maximum:"0",cells:[]};
  const target=window===undefined?max:n(window);
  ok(target>0n&&target%100n===0n&&target<=max,"select a closed 100-block window");
  const first=((target/100n-1n)/PAGE*PAGE+1n)*100n;
  const last=first+(PAGE-1n)*100n>max?max:first+(PAGE-1n)*100n;
  const cells=[];
  for(let w=first;w<=last;w+=100n)cells.push({window:String(w),public:classify(body,"public",String(w)),private:classify(body,"private",String(w))});
  return {first:String(first),last:String(last),maximum:String(max),cells};
 }
 function series(body){
  const seen={public:new Set(),private:new Set()};
  return body.rows.map(r=>{
   for(const k of ["public","private"])if(r[k])seen[k].add(r[k].record);
   return {header:r.header,public:seen.public.size,private:seen.private.size};
  });
 }
 return {load,MAX,timeline,classify,series};
})();
if(typeof module!=="undefined")module.exports=KnowledgeEvolution;
if(typeof document!=="undefined")(()=>{
 const e=id=>document.getElementById(id);let seq=0,body=null,view=null;
 const names={"observed":"Observed record","referenced":"Referenced predecessor","declared-gap":"Declared gap","unknown":"Not observed"};
 function details(kind,window,result){
  const values=[["Namespace",kind==="public"?"Public research":"Private genome"],["Window",window],["Status",names[result.status]]];
  if(result.record){
   const r=result.record;
   values.push(["Included height",r.included],["Record SHA-256",r.record],["Previous window",r.previous_window],
    ["Previous record SHA-256",r.previous_record||"None"],["Declared preceding gaps",r.missing_before],
    [kind==="public"?"Content SHA-256":"Opaque commitment SHA-256",r.content],
    ["First observation header",result.observation],["Observation block",result.block],["AppHash",result.app_hash]);
  }else if(result.record_pin){
   values.push([result.status==="referenced"?"Referenced record SHA-256":"Declaring record SHA-256",result.record_pin],
    ["Source window",result.source_window],["Observation header",result.observation]);
  }
  values.push(["Verification limit","Selected report only; browser did not replay signed proofs."]);
  const dl=e("ke-detail");dl.replaceChildren();
  for(const [label,value] of values){const dt=document.createElement("dt"),dd=document.createElement("dd");dt.textContent=label;dd.textContent=value;dl.append(dt,dd);}
  for(const b of e("ke-timeline").querySelectorAll("button"))b.setAttribute("aria-pressed",String(b.dataset.window===window&&b.dataset.kind===kind));
 }
 function draw(window){
  view=KnowledgeEvolution.timeline(body,window);
  e("ke-range").textContent=view.cells.length?view.first+" – "+view.last+" / "+view.maximum:"No closed windows";
  e("ke-prev-window").disabled=!view.cells.length||view.first==="100";
  e("ke-next-window").disabled=!view.cells.length||view.last===view.maximum;
  e("ke-timeline").replaceChildren();e("ke-detail").replaceChildren();
  for(const cell of view.cells){
   const tr=document.createElement("tr"),th=document.createElement("th");
   th.scope="row";th.textContent=cell.window;tr.append(th);
   for(const kind of ["public","private"]){
    const td=document.createElement("td"),button=document.createElement("button"),result=cell[kind];
    button.type="button";button.className="ke-cell ke-"+result.status;
    button.dataset.kind=kind;button.dataset.window=cell.window;
    button.textContent=names[result.status];button.setAttribute("aria-pressed","false");
    button.setAttribute("aria-label",kind+" window "+cell.window+": "+names[result.status]);
    button.onclick=()=>details(kind,cell.window,result);td.append(button);tr.append(td);
   }
   e("ke-timeline").append(tr);
  }
  if(view.cells.length){
   const last=view.cells.at(-1),selected=view.cells.find(x=>x.window===window)||last;
   details("public",selected.window,selected.public);
  }
 }
 function chart(){
  const target=e("ke-chart");target.replaceChildren();
  const data=KnowledgeEvolution.series(body);
  const max=Math.max(1,...data.flatMap(r=>[r.public,r.private]));
  for(const row of data){
   const line=document.createElement("div"),label=document.createElement("span");line.className="ke-chart-row";
   label.textContent="Header "+row.header;line.append(label);
   for(const kind of ["public","private"]){
    const track=document.createElement("div"),bar=document.createElement("div"),count=document.createElement("span");
    track.className="ke-track";bar.className="ke-bar ke-"+kind;bar.style.width=(row[kind]/max*100)+"%";
    count.textContent=kind+" "+row[kind];track.append(bar,count);line.append(track);
   }
   target.append(line);
  }
 }
 e("ke-prev-window").onclick=()=>{if(body&&view&&!e("ke-prev-window").disabled){draw(String(BigInt(view.first)-100n));e("ke-jump-status").textContent="";}};
 e("ke-next-window").onclick=()=>{if(body&&view&&!e("ke-next-window").disabled){draw(String(BigInt(view.last)+100n));e("ke-jump-status").textContent="";}};
 e("ke-jump").onclick=()=>{if(!body)return;try{draw(e("ke-window-input").value.trim());e("ke-jump-status").textContent="";}catch(err){e("ke-jump-status").textContent=err.message;}};

 function clear(message){seq++;body=null;view=null;e("ke-view").hidden=true;for(const id of ["ke-rows","ke-timeline","ke-chart","ke-detail"])e(id).replaceChildren();e("ke-window-input").value="";e("ke-jump-status").textContent="";e("ke-range").textContent="";e("ke-status").textContent=message;}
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
   body=b;draw();chart();
   e("ke-view").hidden=false;e("ke-status").textContent="Report integrity checked against supplied pin. Browser did NOT replay signed proofs.";
  }catch(err){if(turn===seq)clear("Report rejected: "+err.message);}
 };
})();
