"use strict";
const assert=require("node:assert/strict"),c=require("./mainnet-readiness.js"),crypto=require("node:crypto");
const v=JSON.parse(require("node:fs").readFileSync(0,"utf8"));
assert.equal(c.canonical({"ä":"später — ∞ 🚀\x7f"}),'{"\\u00e4":"sp\\u00e4ter \\u2014 \\u221e \\ud83d\\ude80\\u007f"}');
const b=c.inspect(v);
assert.equal(crypto.createHash("sha256").update(c.canonical(b)).digest("hex"),v.report_sha256);
assert.equal(b.gate_count,94);
assert.throws(()=>c.inspect({...v,body:{...b,mainnet_authorized:true}}));
assert.throws(()=>c.inspect({...v,body:{...b,groups:b.groups.slice(1)}}));
const groups=structuredClone(b.groups);groups[0].gates[0].acceptance_verified=true;
assert.throws(()=>c.inspect({...v,body:{...b,groups}}));
assert.equal(b.review_priorities.queue.length,16);
assert.equal(b.review_priorities.queue.flatMap(q=>q.gate_ids).length,94);
const priority=structuredClone(b.review_priorities);priority.queue[0].gate_ids.pop();
assert.throws(()=>c.inspect({...v,body:{...b,review_priorities:priority}}));
priority.queue=b.review_priorities.queue;priority.automatic_activation=true;
assert.throws(()=>c.inspect({...v,body:{...b,review_priorities:priority}}));
const names=["repository-checks","go-ci","sc-reference"];
assert.deepEqual(b.ci.map(r=>r.name),names);
const green=structuredClone(b);
green.ci.forEach((r,i)=>{r.reported={name:r.name,head_sha:b.revision,id:i+1,status:"completed",conclusion:"success"};});
green.reported_successful_workflows=3;
green.reported_ci_blockers=[];
const inspect=body=>c.inspect({...v,body});
assert.equal(inspect(green).mainnet_authorized,false);
for(const reason of ["missing","queued","in_progress","failure","skipped","cancelled","timed_out","neutral","action_required","stale","startup_failure"]){
 const body=structuredClone(green),sc=body.ci[2];
 if(reason==="missing")sc.reported=null;
 else if(["queued","in_progress"].includes(reason))Object.assign(sc.reported,{status:reason,conclusion:null});
 else sc.reported.conclusion=reason;
 assert.throws(()=>inspect(body),/CI counts/);
 body.reported_successful_workflows=2;
 assert.throws(()=>inspect(body),/CI blockers/);
 body.reported_ci_blockers=["sc-reference:"+reason];
 assert.equal(inspect(body).production_authorized,false);
}
for(const alter of [
 x=>x.ci.pop(),x=>x.ci.reverse(),x=>x.ci[2].reported.id=1,
 x=>x.ci[2].reported.head_sha="z".repeat(40),x=>x.ci[2].reported.name="go-ci",
 x=>x.ci[2].source_authenticated=true,x=>x.ci[2].reported.status="queued",
 x=>delete x.reported_ci_blockers,x=>x.reported_ci_blockers.push("go-ci:failure")
]){
 const body=structuredClone(green);alter(body);assert.throws(()=>inspect(body));
}
console.log("PASS three workflow identities, unique runs and blocker parity");
console.log("PASS actual readiness report and fail-closed browser scope");
