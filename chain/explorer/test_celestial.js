"use strict";
const assert=require("node:assert/strict"),fs=require("node:fs"),path=require("node:path"),s=require("./celestial.js"),root=path.join(__dirname,"../x/pyramid/celestial");
const cat=s.catalogue(JSON.parse(fs.readFileSync(path.join(root,"testdata/bright_stars_v1.json"),"utf8")));
const expected={"hip:102098":["61684","324409166"],"hip:11767":["22","87976"],"hip:91262":["80813","425525757"],"hip:97649":["202795","1067807696"]};
for(const x of cat.stars){assert.equal(s.project("1000000",x.ra_mas,x.dec_mas).slot,expected[x.id][0]);assert.equal(s.project("5256000000",x.ra_mas,x.dec_mas).slot,expected[x.id][1]);}
assert.equal(s.extent("1002000").rows,1000n);assert.equal(s.extent("1002001").rows,1001n);assert.equal(s.extent("18446744073709551615").rows,4294967295n);
assert.equal(s.project("1000000","1295999999","324000000").slot,"1");assert.throws(()=>s.extent("18446744073709551616"));assert.throws(()=>s.project("1000000","1296000000","0"));
assert.equal(s.regions(fs.readFileSync(path.join(root,"data/constellation_names.dat"),"utf8")).length,88);console.log("PASS celestial growth, exact integer addressing, regions and input bounds");

const observation={schema:"inpinity.explorer.native-local.v1",network:"inpinity-local-"+"a".repeat(24),
  genesis_sha256:"b".repeat(64),app_hash:"c".repeat(64),height:2,ordinal:1,
  production_authorized:false,independently_verified:true,geometry_status:"genesis_reference"};
assert.equal(s.nativeExtent(observation).view_slots,"1000000");
const growth={...observation,height:1002002,ordinal:1002001,geometry_status:"extension_unverified"};
assert.equal(s.nativeExtent(growth).complete_rows,"1001");
assert.equal(s.nativeExtent({...growth,height:1002001,ordinal:1002000}).complete_rows,"1000");
assert.throws(()=>s.nativeExtent({...growth,ordinal:2}));
assert.throws(()=>s.nativeExtent({...growth,geometry_status:"genesis_reference"}));
assert.throws(()=>s.nativeExtent({...growth,production_authorized:true}));
const star=cat.stars[0],same=s.compareExtents("1000000","1002000",star),next=s.compareExtents("1002000","1002001",star);
assert.equal(same.ring_changed,false);assert.equal(same.before_slot,same.after_slot);
assert.equal(next.ring_changed,true);assert.equal(next.after_rows,"1001");
assert.throws(()=>s.compareExtents("1002001","1000000",star));
console.log("PASS native candidate frontier, complete ring boundary and historical geometry comparison");

const wire=require("./platonic-view.js");
const mesh=wire.validate(JSON.parse(fs.readFileSync(path.join(root,"../geometry/testdata/platonic_wireframes_v1.json"),"utf8")));
for(const m of mesh.meshes){
  const a=wire.project(m,0,0),b=wire.project(m,73,28);
  assert.notDeepEqual(a,b);
  for(let i=0;i<a.length;i++)assert.ok(Math.abs(Math.hypot(...a[i])-Math.hypot(...b[i]))<1e-10);
}
const bad=JSON.parse(JSON.stringify(mesh));bad.meshes[0].edges[0]=[0,0];assert.throws(()=>wire.validate(bad));
console.log("PASS exact wireframe validation and independent display rotation");

const temporal=require("./temporal-view.js"),subtle=require("node:crypto").webcrypto.subtle;
(async()=>{
  const {meta,table,pin}=await temporal.demo(subtle);
  const a=await temporal.verify(meta,table,pin,subtle);
  assert.equal(a.frames.length,3);assert.equal(a.frames[1].time,"86400");
  assert.equal(a.manifest.evidence,"synthetic-test");assert.equal(a.frames[0].samples.length,7);
  assert.notEqual(a.frames[0].samples[0].ra_mas,a.frames[1].samples[0].ra_mas);
  await assert.rejects(temporal.verify(meta,table,"0".repeat(64),subtle));
  const bad=table.slice();bad[bad.length-2]^=1;
  await assert.rejects(temporal.verify(meta,bad,pin,subtle));
  for(const changed of [
    new TextDecoder().decode(table).replace("naif:199","naif:10"),
    new TextDecoder().decode(table).replace("0,naif:199","1,naif:199"),
    new TextDecoder().decode(table).replace("120000000","1296000000"),
    new TextDecoder().decode(table).slice(0,-1),
    new TextDecoder().decode(table).replace("0,naif:10","00,naif:10")
  ]){
    const t=new TextEncoder().encode(changed),m={...a.manifest,bytes:String(t.length),sha256:await temporal.sha(t,subtle)};
    const b=new TextEncoder().encode(temporal.canonical(m));
    await assert.rejects(temporal.verify(b,t,await temporal.manifestPin(b,subtle),subtle));
  }
  const bom=b=>Uint8Array.from([239,187,191,...b]);
  const bomMeta=bom(meta);
  await assert.rejects(temporal.verify(bomMeta,table,await temporal.manifestPin(bomMeta,subtle),subtle));
  const bomTable=bom(table),m={...a.manifest,bytes:String(bomTable.length),sha256:await temporal.sha(bomTable,subtle)};
  const bm=new TextEncoder().encode(temporal.canonical(m));
  await assert.rejects(temporal.verify(bm,bomTable,await temporal.manifestPin(bm,subtle),subtle));
  console.log("PASS exact-time archive pins, seven-body frames and corruption rejection");
})().catch(e=>{console.error(e);process.exitCode=1;});

const hex="a".repeat(64),rootHash="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356";
const limits={onchain_registered:false,economic_rights:false,learning_mutated:false,production_authorized:false};
const canonical={schema:"inpinity.canonical-range-context.v1",evidence:"local-mathematical-recomputation",...limits,
 review:{report_sha256:hex,body:{schema:"inpinity.canonical-prefix-review.v1",genesis_root:rootHash,cursor_sha256:hex,
 manifest_head:hex,pi_prefix_sha256:hex,phi_prefix_sha256:hex,last_verified_slot:"1004004",complete_rows:"1002",
 mathematical_interval_verified:true,separate_implementation_agreement:true,external_source_authenticated:false,...limits}}};
assert.equal(s.canonicalExtent(canonical).rows,"1002");
assert.throws(()=>s.canonicalExtent({...canonical,onchain_registered:true}));
assert.throws(()=>s.canonicalExtent({...canonical,review:{...canonical.review,body:{...canonical.review.body,last_verified_slot:"1004003"}}}));
console.log("PASS canonical local frontier remains distinct from native consensus");
