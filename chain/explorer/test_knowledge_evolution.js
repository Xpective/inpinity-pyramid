"use strict";
const assert=require("node:assert/strict");
const {webcrypto}=require("node:crypto");
const e=require("./knowledge-evolution.js"),h=require("./knowledge-history.js");
const schema="inpinity.knowledge-evolution.dashboard.v1";
const flags=["complete_history","independent_anchor_authenticated","latest_network_tip_verified","private_opening_verified","backup_availability_verified","semantic_replay_verified","active_knowledge","execution_authorized"];
const record=(w,i,p,pin,prev)=>({window:String(w),included:String(i),previous_window:String(p),
 missing_before:String((BigInt(w)-BigInt(p))/100n-1n),record:pin.repeat(64),previous_record:p?prev.repeat(64):"",content:"f".repeat(64)});
const row=(height,pub,pri)=>({header:String(height),state_height:String(BigInt(height)-1n),block:"b".repeat(64),app_hash:"c".repeat(64),public:pub,private:pri});
function body(start,rows){return {schema,network:"fixture",genesis:"a".repeat(64),authority:"inpi1fixture",
 anchor:"d".repeat(64),anchor_height:String(start),rows,signed_observations_replayed_locally:true,
 ...Object.fromEntries(flags.map(k=>[k,false]))};}
async function load(b){return e.load(webcrypto.subtle,h.canonical(b),await h.pin(webcrypto.subtle,schema,b));}
(async()=>{
 const p=record(100,114,0,"1",""),q=record(100,114,0,"2","");
 const b=body(101,[row(102,null,null),row(115,p,q),row(243,p,q),
  row(371,p,record(300,314,100,"3","2")),row(415,record(400,414,200,"4","5"),record(300,314,100,"3","2"))]);
 const checked=await load(b);
 assert.equal(checked.observed_public,2);assert.equal(checked.observed_private,2);
 const t=e.timeline(checked.body);
 assert.deepEqual(t.cells.map(c=>[c.window,c.public.status,c.private.status]),[
  ["100","observed","observed"],["200","referenced","declared-gap"],
  ["300","declared-gap","observed"],["400","observed","unknown"]]);
 assert.equal(e.classify(b,"public","200").record_pin,"5".repeat(64));
 assert.equal(e.classify(b,"private","200").source_window,"300");
 assert.equal(e.classify(b,"public","100").observation,"115");
 assert.equal(e.classify(b,"private","400").status,"unknown");
 assert.deepEqual(e.series(b).map(r=>[r.public,r.private]),[[0,0],[1,1],[1,1],[1,2],[2,2]]);
 for(const w of ["0","101","500","0100","1e2"])assert.throws(()=>e.timeline(b,w));
 const early=await load(body(1,[row(2,null,null)]));
 assert.equal(e.timeline(early.body).cells.length,0);
 const huge=900719925474099300n;
 const later=await load(body(huge,[row(huge+2n,record(huge,huge+1n,0,"6",""),null)]));
 const large=e.timeline(later.body);
 assert.equal(large.maximum,String(huge));assert.ok(large.cells.length<=12);
 assert.equal(large.cells.at(-1).public.status,"observed");
 assert.equal(e.timeline(later.body,"100").cells.length,12);
 assert.equal(e.classify(later.body,"public","100").status,"declared-gap");
 assert.equal(e.classify(later.body,"private","100").status,"unknown");
 console.log("PASS bounded exact knowledge timeline, predecessor/gap/unknown distinction and cumulative observation series");
})().catch(err=>{console.error(err);process.exitCode=1;});
