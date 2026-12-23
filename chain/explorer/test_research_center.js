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

const queue={report_sha256:x,body:{schema:"inpinity.research-queue.v1",inventory_sha256:x,all_journals_recomputed:true,priority_policy:"more-dependent-questions-then-smaller-prime-limit-then-task-pin-v1",automatic_task_execution:false,automatic_learning:false,economic_rights:false,production_authorized:false,
findings:[{question_sha256:x,head:x,verdict:"inconclusive",state:"proposal-ready",revisions:[{sequence:1,revision_sha256:x,cycle:{cycle_sha256:x,body:{schema:"inpinity.mathematical-research-cycle.v1",question_sha256:x,selection_sha256:x,automatic_task_execution:false,automatic_learning:false,economic_rights:false,production_authorized:false,model_weights_mutated:false,next_task_sha256:x,next_task_proposal:{kind:"prime-list-v1",parameters:{limit:3}},hypothesis_review:{report_sha256:x,body:{schema:"inpinity.mathematical-hypothesis.review.v1",verdict:"inconclusive"}}}}}]}],
tasks:[{priority:1,task_sha256:x,task:{kind:"prime-list-v1",parameters:{limit:3}},questions:[x],estimated_limit:3}]}};
assert.equal(c.inspectQueue(queue),queue.body);
assert.throws(()=>c.inspectQueue({...queue,body:{...queue.body,tasks:[]}}));
assert.throws(()=>c.inspectQueue({...queue,body:{...queue.body,automatic_task_execution:true}}));

const gb={schema:"inpinity.mathematical-graph.v1",production_authorized:false};
const geometry=["pyramid-row-v1","flower-distance-v1","celestial-triangle-v1"].map(kind=>({report_sha256:x,body:{schema:"inpinity.mathematical-geometry-review.v1",kind,graph_sha256:x,physical_inference:false,production_authorized:false,request_sha256:x,source:{catalog_sha256:x,celestial_report_sha256:x}}}));
const dashboard={report_sha256:x,body:{schema:"inpinity.unified-research-dashboard.v1",genesis_root:root,request_inventory_sha256:x,all_components_recomputed:true,cross_store_atomic_capture:false,physical_inference:false,automatic_learning:false,economic_rights:false,production_authorized:false,
graph:{graph_sha256:x,body:gb},geometry,genome:{companion_sha256:x,body:{schema:"inpinity.mathematical-genome-companion.v1",graph_sha256:x,production_authorized:false,base_replayed:true}},
control_census:{report_sha256:x,body:{schema:"inpinity.pattern-control-census.v1",graph_sha256:x,request_sha256:x,catalog_sha256:x,celestial_report_sha256:x,p_value_computed:false,independent_controls:false,physical_inference:false,production_authorized:false}}}};
assert.equal(c.inspectDashboard(dashboard),dashboard.body);
assert.throws(()=>c.inspectDashboard({...dashboard,body:{...dashboard.body,physical_inference:true}}));
assert.throws(()=>c.inspectDashboard({...dashboard,body:{...dashboard.body,geometry:geometry.slice(0,2)}}));
