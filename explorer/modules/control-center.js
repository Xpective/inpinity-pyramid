(() => {
  "use strict";
  const el=id=>document.getElementById(id);
  const put=(id,v)=>{el(id).textContent=v;};
  const get=async(path,ai=false)=>{
    const res=await fetch("/api/v1/"+path,{cache:"no-store",signal:AbortSignal.timeout(6000),
      headers:ai?{"X-Inpinity-AI":"1"}:{}});
    if(!res.ok)throw Error("HTTP "+res.status);
    return res.json();
  };
  const decimal=v=>typeof v==="string"&&/^(0|[1-9][0-9]{0,77})$/.test(v);
  let busy=false;
  async function refresh(){
    if(busy)return;
    busy=true;el("control-refresh").disabled=true;
    put("control-network","Checking local RPC…");
    put("control-ai","Checking local options…");
    put("control-economy","Checking offline model…");
    put("control-security","Checking reference archive…");
    try{
      const [node,model,studio,ref]=await Promise.allSettled([get("status"),get("tokenomics/distribution"),get("ai/studio",true),get("reference")]);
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
