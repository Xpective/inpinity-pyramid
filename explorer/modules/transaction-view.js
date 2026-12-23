const TransactionView=(()=>{
  "use strict";
  const hash=v=>typeof v==="string"&&/^[0-9a-f]{64}$/.test(v);
  const height=v=>typeof v==="string"&&/^[1-9][0-9]{0,18}$/.test(v)&&BigInt(v)<(1n<<63n);
  const uint32=v=>Number.isSafeInteger(v)&&v>=0&&v<2**32;
  function summarize(r,txid){
    if(!hash(txid)||r?.schema!=="inpinity.transaction-observation.v1"||
       r.network!=="inpinity-pyramid-1"||r.txid!==txid||
       !height(r.height)||!height(r.height_before)||!height(r.height_after)||
       BigInt(r.height)>BigInt(r.height_before)||BigInt(r.height_before)>BigInt(r.height_after)||
       !uint32(r.index)||!uint32(r.code)||r.execution_reported!==(r.code===0?"success":"failure")||
       r.bytes_hash_verified!==true||
       !["inclusion_proof_verified","execution_proof_verified","chain_finality_proven","broadcast_enabled"].every(k=>r[k]===false))
      throw Error("Invalid local transaction observation");
    return {txid,network:r.network,height:r.height,index:String(r.index),code:String(r.code),
      status:r.code===0?"Reported successful":"Reported failed",
      evidence:"Transaction bytes match SHA-256; inclusion, execution and finality not independently proven."};
  }
  return {hash,summarize};
})();
if(typeof module!=="undefined")module.exports=TransactionView;
if(typeof document!=="undefined")(()=>{
  "use strict";
  const form=document.getElementById("control-tx-form"),input=document.getElementById("control-tx-hash"),
        status=document.getElementById("control-tx-status"),output=document.getElementById("control-tx-details");
  let request=0;
  input.addEventListener("input",()=>{request++;output.replaceChildren();status.textContent="Hash changed · query again.";});
  form.addEventListener("submit",async e=>{
    e.preventDefault();const id=++request,txid=input.value.trim().toLowerCase();
    output.replaceChildren();
    if(!TransactionView.hash(txid)){status.textContent="Invalid transaction hash";return;}
    status.textContent="Checking local RPC…";
    try{
      const response=await fetch("/api/v1/transaction/"+txid,{cache:"no-store",signal:AbortSignal.timeout(10000)});
      if(!response.ok)throw Error("HTTP "+response.status);
      const info=TransactionView.summarize(await response.json(),txid);
      if(id!==request)return;
      for(const [label,value] of [["Transaction",info.txid],["Network",info.network],["Block",info.height],["Index",info.index],["Result code",info.code],["Evidence",info.evidence]]){
        const row=document.createElement("div"),name=document.createElement("dt"),data=document.createElement("dd");
        name.textContent=label;data.textContent=value;row.append(name,data);output.append(row);
      }
      status.textContent=info.status+" · node-reported only";
    }catch(error){if(id===request){output.replaceChildren();status.textContent="Transaction observation unavailable: "+error.message;}}
  });
})();
