"use strict";
(()=>{
  const el=id=>document.getElementById(id),encoder=new TextEncoder();
  const selectors=["lab-a","lab-b","lab-c"];
  let cat,pin,names=new Map(),report=null,seq=0;
  const canonical=x=>Array.isArray(x)?"["+x.map(canonical).join(",")+"]":x!==null&&typeof x==="object"?"{"+Object.keys(x).sort().map(k=>JSON.stringify(k)+":"+canonical(x[k])).join(",")+"}":JSON.stringify(x);
  async function digest(domain,bytes){
    // Existing language-report v1 uses literal backslash + zero, unlike catalogue NUL.
    const pre=encoder.encode(domain+(domain==="inpinity-language-report-v1"?"\\0":"\x00")),all=new Uint8Array(pre.length+bytes.length);
    all.set(pre);all.set(bytes,pre.length);
    return Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",all)),x=>x.toString(16).padStart(2,"0")).join("");
  }
  function invalidate(message){
    seq++;report=null;el("lab-result").hidden=true;el("lab-export").disabled=true;
    el("lab-run").disabled=!cat;el("lab-status").textContent=message;
  }
  function tr(values){const r=document.createElement("tr");for(const v of values){const c=document.createElement("td");c.textContent=String(v);r.append(c);}return r;}
  function ratio(t){return t.sides_arcsec[0]?(t.sides_arcsec[2]/t.sides_arcsec[0]).toFixed(7):"undefined";}
  const percent=x=>x?(x.relative_error_ppm_ceil/10000).toFixed(4)+"%":"undefined";
  function show(r){
    el("lab-ratio").textContent=ratio(r.focus);el("lab-extent").textContent=r.view_slots;el("lab-hash").textContent=r.report_sha256;
    el("lab-checks").replaceChildren(...["pi","phi"].map(k=>{
      const x=r.focus.ratio_checks?.[k],c=r.comparison[k];
      return tr([k==="pi"?"π":"φ",percent(x),x?(x.within_fixed_tolerance?"within":"outside"):"undefined",String(c.controls_at_least_as_close??"undefined")+" / "+c.evaluated_controls]);
    }));
    el("lab-controls").replaceChildren(...r.controls.map(t=>tr([t.ids.map(id=>names.get(id)).join(" / "),ratio(t),percent(t.ratio_checks?.pi),percent(t.ratio_checks?.phi)])));
    el("lab-pairs").replaceChildren(...r.pairs.map(p=>tr([p.ids.map(id=>names.get(id)).join(" – "),(p.separation_arcsec/3600).toFixed(4)])));
    el("lab-slots").replaceChildren(...Object.entries(r.projected_slots).map(([id,s])=>{const li=document.createElement("li");li.textContent=names.get(id)+" · "+s;return li;}));
    el("lab-limitations").textContent="Review required; no independent holdout, source authenticity or physical inference. No learning, promotion, rewards or consensus writes.";
    el("lab-result").hidden=false;el("lab-export").disabled=false;
  }
  async function analyze(){
    invalidate("Checking local hypothesis…");const turn=seq;
    const stars=selectors.map(id=>el(id).value).sort(),slots=el("extent").value;
    if(new Set(stars).size!==3){el("lab-status").textContent="Choose three distinct stars.";return;}
    el("lab-run").disabled=true;
    try{
      const response=await fetch("/api/v1/ai/celestial-lab",{method:"POST",headers:{"Content-Type":"application/json","X-Inpinity-AI":"1"},body:JSON.stringify({catalogue_pin:pin,stars,slots})});
      if(!response.ok)throw Error("HTTP "+response.status);
      const bytes=await response.arrayBuffer();if(bytes.byteLength>2097152)throw Error("report budget");
      const r=JSON.parse(new TextDecoder("utf-8",{fatal:true}).decode(bytes));
      if(r.kind!=="inpinity-celestial-lab"||r.schema!==1||r.catalog_sha256!==pin||r.view_slots!==slots||
         JSON.stringify(r.focus?.ids)!==JSON.stringify(stars)||r.decision!=="review_required"||
         ["learning_mutated","promoted","consensus_mutated","reward_reserved"].some(k=>r[k]!==false))throw Error("report identity");
      const {report_sha256,...body}=r;
      if(await digest("inpinity-language-report-v1",encoder.encode(canonical(body)))!==report_sha256)throw Error("report hash");
      if(turn!==seq)return;
      show(r);report=r;el("lab-status").textContent="Local report hash checked · review required · "+r.source_evidence;
    }catch(e){if(turn===seq)invalidate("Study unavailable: "+e.message);}
    finally{if(turn===seq)el("lab-run").disabled=false;}
  }
  for(const id of [...selectors,"extent"])el(id).addEventListener("input",()=>invalidate("Selection changed. Run a new review."));
  el("reset").addEventListener("click",()=>invalidate("Model reset. Run a new review."));
  el("lab-run").onclick=analyze;
  el("lab-export").onclick=()=>{
    if(!report)return;
    const url=URL.createObjectURL(new Blob([JSON.stringify(report,null,2)],{type:"application/json"})),a=document.createElement("a");
    a.href=url;a.download="celestial-lab-report.json";a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);
  };
  (async()=>{
    try{
      const r=await fetch("/api/v1/celestial/catalog",{cache:"no-store"});
      if(!r.ok)throw Error("catalogue HTTP "+r.status);
      const b=new Uint8Array(await r.arrayBuffer());if(b.length>65536)throw Error("catalogue budget");
      const c=CelestialStudy.catalogue(JSON.parse(new TextDecoder("utf-8",{fatal:true}).decode(b)));
      pin=await digest(c.schema,b);
      const active=c.stars.filter(s=>s.active);
      if(active.length!==4)throw Error("four-star study only");
      names=new Map(active.map(s=>[s.id,s.name]));
      for(const id of selectors)for(const s of active)el(id).add(new Option(s.name,s.id));
      for(const [i,s] of ["hip:102098","hip:91262","hip:97649"].entries())el(selectors[i]).value=s;
      cat=c;invalidate("Ready · local catalogue pin, not independent source authentication.");
    }catch(e){invalidate("Catalogue unavailable: "+e.message);}
  })();
})();
