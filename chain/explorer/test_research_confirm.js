const assert=require("node:assert/strict");
const {spawnSync}=require("node:child_process");
const {command}=require("../../explorer/modules/research-confirm.js");
const data={question_id:"a".repeat(64),answer_id:"b".repeat(64),review_id:"c".repeat(64),
  language:"de",word:"Japan",sentence:"Japan ist ein Land."};
const refs={question_id:data.question_id,answer_sha256:data.answer_id,review_sha256:data.review_id};
const flags={local_only:true,requires_explicit_confirmation:true,learning_mutated:false,
  consensus_mutated:false,real_payment:false,reward_reserved:false,source_verified:false};
const lesson={...refs,...flags,kind:"inpinity-pyramid-word-lesson-preview",
  status:"ready_for_explicit_operator_confirmation",preview_sha256:"d".repeat(64),
  lesson_head:"e".repeat(64),candidate:{payload:{sentence:data.sentence}}};
const reward={refs,...flags,kind:"inpinity-pyramid-word-reward-preview",
  status:"ready_for_explicit_simulation_confirmation",preview_sha256:"f".repeat(64),
  mode:"SIMULATED INPI",redeemable:false,independent_review_verified:false,amount:1};
// Parse shell tokens only; do not execute the generated command.
function tokens(s){
  assert.equal(typeof s,"string");
  const p=spawnSync("/bin/sh",["-c","set -- "+s+"; printf '%s\\0' \"$@\""],{encoding:"utf8"});
  assert.equal(p.status,0,p.stderr);
  return p.stdout.split("\0").slice(0,-1);
}
const common=Object.entries(data).map(([k,v])=>"--"+k.replace(/_/g,"-")+"="+v);
assert.deepEqual(tokens(command("lesson",data,lesson)),["python3","-B","chain/ai-engine/ai_core.py",
  "--expected="+lesson.lesson_head,"pyramid-word-lesson","apply",...common,
  "--preview-id="+lesson.preview_sha256,"--confirm"]);
assert.deepEqual(tokens(command("simulation",data,reward)),["python3","-B","chain/ai-engine/ai_core.py",
  "pyramid-word-reward","record",...common,"--preview-id="+reward.preview_sha256,"--confirm"]);
const special={...data,sentence:"Japan: '$(printf INJECTION)' ; \`printf X\` $HOME \\ \""};
const specialLesson={...lesson,candidate:{payload:{sentence:special.sentence}}};
assert.ok(tokens(command("lesson",special,specialLesson)).includes("--sentence="+special.sentence));
const pair={...data,related:"Japans",related_language:"de"};
assert.ok(tokens(command("lesson",pair,lesson)).includes("--related=Japans"));
for(const bad of [{...data,home:"/tmp"},{...data,related:"Japans"},{...data,word:"x\nz"},
  {...data,question_id:"bad"},{...data,sentence:"other"},{...data,language:"xx"}])
  assert.equal(command("lesson",bad,lesson),null);
for(const status of ["already_recorded","blocked_existing_context_or_conflict"])
  assert.equal(command("lesson",data,{...lesson,status}),null);
for(const status of ["already_recorded","blocked_duplicate_contribution","blocked_budget","blocked_daily_limit","blocked_clock"])
  assert.equal(command("simulation",data,{...reward,status}),null);
assert.equal(command("lesson",data,{...lesson,lesson_head:"bad"}),null);
assert.equal(command("lesson",data,{...lesson,preview_sha256:"bad"}),null);
assert.equal(command("lesson",data,{...lesson,review_sha256:"0".repeat(64)}),null);
assert.equal(command("simulation",data,{...reward,real_payment:true}),null);
assert.equal(command("simulation",data,{...reward,redeemable:true}),null);
assert.equal(command("simulation",data,{...reward,amount:2}),null);
console.log("RESEARCH CONFIRM COMMANDS: PASS");
