"use strict";
const CelestialStudy=(()=>{
  const H=648000000n,T=1296000000n,P=324000000n,MAX=(1n<<64n)-1n;
  const PROFILE="icrs-north-polar-ra-clockwise-v1";
  function uint(s){if(typeof s!=="string"||!/^(0|[1-9][0-9]{0,19})$/.test(s))throw Error("integer");const n=BigInt(s);if(n>MAX)throw Error("bound");return n;}
  function sint(s){if(typeof s!=="string"||!/^(0|-?[1-9][0-9]{0,18})$/.test(s))throw Error("signed integer");return BigInt(s);}
  function extent(s){const n=uint(s);if(!n)throw Error("empty view");let lo=0n,hi=1n<<32n;while(lo+1n<hi){const m=(lo+hi)/2n;if(m*m<=n)lo=m;else hi=m;}return {slots:n,rows:lo,complete:lo*lo,partial:n-lo*lo};}
  const abs=n=>n<0n?-n:n,ceil=(n,d)=>(n+d-1n)/d;
  function project(s,ra,dec){
    const ex=extent(s),a=uint(ra),d=P-sint(dec);if(a>=T||d<0n||d>H)throw Error("angle");
    const k=(d*(ex.rows-1n)+H/2n)/H,r=k+1n,w=2n*r-1n,phase=((a*w+T/2n)/T)%w,pos=phase<=r-1n?r+phase:r-(w-phase);
    const radial=ex.rows===1n?d:ceil(abs(d*(ex.rows-1n)-k*H),ex.rows-1n),defined=k!==0n&&d!==0n&&d!==H,delta=abs(a*w-phase*T);
    return {slot:(k*k+pos).toString(),row:r.toString(),position:pos.toString(),ring:k.toString(),phase:phase.toString(),width:w.toString(),sector:Number(360n*phase/w),radial:radial.toString(),azimuth:(defined?ceil(delta<T*w-delta?delta:T*w-delta,w):0n).toString(),azDefined:defined};
  }
  function catalogue(c){
    if(c?.schema!=="inpinity.celestial.catalog.v1"||c.frame!=="ICRS"||c.epoch!=="J2000.0"||c.evidence!=="manual-source-transcription"||!Array.isArray(c.stars)||!c.stars.length||c.stars.length>10000||!Array.isArray(c.patterns)||c.patterns.length>256)throw Error("catalogue profile");
    const ids=new Set();let prev="",edges=0;
    for(const s of c.stars){if(typeof s.id!=="string"||!/^[a-z0-9][a-z0-9:._-]{0,95}$/.test(s.id)||s.id<=prev||typeof s.name!=="string"||!s.name.length||s.name.length>96||typeof s.active!=="boolean")throw Error("star identity");project("1000000",s.ra_mas,s.dec_mas);prev=s.id;if(s.active)ids.add(s.id);}
    if(!ids.size)throw Error("no active stars");
    for(const p of c.patterns){if(p.kind!=="asterism"||!Array.isArray(p.edges)||(edges+=p.edges.length)>4096)throw Error("pattern");for(const e of p.edges)if(!Array.isArray(e)||e.length!==2||e[0]>=e[1]||!ids.has(e[0])||!ids.has(e[1]))throw Error("edge");}
    return c;
  }
  function regions(raw){const out=raw.split(/\r?\n/).map(x=>x.trim()).filter(x=>x&&!x.startsWith("#")).map(x=>{const m=/^([A-Za-z]{3})\s+(.+)$/.exec(x);if(!m)throw Error("region");return {code:m[1],name:m[1]==="Cha"?"Chamaeleon":m[1]==="Oph"?"Ophiuchus":m[2]};});if(out.length!==88||new Set(out.map(x=>x.code)).size!==88)throw Error("region count");return out;}
  function nativeExtent(v){
    if(v?.schema!=="inpinity.explorer.native-local.v1"||!/^inpinity-local-[a-f0-9]{24}$/.test(v.network)||
       !/^[a-f0-9]{64}$/.test(v.genesis_sha256)||!/^[a-f0-9]{64}$/.test(v.app_hash)||
       v.production_authorized!==false||typeof v.independently_verified!=="boolean"||
       !Number.isSafeInteger(v.height)||v.height<2||v.ordinal!==v.height-1||
       v.geometry_status!==(v.ordinal<=1000000?"genesis_reference":"extension_unverified"))throw Error("native frontier identity");
    const ordinal=BigInt(v.ordinal),slots=ordinal>1000000n?ordinal:1000000n,ex=extent(slots.toString());
    return {network:v.network,genesis_sha256:v.genesis_sha256,app_hash:v.app_hash,height:v.height,
      ordinal:ordinal.toString(),view_slots:slots.toString(),complete_rows:ex.rows.toString(),
      independently_verified:v.independently_verified,geometry_status:v.geometry_status,
      evidence:"candidate-model-a-frontier-not-digit-commitment"};
  }
  function compareExtents(before,after,star){
    const a=extent(before),b=extent(after);
    if(b.slots<a.slots)throw Error("extent regression");
    const x=project(before,star.ra_mas,star.dec_mas),y=project(after,star.ra_mas,star.dec_mas);
    return {before_slots:before,after_slots:after,before_rows:a.rows.toString(),after_rows:b.rows.toString(),
      before_slot:x.slot,after_slot:y.slot,before_radial:x.radial,after_radial:y.radial,
      before_azimuth:x.azDefined?x.azimuth:null,after_azimuth:y.azDefined?y.azimuth:null,
      ring_changed:a.rows!==b.rows};
  }
  function canonicalExtent(v){
    const b=v?.review?.body,hex=x=>typeof x==="string"&&/^[a-f0-9]{64}$/.test(x);
    if(v?.schema!=="inpinity.canonical-range-context.v1"||v.evidence!=="local-mathematical-recomputation"||
       !b||b.schema!=="inpinity.canonical-prefix-review.v1"||
       b.genesis_root!=="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"||
       ![b.cursor_sha256,b.manifest_head,b.pi_prefix_sha256,b.phi_prefix_sha256,v.review.report_sha256].every(hex)||
       b.mathematical_interval_verified!==true||b.separate_implementation_agreement!==true||
       ["onchain_registered","economic_rights","learning_mutated","production_authorized"].some(k=>v[k]!==false||b[k]!==false)||
       b.external_source_authenticated!==false)throw Error("canonical review scope");
    const e=extent(b.last_verified_slot);
    if(e.slots<=1000000n||e.slots>1100001n||e.partial!==0n||e.rows.toString()!==b.complete_rows)throw Error("canonical complete-ring frontier");
    return {view_slots:b.last_verified_slot,rows:b.complete_rows,cursor_sha256:b.cursor_sha256,
      manifest_head:b.manifest_head,report_sha256:v.review.report_sha256,evidence:v.evidence,onchain_registered:false};
  }
  return {extent,project,catalogue,regions,nativeExtent,compareExtents,canonicalExtent,PROFILE};
})();
if(typeof module!=="undefined")module.exports=CelestialStudy;
if(typeof document!=="undefined")(async()=>{
  const el=id=>document.getElementById(id),ctx=el("sky").getContext("2d"),C=360,R=320;
  let cat,names=[],catalogSHA,nativeAnchor=null,nativeBusy=false,nativeApplying=false,nativeGeneration=0,nativePrevious=null,nativeLast=null,canonicalAnchor=null;
  function circle(x,y,r,color,width=1){ctx.beginPath();ctx.arc(x,y,r,0,Math.PI*2);ctx.strokeStyle=color;ctx.lineWidth=width;ctx.stroke();}
  function xy(p,ex){const rr=ex.rows===1n?0:Number(BigInt(p.ring))/Number(ex.rows-1n)*R,a=Number(BigInt(p.phase))/Number(BigInt(p.width))*Math.PI*2+Number(el("rotation").value)*Math.PI/180;return [C+rr*Math.sin(a),C-rr*Math.cos(a)];}
  function render(){
    const view=el("extent").value,ex=CelestialStudy.extent(view),star=cat.stars.find(s=>s.id===el("star").value&&s.active),points=new Map();
    ctx.fillStyle="#080f21";ctx.fillRect(0,0,720,720);
    const zoom=Number(el("zoom").value),density=Number(el("flower-density").value);
    const target=zoom>1&&el("focus").checked?xy(CelestialStudy.project(view,star.ra_mas,star.dec_mas),ex):[C,C];
    ctx.save();ctx.translate(C,C);ctx.scale(zoom,zoom);ctx.translate(-target[0],-target[1]);
    el("zoom-value").textContent=zoom+"×";el("flower-count").textContent=String(density);
    for(let i=1;i<=8;i++)circle(C,C,R*i/8,"#263d5d");
    if(el("sectors").checked)for(let i=0;i<360;i++){const a=i*Math.PI/180;ctx.beginPath();ctx.moveTo(C,C);ctx.lineTo(C+R*Math.sin(a),C-R*Math.cos(a));ctx.strokeStyle=i%30===0?"#53769e":"#162a43";ctx.stroke();}
    if(el("flower").checked){const step=300/(density+1);for(let q=-density;q<=density;q++)for(let t=-density;t<=density;t++)if(Math.max(Math.abs(q),Math.abs(t),Math.abs(q+t))<=density)circle(C+step*(q+t/2),C+step*t*Math.sqrt(3)/2,step,"#816e43");}
    for(const s of cat.stars.filter(s=>s.active))points.set(s.id,xy(CelestialStudy.project(view,s.ra_mas,s.dec_mas),ex));
    if(el("pattern").checked)for(const p of cat.patterns)for(const [a,b] of p.edges){ctx.beginPath();ctx.moveTo(...points.get(a));ctx.lineTo(...points.get(b));ctx.strokeStyle="#8bbaf7";ctx.lineWidth=2;ctx.stroke();}
    ctx.font="20px system-ui";ctx.fillStyle="#e9c879";ctx.beginPath();ctx.arc(C,C,5,0,Math.PI*2);ctx.fill();ctx.fillText("Polaris anchor · 1",C+12,C+26);
    for(const s of cat.stars.filter(s=>s.active)){const [x,y]=points.get(s.id);circle(x,y,s.id===star.id?10:4,"#d1e6ff",2);ctx.fillStyle="#d1e6ff";ctx.fillText(s.name,x+10,y-10);}
    circle(C,C,R,"#6487b6",2);
    ctx.restore();
    const p=CelestialStudy.project(view,star.ra_mas,star.dec_mas);
    el("slots").textContent=ex.slots.toString();el("rings").textContent=ex.rows.toString();el("partial").textContent=ex.partial.toString();el("slot").textContent=p.slot;el("coords").textContent="RA "+star.ra_mas+" · Dec "+star.dec_mas+" mas";el("error").textContent=p.radial+" radial · "+(p.azDefined?p.azimuth:"undefined")+" azimuth";el("angle").textContent=el("rotation").value+"°";
    const baseline=el("sky-compare-baseline").value==="previous"&&nativePrevious&&nativeAnchor?nativePrevious.view_slots:"1000000";
    const output=el("sky-comparison");
    if(BigInt(view)<BigInt(baseline)){output.textContent="Current model predates the baseline.";return;}
    const cmp=CelestialStudy.compareExtents(baseline,view,star);
    output.textContent="Rows: "+cmp.before_rows+" → "+cmp.after_rows+" · Slot: "+cmp.before_slot+" → "+cmp.after_slot+
      " · Radial quantization ceiling (mas): "+cmp.before_radial+" → "+cmp.after_radial+
      " · Azimuth (mas): "+(cmp.before_azimuth??"undefined")+" → "+(cmp.after_azimuth??"undefined")+
      (cmp.ring_changed?" · Complete-ring change":" · Same complete-ring grid");

  }
  function showRegions(){const f=el("filter").value.trim().toLowerCase();el("regions").replaceChildren(...names.filter(x=>(x.code+" "+x.name).toLowerCase().includes(f)).map(x=>{const li=document.createElement("li");li.textContent=x.code+" · "+x.name;return li;}));}
  async function get(url,max){const r=await fetch(url,{cache:"no-store"});if(!r.ok)throw Error("HTTP "+r.status);const b=await r.arrayBuffer();if(b.byteLength>max)throw Error("file size");return b;}
  try{
    const b=await get("/api/v1/celestial/catalog",4*1024*1024);cat=CelestialStudy.catalogue(JSON.parse(new TextDecoder("utf-8",{fatal:true}).decode(b)));
    const pre=new TextEncoder().encode(cat.schema+"\x00"),joined=new Uint8Array(pre.length+b.byteLength);joined.set(pre);joined.set(new Uint8Array(b),pre.length);
    catalogSHA=Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",joined)),x=>x.toString(16).padStart(2,"0")).join("");
    for(const s of cat.stars.filter(s=>s.active))el("star").add(new Option(s.name,s.id));
    el("star").value="hip:11767";if(!el("star").value)el("star").selectedIndex=0;
    for(const id of ["extent","rotation","flower","sectors","pattern","star","zoom","focus","flower-density","sky-compare-baseline"])el(id).addEventListener("input",render);
    const nativeStatus=el("native-sky-status"),nativeFollow=el("native-sky-follow");
    function clearNative(){
      nativeGeneration++;nativeFollow.checked=false;nativeAnchor=null;nativePrevious=null;nativeLast=null;canonicalAnchor=null;
      nativeStatus.textContent="Manual model extent; no native anchor.";
      el("canonical-sky-status").textContent="No canonical local review selected.";
    }
    el("extent").addEventListener("input",()=>{if(!nativeApplying)clearNative();});
    async function readNative(){
      if(nativeBusy)return;
      nativeBusy=true;el("native-sky-refresh").disabled=true;
      const generation=nativeGeneration;
      nativeStatus.textContent="Reading native frontier…";
      try{
        const r=await fetch("/api/v1/frontier",{cache:"no-store",signal:AbortSignal.timeout(12000)});
        if(!r.ok)throw Error("native bridge unavailable");
        const envelope=await r.json();
        if(envelope.body?.schema!=="inpinity.frontier-pair.study.v1"||envelope.body.atomic_consensus_snapshot!==false||!(/^[a-f0-9]{64}$/).test(envelope.checkpoint_sha256))throw Error("frontier scope");
        const a={...CelestialStudy.nativeExtent(envelope.body.native),checkpoint_sha256:envelope.checkpoint_sha256};
        if(generation!==nativeGeneration)return;
        if(nativeLast&&(a.genesis_sha256!==nativeLast.genesis_sha256||a.network!==nativeLast.network||
           a.height<nativeLast.height||(a.height===nativeLast.height&&a.app_hash!==nativeLast.app_hash)))throw Error("native anchor changed or regressed");
        let opt=el("native-sky-option");
        if(!opt){opt=new Option("Native candidate frontier",a.view_slots);opt.id="native-sky-option";el("extent").add(opt);}
        opt.value=a.view_slots;opt.textContent="Native candidate · "+a.view_slots+" slots";
        el("extent").value=a.view_slots;
        if(nativeLast&&a.height>nativeLast.height)nativePrevious=nativeLast;
        nativeLast=a;nativeAnchor=a;canonicalAnchor=null;el("canonical-sky-status").textContent="No canonical local review selected.";nativeApplying=true;
        try{el("extent").dispatchEvent(new Event("input",{bubbles:true}));}finally{nativeApplying=false;}
        nativeStatus.textContent="Height "+a.height+" · emission ordinal "+a.ordinal+" · "+a.complete_rows+" complete rings · "+
          (a.independently_verified?"local monetary proof verified by separate process":"node-reported monetary state")+
          " · candidate geometry, not a digit commitment.";
      }catch(e){if(generation===nativeGeneration){nativeAnchor=null;nativeStatus.textContent="Native frontier unavailable: "+e.message+" · displayed extent is a model only.";}}
      finally{nativeBusy=false;el("native-sky-refresh").disabled=false;}
    }
    el("canonical-sky-refresh").onclick=async()=>{
      const button=el("canonical-sky-refresh"),status=el("canonical-sky-status");
      button.disabled=true;const generation=nativeGeneration;
      try{
        const res=await fetch("/api/v1/frontier",{cache:"no-store",signal:AbortSignal.timeout(12000)});
        if(!res.ok)throw Error("canonical registry review unavailable");
        const envelope=await res.json();
        if(envelope.body?.schema!=="inpinity.frontier-pair.study.v1"||envelope.body.atomic_consensus_snapshot!==false||!(/^[a-f0-9]{64}$/).test(envelope.checkpoint_sha256))throw Error("frontier scope");
        const c={...CelestialStudy.canonicalExtent(envelope.body.canonical),checkpoint_sha256:envelope.checkpoint_sha256};
        if(generation!==nativeGeneration)return;
        clearNative();canonicalAnchor=c;
        let opt=el("canonical-sky-option");
        if(!opt){opt=new Option("Mathematically reviewed frontier",c.view_slots);opt.id="canonical-sky-option";el("extent").add(opt);}
        opt.value=c.view_slots;opt.textContent="Canonical local review · "+c.view_slots+" slots";
        el("extent").value=c.view_slots;render();
        status.textContent=c.rows+" complete rings · "+c.view_slots+" locally recomputed slots · report "+c.report_sha256.slice(0,12)+" · NOT registered on-chain.";
      }catch(e){if(generation===nativeGeneration){canonicalAnchor=null;status.textContent="Unavailable: "+e.message;}}
      finally{button.disabled=false;}
    };
    el("native-sky-refresh").onclick=readNative;
    nativeFollow.addEventListener("change",()=>{if(nativeFollow.checked)readNative();else nativeGeneration++;});
    setInterval(()=>{if(nativeFollow.checked&&!document.hidden)readNative();},10000);
    el("reset").onclick=()=>{clearNative();el("rotation").value=0;el("extent").value="1000000";el("zoom").value=1;el("focus").checked=false;el("flower-density").value=3;render();};
    el("export").onclick=()=>{const view=el("extent").value,report={schema:"inpinity.celestial.explorer-study.v1",evidence:"unverified-offline-study",native_anchor:nativeAnchor,canonical_anchor:canonicalAnchor,previous_native_anchor:nativeAnchor?nativePrevious:null,profile:CelestialStudy.PROFILE,catalog_sha256:catalogSHA,view_slots:view,rotation:Number(el("rotation").value),stars:cat.stars.filter(s=>s.active).map(s=>({id:s.id,...CelestialStudy.project(view,s.ra_mas,s.dec_mas)}))};const url=URL.createObjectURL(new Blob([JSON.stringify(report,null,2)],{type:"application/json"})),a=document.createElement("a");a.href=url;a.download="celestial-study.json";a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);};
    render();el("view").hidden=false;el("status").textContent="Local catalogue · J2000.0 · unverified study · "+catalogSHA.slice(0,12);
  }catch(e){el("view").hidden=true;el("status").textContent="Catalogue unavailable: "+e.message;}
  try{names=CelestialStudy.regions(new TextDecoder("utf-8",{fatal:true}).decode(await get("/api/v1/celestial/regions",16384)));el("region-status").textContent=names.length+" region identities · reference only";el("filter").addEventListener("input",showRegions);showRegions();}catch(e){el("region-status").textContent="Region reference unavailable: "+e.message;}
})();
