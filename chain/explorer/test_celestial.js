"use strict";
const assert=require("node:assert/strict"),fs=require("node:fs"),path=require("node:path"),s=require("./celestial.js"),root=path.join(__dirname,"../x/pyramid/celestial");
const cat=s.catalogue(JSON.parse(fs.readFileSync(path.join(root,"testdata/bright_stars_v1.json"),"utf8")));
const expected={"hip:102098":["61684","324409166"],"hip:11767":["22","87976"],"hip:91262":["80813","425525757"],"hip:97649":["202795","1067807696"]};
for(const x of cat.stars){assert.equal(s.project("1000000",x.ra_mas,x.dec_mas).slot,expected[x.id][0]);assert.equal(s.project("5256000000",x.ra_mas,x.dec_mas).slot,expected[x.id][1]);}
assert.equal(s.extent("1002000").rows,1000n);assert.equal(s.extent("1002001").rows,1001n);assert.equal(s.extent("18446744073709551615").rows,4294967295n);
assert.equal(s.project("1000000","1295999999","324000000").slot,"1");assert.throws(()=>s.extent("18446744073709551616"));assert.throws(()=>s.project("1000000","1296000000","0"));
assert.equal(s.regions(fs.readFileSync(path.join(root,"data/constellation_names.dat"),"utf8")).length,88);console.log("PASS celestial growth, exact integer addressing, regions and input bounds");

const wire=require("./platonic-view.js");
const mesh=wire.validate(JSON.parse(fs.readFileSync(path.join(root,"../geometry/testdata/platonic_wireframes_v1.json"),"utf8")));
for(const m of mesh.meshes){
  const a=wire.project(m,0,0),b=wire.project(m,73,28);
  assert.notDeepEqual(a,b);
  for(let i=0;i<a.length;i++)assert.ok(Math.abs(Math.hypot(...a[i])-Math.hypot(...b[i]))<1e-10);
}
const bad=JSON.parse(JSON.stringify(mesh));bad.meshes[0].edges[0]=[0,0];assert.throws(()=>wire.validate(bad));
console.log("PASS exact wireframe validation and independent display rotation");
