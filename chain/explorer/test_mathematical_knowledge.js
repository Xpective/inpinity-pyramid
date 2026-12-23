"use strict";
const a=require("node:assert/strict"),m=require("./mathematical-knowledge.js"),x="a".repeat(64),y="b".repeat(64);
const b={schema:"inpinity.mathematical-graph.v1",genesis_root:"ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356",selection_sha256:x,all_selected_certificates_recomputed:true,inferred_unverified_relations:false,model_weights_mutated:false,economic_rights:false,production_authorized:false,
certificates:[{task_sha256:x,authority_sha256:x,certificate_sha256:x,result_sha256:x}],nodes:[{id:x,task_sha256:x,kind:"fibonacci-v1",value:{}},{id:y,task_sha256:x,kind:"strict-interval",value:{}}],edges:[{from:x,to:y,relation:"bounds-phi-by-consecutive-ratios"}]};
a.equal(m.inspect({body:b,graph_sha256:x}),b);a.equal(m.connected(b,y).length,1);a.throws(()=>m.inspect({body:{...b,edges:[{...b.edges[0],to:"c".repeat(64)}]},graph_sha256:x}));a.throws(()=>m.inspect({body:{...b,economic_rights:true},graph_sha256:x}));a.equal(m.canonical({b:2,a:[false,"x"]}),'{"a":[false,"x"],"b":2}');

const report={report_sha256:x,body:{schema:"inpinity.mathematical-hypothesis.review.v1",graph_sha256:x,request_sha256:x,
 request:{kind:"fibonacci-divisible-v1",fibonacci_task:x,divisor:5},verdict:"refuted",witness:{remainder:"4"},evidence_nodes:[x],
 bounded_question_only:true,automatic_learning:false,economic_rights:false,production_authorized:false}};
a.equal(m.inspectHypothesis(report,b,x),report.body);
a.throws(()=>m.inspectHypothesis(report,b,y));
a.throws(()=>m.inspectHypothesis({...report,body:{...report.body,evidence_nodes:["c".repeat(64)]}},b,x));
a.throws(()=>m.inspectHypothesis({...report,body:{...report.body,automatic_learning:true}},b,x));
