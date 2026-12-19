/* Read-only navigation for exact numerical samples. One-based slots. */
(function(root){
  "use strict";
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
    return {target,points};
  }
  function link(sample,selected){
    const slots=sample?.slots,sources=sample?.sources,target=sample?.target;
    if(!Array.isArray(slots)||!Array.isArray(sources)||typeof target!=="string"||
       !/^[0-9]{1,384}$/.test(target)||slots.length!==target.length||sources.length!==slots.length||
       new Set(slots).size!==slots.length||!slots.every(s=>Number.isInteger(s)&&s>=1&&s<=1000000))return null;
    const channels=sources.map(s=>({pi:"p",phi:"f",both:"b"})[s]);
    if(channels.some(s=>!s))return null;
    const params=new URLSearchParams({path:slots.join(","),sources:channels.join(","),digits:target,slot:String(slots.includes(selected)?selected:slots[0])});
    return "./?"+params.toString()+"#pyramid-view";
  }
  const api={decode,link};
  if(typeof module==="object"&&module.exports)module.exports=api;
  else root.InpinityResearchPath=api;
})(globalThis);
