"use strict";
const RangeHistory=(()=>{
 const hash=x=>typeof x==="string"&&/^[a-f0-9]{64}$/.test(x);
 function inspect(v){
  if(v?.Schema!=="inpinity.native-range-history.review.v1"||v.Chain!=="inpinity-native-release-review"||
   ![v.GenesisSHA256,v.AppHash,v.BootstrapPin].every(hash)||!Number.isSafeInteger(v.Height)||v.Height<1||
   v.MembershipsVerified!==true||v.AppHashAuthenticatedByVerifier!==false||v.ProductionAuthorized!==false||v.EconomicRights!==false||
   !Array.isArray(v.Epochs)||v.Epochs.length<1||v.Epochs.length>16||!Array.isArray(v.Slots)||v.Slots.length<1||v.Slots.length>16)throw Error("review scope");
  let height=0;
  for(let i=0;i<v.Epochs.length;i++){
   const e=v.Epochs[i],a=e.Authority;
   if(!hash(e.Pin)||a.Chain!==v.Chain||a.GenesisSHA256!==v.GenesisSHA256||a.Epoch!==i+1||
    !Number.isSafeInteger(e.ActivatedAt)||e.ActivatedAt<=height||e.ActivatedAt>v.Height||
    !Array.isArray(a.Keys)||a.Keys.length<2||a.Keys.length>16||!a.Keys.every(hash)||
    a.Keys.some((k,j)=>j>0&&k<=a.Keys[j-1])||!Number.isInteger(a.Threshold)||a.Threshold<2||a.Threshold>a.Keys.length)throw Error("authority history");
   height=e.ActivatedAt;
  }
  if(v.Epochs[0].Pin!==v.BootstrapPin)throw Error("bootstrap mismatch");
  let slot=1000000;
  for(const s of v.Slots){
   if(!Number.isSafeInteger(s.Slot)||s.Slot<=slot||s.CandidateHeight!==s.Slot+1||!hash(s.ManifestPin)||
    !Number.isInteger(s.Score)||s.Score<0||s.QualifiesByScore!==(s.Score>190)||s.EconomicRights!==false||s.ProductionAuthorized!==false||
    !Number.isSafeInteger(s.AdmissionHeight)||s.AdmissionHeight<1||s.AdmissionHeight>v.Height)throw Error("slot review");
   const status=s.AdmissionHeight>s.CandidateHeight?"late_admission_no_entitlement":v.Height<s.CandidateHeight?"future_candidate_no_entitlement":"candidate_height_reached_no_entitlement";
   if(s.Status!==status)throw Error("slot status");slot=s.Slot;
  }
  return v;
 }
 return {inspect};
})();
if(typeof module!=="undefined")module.exports=RangeHistory;
if(typeof document!=="undefined")(()=>{
 const el=id=>document.getElementById("range-history-"+id);
 let current=null;
 function clear(){current=null;for(const id of ["epoch","slot"]){el(id).replaceChildren();el(id).disabled=true;}el("authority").textContent="";el("detail").textContent="";}
 function render(){if(!current)return;el("authority").textContent=JSON.stringify(current.Epochs[Number(el("epoch").value)],null,2);el("detail").textContent=JSON.stringify(current.Slots[Number(el("slot").value)],null,2);}
 el("epoch").onchange=render;el("slot").onchange=render;
 el("load").onclick=async()=>{
  clear();el("load").disabled=true;
  try{
   const f=el("file").files[0],pin=el("pin").value.trim();
   if(!f||f.size>262144||!(/^[a-f0-9]{64}$/).test(pin))throw Error("file and retained hash required");
   const bytes=await f.arrayBuffer(),hash=Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",bytes)),x=>x.toString(16).padStart(2,"0")).join("");
   if(hash!==pin)throw Error("summary hash mismatch");
   current=RangeHistory.inspect(JSON.parse(new TextDecoder("utf-8",{fatal:true}).decode(bytes)));
   current.Epochs.forEach((v,i)=>el("epoch").add(new Option("Epoch "+v.Authority.Epoch+" · block "+v.ActivatedAt,i)));
   current.Slots.forEach((v,i)=>el("slot").add(new Option("Slot "+v.Slot+" · score "+v.Score,i)));
   el("epoch").disabled=false;el("slot").disabled=false;render();
   el("status").textContent="Exact summary file hash matched · state at H="+current.Height+" · offline verifier reported memberships; AppHash trust remains external.";
  }catch(e){clear();el("status").textContent="Rejected: "+e.message;}
  finally{el("load").disabled=false;}
 };
})();
