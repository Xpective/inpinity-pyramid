/* Build text-only, pinned commands for the human's own terminal.
 * No execution, network access or browser write permissions. */
(function(root){
  "use strict";
  const languages=new Set(["de","en","la","he","el","grc","ru"]);
  const digest=v=>typeof v==="string"&&/^[a-f0-9]{64}$/.test(v);
  function safeText(v,max){
    return typeof v==="string"&&v.trim().length>0&&Array.from(v).length<=max&&
      !/[\p{C}\p{Zl}\p{Zp}]/u.test(v);
  }
  function quote(v){return "'"+v.replace(/'/g,"'\"'\"'")+"'";}
  function command(kind,data,preview){
    if(!data||!preview||!["lesson","simulation"].includes(kind))return null;
    const required=["question_id","answer_id","review_id","language","word","sentence"];
    const keys=Object.keys(data);
    const paired=Object.hasOwn(data,"related")||Object.hasOwn(data,"related_language");
    const allowed=paired?required.concat(["related","related_language"]):required;
    if(keys.length!==allowed.length||allowed.some(k=>!Object.hasOwn(data,k)))return null;
    if(!["question_id","answer_id","review_id"].every(k=>digest(data[k]))||
      !languages.has(data.language)||!safeText(data.word,64)||!safeText(data.sentence,600)||
      (paired&&(!languages.has(data.related_language)||!safeText(data.related,64)))||
      !digest(preview.preview_sha256)||preview.local_only!==true||
      preview.requires_explicit_confirmation!==true||
      ["learning_mutated","consensus_mutated","real_payment","reward_reserved","source_verified"].some(k=>preview[k]!==false))return null;
    const args=["python3","-B","chain/ai-engine/ai_core.py"];
    const refs=kind==="lesson"?preview:preview.refs;
    if(!refs||refs.question_id!==data.question_id||refs.answer_sha256!==data.answer_id||
      refs.review_sha256!==data.review_id)return null;
    if(kind==="lesson"){
      if(preview.kind!=="inpinity-pyramid-word-lesson-preview"||
        preview.status!=="ready_for_explicit_operator_confirmation"||
        !digest(preview.lesson_head)||preview.candidate?.payload?.sentence!==data.sentence)return null;
      args.push("--expected="+preview.lesson_head,"pyramid-word-lesson","apply");
    }else{
      if(preview.kind!=="inpinity-pyramid-word-reward-preview"||
        preview.status!=="ready_for_explicit_simulation_confirmation"||
        preview.mode!=="SIMULATED INPI"||preview.redeemable!==false||
        preview.independent_review_verified!==false||preview.amount!==1)return null;
      args.push("pyramid-word-reward","record");
    }
    for(const k of allowed)args.push("--"+k.replace(/_/g,"-")+"="+data[k]);
    args.push("--preview-id="+preview.preview_sha256,"--confirm");
    return args.map(quote).join(" ");
  }
  const api={command};
  if(typeof module==="object"&&module.exports)module.exports=api;
  else root.InpinityResearchConfirm=api;
})(globalThis);
