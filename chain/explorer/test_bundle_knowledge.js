"use strict";
const assert=require("node:assert/strict"),{webcrypto,createHash}=require("node:crypto"),{verify,verifyFile}=require("./bundle-knowledge.js");
const h=b=>createHash("sha256").update(b).digest("hex"),can=x=>JSON.stringify(Object.fromEntries(Object.entries(x).sort(([a],[b])=>a<b?-1:a>b?1:0)));
(async()=>{
 const src=Buffer.from("# α\r\nreturn 1\r\n"),f={bytes:src.length,name:"a.py",sha256:h(src)},leaf=h(Buffer.concat([Buffer.of(0),Buffer.from(can(f))]));
 const m={algorithm:"sha256-ordered-v1",count:1,publication:"1".repeat(64),root:leaf,schema:"inpinity.code-merkle.study.v1"};
 const c={count:1,fork:"",listing:"example",manifest_pin:h(can(m)),previous:"",publication:m.publication,publisher:"alice",revision:1,root:leaf,schema:"inpinity.public-bundle-anchor.candidate.v1"},p=h(can(c));
 const r={candidate:c,candidate_pin:p,manifest_json:can(m),stored_on_chain:false,registration_authorized:false,chain_anchor_verified:false},w={file:f,index:0,manifest_pin:c.manifest_pin,siblings:[]};
 assert.deepEqual((await verify(webcrypto.subtle,r,p)).candidate,c);assert.deepEqual(await verifyFile(webcrypto.subtle,r,p,w,src),f);
 for(const bad of [{...r,stored_on_chain:true},{...r,candidate:{...c,revision:2}},{...r,private_source:"secret"},{...r,manifest_json:can({...m,root:"2".repeat(64)})}])await assert.rejects(verify(webcrypto.subtle,bad,p));
 await assert.rejects(verify(webcrypto.subtle,r,"3".repeat(64)));await assert.rejects(verifyFile(webcrypto.subtle,r,p,w,Buffer.from("tamper")));await assert.rejects(verifyFile(webcrypto.subtle,r,p,{...w,siblings:[leaf]},src));
 console.log("PASS public anchor report, exact UTF-8/CRLF source and tamper rejection");
})().catch(e=>{console.error(e);process.exitCode=1;});
