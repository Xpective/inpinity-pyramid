const assert=require("node:assert/strict");
const {decode,link}=require("../../explorer/modules/research-path.js");
const pi="312456789",phi="161803398";
const at=(s,r,p)=>(s==="pi"?pi:phi)[(r-1)**2+p-1];
const sample={slots:[1,2,3],sources:["pi","phi","pi"],target:"362"};
const url=new URL(link(sample,2),"http://localhost/explorer/ai.html");
assert.equal(url.searchParams.get("slot"),"2");
const result=decode(url.search,3,at);
assert.equal(result.target,"362");
assert.deepEqual(result.points.map(p=>[p.slot,p.row,p.position,p.order]),[[1,1,1,1],[2,2,1,2],[3,2,2,3]]);
const reverse={slots:[3,2,1],sources:["pi","phi","pi"],target:"263"};
assert.deepEqual(decode(new URL(link(reverse),"http://localhost").search,3,at).points.map(p=>p.slot),[3,2,1]);
assert.equal(decode("?slot=2",3,at),null);
assert.equal(link({...sample,sources:["pi","x","phi"]}),null);
for(const query of ["?path=1,2,3&sources=p,f,p&digits=999","?path=1,1&sources=p,p&digits=33","?path=10&sources=p&digits=1","?path=1&sources=b&digits=3","?path=1&path=2&sources=p&digits=3","?path=01&sources=p&digits=3"]){
  assert.throws(()=>decode(query,3,at));
}
console.log("RESEARCH PATH: PASS");
