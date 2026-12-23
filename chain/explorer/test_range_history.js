"use strict";
const assert=require("node:assert/strict"),h=require("./range-history.js");
const hex="a".repeat(64),v={Schema:"inpinity.native-range-history.review.v1",Chain:"inpinity-native-release-review",GenesisSHA256:hex,AppHash:hex,BootstrapPin:hex,Height:3,MembershipsVerified:true,AppHashAuthenticatedByVerifier:false,ProductionAuthorized:false,EconomicRights:false,
Epochs:[{Pin:hex,ActivatedAt:2,Authority:{Chain:"inpinity-native-release-review",GenesisSHA256:hex,Epoch:1,Threshold:2,Keys:[hex,"b".repeat(64)]}}],
Slots:[{Slot:1000001,CandidateHeight:1000002,Score:195,ManifestPin:hex,AdmissionHeight:3,QualifiesByScore:true,EconomicRights:false,ProductionAuthorized:false,Status:"future_candidate_no_entitlement"}]};
assert.equal(h.inspect(v),v);
assert.throws(()=>h.inspect({...v,AppHashAuthenticatedByVerifier:true}));
assert.throws(()=>h.inspect({...v,Slots:[{...v.Slots[0],EconomicRights:true}]}));
assert.throws(()=>h.inspect({...v,Epochs:[{...v.Epochs[0],ActivatedAt:4}]}));
console.log("PASS range history scope and navigation inventory");
