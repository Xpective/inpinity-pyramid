"use strict";
const TemporalStudy=(()=>{
  const SCHEMA="inpinity.celestial.ephemeris.v1",PROFILE="geocentric-icrf-astrometric-tt-j2000-seconds-v1";
  const IDS=["naif:10","naif:199","naif:299","naif:301","naif:499","naif:599","naif:699"];
  const names=["Sun","Mercury","Venus","Moon","Mars","Jupiter","Saturn"];
  const colors=["#efc66c","#aabbd2","#e9c9b0","#eff4ff","#e58b71","#d5a77e","#c7bc91"];
  const fields=["schema","profile","dataset_id","revision","previous_sha256","source_url","source_revision","evidence","license","bytes","sha256"];
  const MAX=2097152,encoder=new TextEncoder(),decoder=new TextDecoder("utf-8",{fatal:true,ignoreBOM:true});
  const digest=/^[0-9a-f]{64}$/;
  function text(s,n){return typeof s==="string"&&s.length>0&&s.length<=n&&s.trim()===s&&/^[\x20-\x7e]+$/.test(s);}
  function integer(s,signed=false){if(typeof s!=="string"||!(signed?/^(0|-?[1-9][0-9]{0,18})$/:/^(0|[1-9][0-9]{0,19})$/).test(s))throw Error("integer encoding");return BigInt(s);}
  function canonical(m){
    const ordered={};for(const key of fields)ordered[key]=m[key];
    return JSON.stringify(ordered).replace(/[<>&]/g,c=>({"<":"\\u003c",">":"\\u003e","&":"\\u0026"}[c]));
  }
  async function sha(bytes,subtle){return Array.from(new Uint8Array(await subtle.digest("SHA-256",bytes)),x=>x.toString(16).padStart(2,"0")).join("");}
  async function manifestPin(bytes,subtle){
    const prefix=encoder.encode(SCHEMA+"\x00"),b=new Uint8Array(prefix.length+bytes.length);
    b.set(prefix);b.set(bytes,prefix.length);return sha(b,subtle);
  }
  async function verify(meta,table,trusted,subtle){
    if(!(meta instanceof Uint8Array)||!(table instanceof Uint8Array)||meta.length===0||meta.length>4096||table.length===0||table.length>MAX||typeof trusted!=="string"||!digest.test(trusted))throw Error("archive size or pin");
    if(await manifestPin(meta,subtle)!==trusted)throw Error("manifest pin mismatch");
    const source=decoder.decode(meta),m=JSON.parse(source);
    if(!m||typeof m!=="object"||Array.isArray(m)||Object.keys(m).length!==fields.length||canonical(m)!==source)throw Error("noncanonical manifest");
    const rev=integer(m.revision),length=integer(m.bytes);
    let u;try{u=new URL(m.source_url);}catch{throw Error("source URL");}
    if(m.schema!==SCHEMA||m.profile!==PROFILE||!text(m.dataset_id,96)||!/^[a-z0-9][a-z0-9:._-]{0,95}$/.test(m.dataset_id)||
      rev<1n||rev>((1n<<64n)-1n)||(rev===1n?m.previous_sha256!=="":typeof m.previous_sha256!=="string"||!digest.test(m.previous_sha256))||
      !text(m.source_url,512)||u.protocol!=="https:"||!u.hostname||u.username||u.password||u.hash||
      !text(m.source_revision,96)||!text(m.license,96)||!["synthetic-test","normalized-unreviewed"].includes(m.evidence)||
      length!==BigInt(table.length)||typeof m.sha256!=="string"||!digest.test(m.sha256)||await sha(table,subtle)!==m.sha256)throw Error("manifest profile or table hash");
    const csv=decoder.decode(table),lines=csv.split("\n");
    if(lines.shift()!=="tt_seconds_j2000,body_id,ra_mas,dec_mas"||lines.pop()!==""||!lines.length||lines.length>35000||lines.length%7)throw Error("CSV shape");
    const frames=[];
    for(let i=0;i<lines.length;i++){
      const r=lines[i].split(",");if(r.length!==4||r[1]!==IDS[i%7])throw Error("body order");
      const time=integer(r[0],true),ra=integer(r[2]),dec=integer(r[3],true);
      if(time< -400000000000n||time>400000000000n||ra>=1296000000n||dec< -324000000n||dec>324000000n)throw Error("sample bounds");
      if(i%7===0){
        if(frames.length&&time<=BigInt(frames.at(-1).time))throw Error("time order");
        frames.push({time:r[0],samples:[]});
      }
      const frame=frames.at(-1);if(frame.time!==r[0])throw Error("mixed times");
      frame.samples.push({body_id:r[1],ra_mas:r[2],dec_mas:r[3]});
    }
    return {manifest:m,pin:trusted,frames};
  }
  async function demo(subtle){
    const rows=["tt_seconds_j2000,body_id,ra_mas,dec_mas"];
    for(const time of [0,86400,172800])for(let i=0;i<7;i++)
      rows.push([time,IDS[i],(120000000+i*170000000+time*(i+1)*20)%1296000000,-90000000+i*30000000].join(","));
    const table=encoder.encode(rows.join("\n")+"\n"),m={schema:SCHEMA,profile:PROFILE,dataset_id:"synthetic-explorer-demo",revision:"1",previous_sha256:"",source_url:"https://example.invalid/synthetic",source_revision:"demo-v1",evidence:"synthetic-test",license:"local-test",bytes:String(table.length),sha256:await sha(table,subtle)};
    const meta=encoder.encode(canonical(m)),pin=await manifestPin(meta,subtle);
    return {meta,table,pin};
  }
  return {verify,demo,manifestPin,canonical,sha,IDS,names,colors,PROFILE};
})();
if(typeof module!=="undefined")module.exports=TemporalStudy;
if(typeof document!=="undefined")(()=>{
  const el=id=>document.getElementById(id);
  let generation=0,archive=null;
  const ctx=el("temporal-canvas").getContext("2d");
  function clear(message){
    archive=null;el("temporal-view").hidden=true;el("temporal-time").replaceChildren();
    el("temporal-rows").replaceChildren();el("temporal-status").textContent=message;
  }
  function draw(){
    if(!archive)return;
    const frame=archive.frames.find(f=>f.time===el("temporal-time").value);
    const view=el("extent").value,ex=CelestialStudy.extent(view),angle=Number(el("rotation").value)*Math.PI/180;
    const C=320,R=245;ctx.fillStyle="#080f21";ctx.fillRect(0,0,640,640);
    for(let i=1;i<=8;i++){ctx.beginPath();ctx.arc(C,C,R*i/8,0,Math.PI*2);ctx.strokeStyle="#304661";ctx.stroke();}
    ctx.fillStyle="#e6c77e";ctx.beginPath();ctx.arc(C,C,4,0,Math.PI*2);ctx.fill();
    ctx.font="17px system-ui";
    const rows=[];
    for(const [i,s] of frame.samples.entries()){
      const p=CelestialStudy.project(view,s.ra_mas,s.dec_mas),a=Number(p.phase)/Number(p.width)*Math.PI*2+angle,r=Number(p.ring)/Math.max(1,Number(ex.rows-1n))*R,x=C+r*Math.sin(a),y=C-r*Math.cos(a);
      ctx.beginPath();ctx.arc(x,y,5,0,Math.PI*2);ctx.fillStyle=TemporalStudy.colors[i];ctx.fill();
      ctx.fillText(TemporalStudy.names[i],x+9,y-7);
      const tr=document.createElement("tr");for(const value of [TemporalStudy.names[i],s.ra_mas,s.dec_mas,p.slot]){const td=document.createElement("td");td.textContent=value;tr.append(td);}rows.push(tr);
    }
    el("temporal-rows").replaceChildren(...rows);
    el("temporal-caption").textContent=archive.manifest.evidence+" · TT seconds "+frame.time+" · model slots "+view;
    el("temporal-prev").disabled=el("temporal-time").selectedIndex===0;
    el("temporal-next").disabled=el("temporal-time").selectedIndex===archive.frames.length-1;
  }
  async function load(isDemo){
    const turn=++generation;clear("Checking archive…");
    try{
      let input;
      if(isDemo)input=await TemporalStudy.demo(crypto.subtle);
      else{
        const m=el("temporal-manifest").files[0],t=el("temporal-csv").files[0];
        if(!m||!t||m.size>4096||t.size>2097152)throw Error("choose bounded manifest and CSV");
        const pin=el("temporal-pin").value.trim();
        input={meta:new Uint8Array(await m.arrayBuffer()),table:new Uint8Array(await t.arrayBuffer()),pin};
      }
      const result=await TemporalStudy.verify(input.meta,input.table,input.pin,crypto.subtle);
      if(turn!==generation)return;
      archive=result;
      for(const f of archive.frames)el("temporal-time").add(new Option(f.time+" TT s",f.time));
      el("temporal-view").hidden=false;
      el("temporal-status").textContent=(result.manifest.evidence==="synthetic-test"?"SYNTHETIC TEST – NOT SKY DATA":"Integrity checked against supplied pin – source unreviewed")+" · "+result.frames.length+" recorded times · "+result.pin;
      draw();
    }catch(e){if(turn===generation)clear("Archive rejected: "+e.message);}
  }
  for(const id of ["temporal-manifest","temporal-csv","temporal-pin"])el(id).addEventListener("input",()=>{generation++;clear("Input changed. Load archive again.");});
  el("temporal-load").onclick=()=>load(false);el("temporal-demo").onclick=()=>load(true);
  el("temporal-clear").onclick=()=>{generation++;clear("No ephemeris loaded.");};
  el("temporal-time").addEventListener("change",draw);
  for(const [id,d] of [["temporal-prev",-1],["temporal-next",1]])el(id).onclick=()=>{el("temporal-time").selectedIndex+=d;draw();};
  for(const id of ["extent","rotation"])el(id).addEventListener("input",draw);
  el("reset").addEventListener("click",()=>queueMicrotask(draw));
  clear("No ephemeris loaded. Select local files or the explicitly synthetic demonstration.");
})();
