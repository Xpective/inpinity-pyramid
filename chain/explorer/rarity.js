"use strict";
const el=id=>document.getElementById(id);
let cursor=null,filter="all/all/0/225",busy=false;
async function read(path,target,format){
 if(busy)return;busy=true;target.textContent="Reading…";
 try{
  const res=await fetch("/api/v1/rarity/"+path,{cache:"no-store"});
  if(!res.ok)throw Error("HTTP "+res.status);
  const doc=await res.json();
  if(doc.schema!=="inpinity.pyramid.rarity.v1"||doc.policy!=="v1.0-axis-neutral"||doc.economic_rights!==false||doc.genesis_root!=="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356")throw Error("unexpected profile");
  target.textContent=format(doc.result);
 }catch(e){target.textContent="Unavailable: "+e.message;}
 finally{busy=false;}
}
el("inspect").addEventListener("submit",e=>{e.preventDefault();const n=Number(el("index").value);if(Number.isInteger(n)&&n>=0&&n<1000000)read("slot/"+n,el("detail"),r=>JSON.stringify(r,null,2));});
function page(start){
 if(busy)return;
 el("next").disabled=true;
 read("search/"+filter+"/"+start,el("results"),r=>{
  cursor=r.next;el("next").disabled=cursor===null;
  return r.items.map(x=>x.index+" ("+x.row+","+x.position+") · "+x.score+" · "+x.tier+" · old "+x.legacy_score).join("\n")+"\nScanned: "+r.scanned;
 });
}
el("search").addEventListener("submit",e=>{e.preventDefault();if(!busy){const min=Number(el("min").value),max=Number(el("max").value);if(min>max){el("results").textContent="Minimum exceeds maximum";return;}filter=[el("tier").value,el("feature").value,min,max].join("/");page(0);}});
el("next").addEventListener("click",()=>{if(cursor!==null)page(cursor);});
el("census").addEventListener("click",()=>read("census",el("total"),r=>JSON.stringify(r,null,2)));

el("extension").addEventListener("submit",async e=>{
 e.preventDefault();const target=el("extension-detail"),slot=el("extension-slot").value;
 if(!/^[1-9][0-9]{0,19}$/.test(slot)||BigInt(slot)<=1000000n){target.textContent="Extension slot required";return;}
 target.textContent="Reading pinned archive…";
 try{
  const res=await fetch("/api/v1/ranges/slot/"+slot,{cache:"no-store"});
  if(!res.ok)throw Error("HTTP "+res.status);
  const doc=await res.json();
  if(doc.schema!=="inpinity.range-observation.study.v1"||doc.slot!==slot||doc.onchain_registered!==false||doc.economic_rights!==false)throw Error("unexpected range profile");
  target.textContent=JSON.stringify(doc,null,2);
 }catch(e){target.textContent="Unavailable: "+e.message;}
});
