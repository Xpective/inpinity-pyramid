/* Read-only navigation for exact numerical samples. One-based slots. */
(function(root){
  "use strict";
  // A letter can occupy several consecutive slots in reading order.
  function annotate(target,groups){
    if(!Array.isArray(groups)||!groups.length||groups.length>128||
       typeof target!=="string"||!/^[0-9]{1,384}$/.test(target))return null;
    const points=[];
    for(const [index,g] of groups.entries()){
      if(!g||typeof g.letter!=="string"||!/^\p{L}$/u.test(g.letter)||
         !Number.isInteger(g.value)||g.value<1||g.value>900)return null;
      const digits=String(g.value);
      for(const [part,digit] of Array.from(digits).entries())
        points.push({letter:g.letter,value:g.value,group:index,part:part+1,length:digits.length,digit});
    }
    return points.map(p=>p.digit).join("")===target?points:null;
  }
  function letterGroups(word,target){
    const enc=word?.encoding;
    if(!enc||enc.digits!==target||!Array.isArray(enc.values)||typeof word.word!=="string")return null;
    const chars=enc.letters??Array.from(word.word.normalize("NFC").toLowerCase());
    if(!Array.isArray(chars)||chars.length!==enc.values.length)return null;
    const groups=chars.map((letter,i)=>({letter:typeof letter==="string"?letter.toUpperCase():letter,value:enc.values[i]}));
    return annotate(target,groups)?groups:null;
  }
  function wordChoices(target,words){
    const seen=new Set(),out=[];
    for(const word of words){
      const groups=letterGroups(word,target);
      if(!groups)continue;
      const key=JSON.stringify([word.word,groups]);
      if(seen.has(key))continue;
      seen.add(key);out.push({word:word.word,groups});
    }
    return out;
  }
  function decode(search, availableRows, digitAt){
    const params=new URLSearchParams(search);
    if(!params.has("path"))return null;
    const raw=params.get("path"), channels=params.get("sources"), target=params.get("digits");
    if(["path","sources","digits"].some(k=>params.getAll(k).length!==1)||
       !raw||raw.length>3072||!channels||channels.length>768||
       !target||!/^[0-9]{1,384}$/.test(target))throw new Error("Ungültiger Pfadlink");
    const slots=raw.split(","), sources=channels.split(",");
    if(slots.length!==target.length||sources.length!==slots.length||new Set(slots).size!==slots.length)
      throw new Error("Pfadlängen stimmen nicht überein");
    const points=slots.map((s,i)=>{
      if(!/^[1-9][0-9]{0,6}$/.test(s)||Number(s)>Math.min(1000000,availableRows**2)||
         !["p","f","b"].includes(sources[i]))throw new Error("Ungültiger Slot oder Ziffernquelle");
      const slot=Number(s),row=Math.floor(Math.sqrt(slot-1))+1,position=slot-(row-1)**2;
      const pi=String(digitAt("pi",row,position)),phi=String(digitAt("phi",row,position));
      const source=sources[i];
      if((source!=="f"&&pi!==target[i])||(source!=="p"&&phi!==target[i]))
        throw new Error("Pfad stimmt nicht mit Genesis-Ziffern überein");
      return {slot,row,position,source,digit:target[i],order:i+1};
    });
    let groups=null;
    if(params.has("letters")){
      const raw=params.get("letters");
      if(params.getAll("letters").length!==1||!raw||raw.length>8192)throw new Error("Ungültige Buchstabenaufteilung");
      try{groups=JSON.parse(raw);}catch{throw new Error("Ungültige Buchstabenaufteilung");}
      const annotations=annotate(target,groups);
      if(!annotations)throw new Error("Buchstabenwerte stimmen nicht mit dem Zahlencode überein");
      points.forEach((point,i)=>{point.letter=annotations[i];});
    }
    return {target,points,groups};
  }
  function link(sample,selected,groups=null){
    const slots=sample?.slots,sources=sample?.sources,target=sample?.target;
    if(!Array.isArray(slots)||!Array.isArray(sources)||typeof target!=="string"||
       !/^[0-9]{1,384}$/.test(target)||slots.length!==target.length||sources.length!==slots.length||
       new Set(slots).size!==slots.length||!slots.every(s=>Number.isInteger(s)&&s>=1&&s<=1000000))return null;
    const channels=sources.map(s=>({pi:"p",phi:"f",both:"b"})[s]);
    if(channels.some(s=>!s))return null;
    const params=new URLSearchParams({path:slots.join(","),sources:channels.join(","),digits:target,slot:String(slots.includes(selected)?selected:slots[0])});
    if(groups&&annotate(target,groups))params.set("letters",JSON.stringify(groups));
    return "./?"+params.toString()+"#pyramid-view";
  }
  const api={decode,link,annotate,letterGroups,wordChoices};
  if(typeof module==="object"&&module.exports)module.exports=api;
  else root.InpinityResearchPath=api;
})(globalThis);
