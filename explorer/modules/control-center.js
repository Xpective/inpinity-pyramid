const FrontierOverview=(()=>{
  "use strict";
  const hash=v=>typeof v==="string"&&/^[a-f0-9]{64}$/.test(v);
  function summarize(n,c){
    let native="Native checkpoint unavailable",canonical="Mathematical review unavailable",gap="No on-chain extension asserted.";
    let ordinal=null,last=null;
    if(n?.schema==="inpinity.explorer.native-local.v1"&&/^inpinity-local-[a-f0-9]{24}$/.test(n.network)&&hash(n.genesis_sha256)&&hash(n.app_hash)&&
       Number.isSafeInteger(n.height)&&n.height>=2&&n.ordinal===n.height-1&&typeof n.independently_verified==="boolean"&&n.production_authorized===false){
      ordinal=BigInt(n.ordinal);native="Height "+n.height+" · ordinal "+ordinal+" · "+(n.independently_verified?"local monetary proof verified":"node-reported");
    }
    const b=c?.review?.body,limits=["onchain_registered","economic_rights","learning_mutated","production_authorized"];
    if(c?.schema==="inpinity.canonical-range-context.v1"&&c.evidence==="local-mathematical-recomputation"&&b?.schema==="inpinity.canonical-prefix-review.v1"&&
       b.genesis_root==="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"&&hash(c.review.report_sha256)&&hash(b.manifest_head)&&
       b.mathematical_interval_verified===true&&b.separate_implementation_agreement===true&&b.external_source_authenticated===false&&
       limits.every(k=>c[k]===false&&b[k]===false)&&typeof b.last_verified_slot==="string"&&/^[1-9][0-9]{0,6}$/.test(b.last_verified_slot)&&
       typeof b.complete_rows==="string"&&/^[1-9][0-9]{0,3}$/.test(b.complete_rows)){
      const v=BigInt(b.last_verified_slot),r=BigInt(b.complete_rows);
      if(v>1000000n&&v<=1100001n&&v===r*r){last=v;canonical=r+" rows · "+v+" slots · local mathematical review · "+c.review.report_sha256.slice(0,12);}
    }
    if(ordinal!==null&&last!==null){
      const target=ordinal>1000000n?ordinal:1000000n;
      gap=(last>=target?"Mathematical coverage ahead by "+(last-target)+" slots":"Candidate geometry exceeds reviewed digits by "+(target-last)+" slots")+
        " · separate sources; no on-chain extension or rights implied.";
    }
    return {native,canonical,gap};
  }
  return {summarize};
})();
if(typeof module!=="undefined")module.exports=FrontierOverview;
if(typeof document!=="undefined")(() => {
  "use strict";
  const el=id=>document.getElementById(id);
  const put=(id,v)=>{el(id).textContent=v;};
  const get=async(path,ai=false)=>{
    const res=await fetch("/api/v1/"+path,{cache:"no-store",signal:AbortSignal.timeout(path==="frontier"?12000:6000),
      headers:ai?{"X-Inpinity-AI":"1"}:{}});
    if(!res.ok)throw Error("HTTP "+res.status);
    return res.json();
  };
  const decimal=v=>typeof v==="string"&&/^(0|[1-9][0-9]{0,77})$/.test(v);
  let busy=false,frontierReport=null;
  el("control-frontier-export").addEventListener("click",()=>{
    if(!frontierReport)return;
    const url=URL.createObjectURL(new Blob([JSON.stringify(frontierReport,null,2)],{type:"application/json"})),a=document.createElement("a");
    a.href=url;a.download="frontier-evidence.json";a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);
  });
  async function refresh(){
    if(busy)return;
    busy=true;el("control-refresh").disabled=true;
    put("control-network","Checking local RPC…");
    put("control-ai","Checking local options…");
    put("control-economy","Checking offline model…");
    put("control-security","Checking reference archive…");
    frontierReport=null;el("control-frontier-export").disabled=true;put("control-frontier-pin","No paired checkpoint.");
    put("control-native-frontier","Checking native checkpoint…");put("control-canonical-frontier","Checking mathematical review…");put("control-frontier-gap","Separate evidence sources.");
    try{
      const [node,model,studio,ref,paired,readiness]=await Promise.allSettled([get("status"),get("tokenomics/distribution"),get("ai/studio",true),get("reference"),get("frontier"),get("mainnet-readiness")]);
      const p=readiness.status==="fulfilled"?readiness.value?.body:null;
      if(p?.schema==="inpinity.mainnet-readiness.review.v1"&&p.gate_count===94&&p.formal_acceptance_verified===0&&p.mainnet_authorized===false&&p.production_authorized===false&&/^[a-f0-9]{40}$/.test(p.revision))put("control-production","Review required · 0 / 94 formal acceptances verified · "+p.revision.slice(0,7)+" · no launch approval");
      else put("control-production","Local review unavailable · no launch approval");
      const envelope=paired.status==="fulfilled"?paired.value:null,b=envelope?.body;
      const valid=b?.schema==="inpinity.frontier-pair.study.v1"&&/^[a-f0-9]{64}$/.test(envelope.checkpoint_sha256)&&
        ["atomic_consensus_snapshot","extension_admitted","learning_mutated","economic_rights","production_authorized"].every(k=>b[k]===false);
      const f=FrontierOverview.summarize(valid?b.native:null,valid?b.canonical:null);
      if(valid&&(b.native||b.canonical)){
        frontierReport=envelope;el("control-frontier-export").disabled=false;
        const plan=b.plan;
        put("control-frontier-pin","Pair "+envelope.checkpoint_sha256.slice(0,12)+(plan?" · target row "+plan.bounded_target_rows+(plan.budget_exhausted?" · compute budget exhausted":""):"")+" · non-atomic local evidence");
      }
      put("control-native-frontier",f.native);put("control-canonical-frontier",f.canonical);put("control-frontier-gap",f.gap);
      let count=0;
      if(node.status==="fulfilled"){
        const s=node.value.result;
        if(s&&typeof s.node_info?.network==="string"&&decimal(s.sync_info?.latest_block_height)&&typeof s.sync_info.catching_up==="boolean"){
          put("control-network",s.node_info.network+" · height "+s.sync_info.latest_block_height+(s.sync_info.catching_up?" · catching up":" · reported, not proof"));count++;
        }else put("control-network","Invalid RPC observation");
      }else put("control-network","RPC unavailable");
      if(model.status==="fulfilled"&&model.value.status==="SYNTHETIC_OFFLINE_ONLY"&&model.value.shares?.rarity==="2"){
        put("control-economy","Draft 2% Rarity allocation · no live payout asserted");count++;
      }else put("control-economy","Offline model unavailable");
      if(studio.status==="fulfilled"&&["coach","visual","research","inbox"].every(k=>typeof studio.value[k]==="boolean")){
        put("control-ai",["coach","visual","research","inbox"].filter(k=>studio.value[k]).join(", ")||"Optional server capabilities disabled");count++;
      }else put("control-ai","Local options unavailable · image workspace remains accessible");
      if(ref.status==="fulfilled"&&ref.value.merkle_status==="DRAFT_NOT_FROZEN"&&ref.value.slot_count==="1000000"){
        put("control-security","Local reference checked · Merkle protocol not frozen");count++;
      }else put("control-security","Reference check unavailable");
      put("control-status",count+" / 4 sources responded with expected data · checked "+new Date().toLocaleTimeString()+" · no independent consensus proof");
    }finally{busy=false;el("control-refresh").disabled=false;}
  }
  let request=0;
  const form=el("control-wallet-form"),input=el("control-wallet-address"),output=el("control-wallet-balances");
  input.addEventListener("input",()=>{request++;output.replaceChildren();put("control-wallet-status","Address changed · query again.");});
  form.addEventListener("submit",async e=>{
    e.preventDefault();const id=++request,address=input.value.trim();
    output.replaceChildren();put("control-wallet-status","Checking public address…");
    if(!/^inpi1[a-z0-9]{38}$/.test(address)){put("control-wallet-status","Invalid public account address");return;}
    try{
      const r=await get("wallet/"+encodeURIComponent(address));
      if(id!==request)return;
      if(r.schema!=="inpinity.wallet-observation.v1"||r.address!==address||r.proof_verified!==false||
        r.network!=="inpinity-pyramid-1"||!decimal(r.height_before)||!decimal(r.height_after)||
        !Array.isArray(r.balances)||r.balances.length>100||
        !r.balances.every(c=>typeof c.denom==="string"&&decimal(c.amount)))throw Error("Invalid observation");
      for(const coin of r.balances){
        const row=document.createElement("div"),name=document.createElement("dt"),amount=document.createElement("dd");
        name.textContent=coin.denom;amount.textContent=BigInt(coin.amount).toLocaleString("en-US");row.append(name,amount);output.append(row);
      }
      put("control-wallet-status",r.network+" · RPC window "+r.height_before+"–"+r.height_after+
        " · SDK balance observation, not height-pinned"+(r.balances.length?"":" · no returned balances"));
    }catch(error){if(id===request){output.replaceChildren();put("control-wallet-status","Unavailable or invalid address: "+error.message);}}
  });
  el("control-refresh").addEventListener("click",refresh);
  refresh();
})();
