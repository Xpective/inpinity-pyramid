"use strict";
const el = id => document.getElementById(id);
let active=false;
async function read(path){
  const res=await fetch(path,{cache:"no-store"});
  if(!res.ok) throw Error("HTTP "+res.status);
  const doc=await res.json();
  if(doc.schema!=="inpinity.pyramid.symmetry.v1"||doc.classification!=="deterministic_observation"||doc.genesis_root!=="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356") throw Error("Unexpected Genesis profile");
  return doc.result;
}
async function inspect(){
  if(active)return;
  const n=Number(el("row").value);
  if(!Number.isInteger(n)||n<1||n>1000)return;
  active=true;el("status").textContent="Reading row "+n;el("board").replaceChildren();el("details").textContent="";
  try{
    const r=await read("/api/v1/symmetry/row/"+n);
    if(r.row!==n||!/^\d+$/.test(r.pi)||!/^\d+$/.test(r.phi)||r.pi.length!==2*n-1||r.phi.length!==2*n-1)throw Error("Invalid row");
    const pi=new Set(r.pi_mirror_left),phi=new Set(r.phi_mirror_left),equal=new Set(r.pi_phi_matches);
    for(let i=1;i<=r.pi.length;i++){
      const box=document.createElement("div");box.className="slot";
      if(i===n)box.classList.add("axis");
      if(equal.has(i))box.classList.add("match");
      const left=Math.min(i,2*n-i);
      for(const [digits,matches,cls] of [[r.pi,pi,"pi"],[r.phi,phi,"phi"]]){
        const span=document.createElement("span");span.textContent=digits[i-1];
        if(matches.has(left)&&i!==n)span.classList.add(cls);
        box.append(span);
      }
      const label=document.createElement("small");label.textContent=String(i);box.append(label);el("board").append(box);
    }
    el("details").textContent="Pi mirrors: "+pi.size+" | Phi mirrors: "+phi.size+" | Pi/Phi matches: "+equal.size+"\nFingerprint: "+r.fingerprint;
    el("status").textContent="Row "+n+" · axis position "+n;
    const axis=el("board").querySelector(".axis");if(axis)axis.scrollIntoView({block:"nearest",inline:"center"});
  }catch(e){el("status").textContent="Unavailable: "+e.message;}
  finally{active=false;}
}
el("search").addEventListener("submit",e=>{e.preventDefault();inspect();});
for(const [id,d] of [["prev",-1],["next",1]])el(id).addEventListener("click",()=>{if(!active){el("row").value=Math.max(1,Math.min(1000,Number(el("row").value)+d));inspect();}});
el("census").addEventListener("click",async()=>{if(active)return;active=true;el("totals").textContent="Reading census";try{el("totals").textContent=JSON.stringify(await read("/api/v1/symmetry/census"),null,2);}catch(e){el("totals").textContent="Unavailable: "+e.message;}finally{active=false;}});
inspect();
