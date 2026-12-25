"use strict";
const assert=require("node:assert/strict");
const {inspect}=require("./module-health.js");
const v={chain_id:"inpinity-pyramid-1",production_authorized:false,observed_height:"20105",sdk_module_versions:Object.fromEntries(["auth","bank","staking","gov","upgrade","ibc","transfer","pyramid","chain"].map(k=>[k,"1"])),studio_flags:{coach:true,research:true,inbox:true,visual:false}};
v.sdk_module_versions.runtime="0";v.sdk_module_versions.bank="18446744073709551615";
assert.equal(inspect(v).rows.length,10);
assert.equal(inspect(v).flags.filter(x=>x[1]).length,3);
for(const bad of [{...v,production_authorized:true},{...v,observed_height:"0"},{...v,sdk_module_versions:{...v.sdk_module_versions,bank:"18446744073709551616"}},{...v,sdk_module_versions:{bank:"1"}}])assert.throws(()=>inspect(bad));
console.log("module health review PASS");
