"use strict";
const assert=require("node:assert/strict"),{webcrypto,createHash}=require("node:crypto"),{verify,canonical}=require("./knowledge-legacy.js");
const wrap=body=>({body,report_sha256:createHash("sha256").update(canonical(body)).digest("hex")});
(async()=>{
 const b={schema:"inpinity.public-knowledge-legacy.study.v1",visibility:"public",as_of:Date.UTC(2034,1,28,12)/1000,items:[{publication:"a".repeat(64),root:"b".repeat(64),publisher:"alice",title:"Älteres Wissen ∞",first_published:Date.UTC(2024,1,29,12)/1000,expires_at:Date.UTC(2034,1,28,12)/1000,reward_bps:0}],chain_anchor_verified:false,payment_authorized:false};
 const r=wrap(b);assert.deepEqual(await verify(webcrypto.subtle,r,r.report_sha256),b);assert.ok(canonical(b).includes("\\u00c4"));
 for(const x of [{...b,visibility:"unique"},{...b,as_of:b.as_of-1},{...b,items:b.items.concat(b.items)},{...b,items:[{...b.items[0],reward_bps:1}]},{...b,items:[{...b.items[0],expires_at:b.as_of-1}]}]){const t=wrap(x);await assert.rejects(verify(webcrypto.subtle,t,t.report_sha256));}
 await assert.rejects(verify(webcrypto.subtle,r,"c".repeat(64)));console.log("PASS public legacy integrity, calendar boundary and private/replay/tamper rejection");
})().catch(e=>{console.error(e);process.exitCode=1;});
