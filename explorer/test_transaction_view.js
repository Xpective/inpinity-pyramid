"use strict";
const assert=require("node:assert/strict"),v=require("./modules/transaction-view.js");
const hash="a".repeat(64),base={schema:"inpinity.transaction-observation.v1",network:"inpinity-pyramid-1",
 txid:hash,height:"11",height_before:"12",height_after:"12",index:0,code:0,execution_reported:"success",
 bytes_hash_verified:true,inclusion_proof_verified:false,execution_proof_verified:false,
 chain_finality_proven:false,broadcast_enabled:false};
assert.equal(v.summarize(base,hash).status,"Reported successful");
assert.equal(v.summarize({...base,code:7,execution_reported:"failure"},hash).status,"Reported failed");
for(const bad of [{height:"13"},{height_after:"10"},{index:-1},{code:true},{code:7},
 {network:"foreign"},{txid:"b".repeat(64)},{bytes_hash_verified:false},
 {chain_finality_proven:true},{inclusion_proof_verified:true},{execution_proof_verified:true},{broadcast_enabled:true}]){
 assert.throws(()=>v.summarize({...base,...bad},hash));
}
assert.throws(()=>v.summarize(base,"../status"));
console.log("PASS transaction observation UI: 2 accepted and 13 rejected cases");
