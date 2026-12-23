(() => {
 "use strict";
 const f=document.getElementById("native-review-file"),s=document.getElementById("native-review-status"),o=document.getElementById("native-review-output");
 const check=(v,m)=>{if(!v)throw Error(m);};
 const hash=v=>typeof v==="string"&&/^[a-f0-9]{64}$/.test(v);
 const integer=v=>typeof v==="number"&&Number.isSafeInteger(v)&&v>0;
 const units=v=>{check(typeof v==="string"&&/^(0|[1-9][0-9]{0,77})$/.test(v),"invalid amount");return BigInt(v);};
 const ROOT="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356";
 const keys=["Gross","RegularBurned","ExternalBurned","Net","ActualSupply","RarityHeld","RarityReserve"];
 const fmt=v=>{const n=units(v),base=10n**18n;return (n/base).toLocaleString("en-US")+"."+(n%base).toString().padStart(18,"0")+" INPI";};
 function inspect(r){
  check(r.schema==="inpinity.native-four-process-review.v1"&&hash(r.genesis_sha256)&&r.production_authorized===false&&r.public_daemon_started===false&&r.independent_operators_authenticated===false,"unsupported report");
  const snapshots=[r.before,r.outage_start,r.after];let prior=null;
  for(let phase=0;phase<snapshots.length;phase++){
   const rows=snapshots[phase];check(Array.isArray(rows)&&rows.length===4,"four peers required");
   const ids=new Set(),addresses=new Set(),point=rows[0].Point;
   check(point&&integer(point.Height)&&point.GenesisRoot===ROOT&&[point.BlockHash,point.FollowingBlockHash,point.AppHash,point.ArchivePin].every(hash),"checkpoint identity");
   const a=point.Settlement;
   check(a&&a.Height===point.Height&&a.Ordinal===point.Height-1&&point.MonetaryMembershipsVerified===3,"unsupported evidence scope");
   for(const k of keys)units(a[k]);
   check(units(a.Gross)-units(a.RegularBurned)-units(a.ExternalBurned)===units(a.Net)&&a.Net===a.ActualSupply&&units(a.RarityHeld)<=units(a.RarityReserve),"accounting mismatch");
   for(const [i,row] of rows.entries()){
    check(/^[a-f0-9]{40}$/.test(row.NodeID)&&/^[a-f0-9]{40}$/.test(row.ValidatorAddress)&&row.GenesisPin===r.genesis_sha256&&row.Phase===phase+1&&row.PriorReverified===(phase>0),"peer identity");
    ids.add(row.NodeID);addresses.add(row.ValidatorAddress);
    check(JSON.stringify(row.Point)===JSON.stringify(point),"peer divergence");
    if(phase)check(row.NodeID===snapshots[0][i].NodeID&&row.ValidatorAddress===snapshots[0][i].ValidatorAddress,"restart identity changed");
   }
   check(ids.size===4&&addresses.size===4,"duplicate peers");
   if(prior){
    const delta=BigInt(point.Height-prior.Height);check(delta>0n,"height order");
    for(const [k,n] of [["Gross",100n],["Net",90n],["RegularBurned",10n],["RarityReserve",2n]])check(units(a[k])-units(prior.Settlement[k])===delta*n*10n**18n,"emission delta mismatch");
   }
   prior=point;
  }
  check(integer(r.three_validator_progress_blocks)&&r.three_validator_progress_blocks>=3&&integer(r.two_validator_halt_height)&&r.halt_observation_seconds===5,"outage evidence missing");
  return snapshots.map((rows,i)=>{const p=rows[0].Point;return ["Phase "+(i+1)+" · height "+p.Height,"AppHash: "+p.AppHash,...keys.map(k=>k+": "+fmt(p.Settlement[k]))].join("\n");}).join("\n\n")+"\n\nReported 3-validator progress: "+r.three_validator_progress_blocks+" blocks\nReported 2-validator halt: height "+r.two_validator_halt_height+" (5 seconds)";
 }
 let serial=0;
 f.addEventListener("change",async()=>{
  const id=++serial;o.textContent="";s.textContent="Checking report…";
  try{
   const file=f.files[0];check(file&&file.size<=1024*1024,"select JSON up to 1 MiB");
   const r=JSON.parse(await file.text());if(id!==serial)return;
   o.textContent=inspect(r);s.textContent="Imported report: arithmetic and peer agreement checked. Cryptographic claims and report origin NOT authenticated here.";
  }catch(e){if(id===serial){o.textContent="";s.textContent="Rejected: "+e.message;}}
 });
})();
