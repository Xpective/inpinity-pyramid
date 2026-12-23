"use strict";
const assert=require("node:assert/strict"),f=require("./modules/control-center.js");
const hex="a".repeat(64),root="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356";
const native={schema:"inpinity.explorer.native-local.v1",network:"inpinity-local-"+"b".repeat(24),height:1002002,ordinal:1002001,
 genesis_sha256:hex,app_hash:hex,independently_verified:true,production_authorized:false};
const flags={onchain_registered:false,economic_rights:false,learning_mutated:false,production_authorized:false};
const canonical={schema:"inpinity.canonical-range-context.v1",evidence:"local-mathematical-recomputation",...flags,review:{report_sha256:hex,
 body:{schema:"inpinity.canonical-prefix-review.v1",genesis_root:root,manifest_head:hex,last_verified_slot:"1004004",complete_rows:"1002",
 mathematical_interval_verified:true,separate_implementation_agreement:true,external_source_authenticated:false,...flags}}};
assert.match(f.summarize(native,canonical).gap,/ahead by 2003 slots/);
assert.match(f.summarize({...native,height:1005002,ordinal:1005001},canonical).gap,/exceeds reviewed digits by 997/);
assert.match(f.summarize(null,canonical).native,/unavailable/);
assert.match(f.summarize(native,{...canonical,onchain_registered:true}).canonical,/unavailable/);
assert.match(f.summarize({...native,ordinal:3},canonical).native,/unavailable/);
assert.match(f.summarize(native,{...canonical,review:{...canonical.review,body:{...canonical.review.body,complete_rows:"1001"}}}).canonical,/unavailable/);
console.log("PASS independent native and mathematical frontier overview");
