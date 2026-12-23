"use strict";
const assert=require("node:assert/strict"),c=require("./research-center.js");
const x="a".repeat(64),root="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356";
const v={report_sha256:x,body:{schema:"inpinity.research-center.v1",history_head:x,checkpoints:2,archive_recomputed:true,history_externally_pinned:true,learning_mutated:false,economic_rights:false,production_authorized:false,
review:{schema:"inpinity.research-review.v1",genesis_root:root,plan_sha256:x,roster_sha256:x,assignment_sha256:x,target_digits:2000,total_intervals:2,reviewed_intervals:1,all_intervals_covered:false,signatures_verified:true,each_interval_recomputed:true,final_prefix_verified:false,human_identity_authenticated:false,proof_of_effort:false,learning_mutated:false,economic_rights:false,production_authorized:false,
contributions:[{index:0,range:[0,17],worker_public_key:x,part_sha256:x,contribution_sha256:x}],workers:[{worker_public_key:x,assigned_intervals:2,reviewed_intervals:1,reviewed_terms:17}]}}};
assert.equal(c.inspect(v),v.body);
assert.throws(()=>c.inspect({...v,body:{...v.body,economic_rights:true}}));
assert.throws(()=>c.inspect({...v,body:{...v.body,review:{...v.body.review,workers:[{...v.body.review.workers[0],reviewed_terms:18}]}}}));
assert.equal(c.canonical({b:2,a:[false,"x"]}),'{"a":[false,"x"],"b":2}');
console.log("PASS research center evidence scope and interval totals");
