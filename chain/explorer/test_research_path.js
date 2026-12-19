const assert=require("node:assert/strict");
const {decode,link,annotate,letterGroups,wordChoices}=require("../../explorer/modules/research-path.js");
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
const halo={word:"Halo",encoding:{digits:"811215",values:[8,1,12,15],sum:36}};
const groups=letterGroups(halo,"811215");
assert.deepEqual(groups,[{letter:"H",value:8},{letter:"A",value:1},{letter:"L",value:12},{letter:"O",value:15}]);
assert.deepEqual(annotate("811215",groups).map(p=>[p.letter,p.part,p.length]),
  [["H",1,1],["A",1,1],["L",1,2],["L",2,2],["O",1,2],["O",2,2]]);
assert.equal(letterGroups(halo,"36"),null);
assert.equal(annotate("811215",[{letter:"<",value:8}]),null);
const g={word:"Ἰησοῦς",encoding:{digits:"10820070400200",letters:["Ι","Η","Σ","Ο","Υ","Σ"],values:[10,8,200,70,400,200]}};
assert.equal(annotate(g.encoding.digits,letterGroups(g,g.encoding.digits)).length,14);
assert.equal(letterGroups(g,"888"),null);
assert.equal(wordChoices("811215",[halo,halo,{...halo,word:"HalO"}]).length,2);
const sampleHalo={slots:[75,92,111,132,155,180],sources:["pi","phi","pi","phi","pi","pi"],target:"811215"};
const fakeAt=(s,r,p)=>{const i=sampleHalo.slots.indexOf((r-1)**2+p);return (sampleHalo.sources[i]===s?sampleHalo.target[i]:"9");};
const haloURL=new URL(link(sampleHalo,111,groups),"http://localhost/explorer/");
const decoded=decode(haloURL.search,14,fakeAt);
assert.deepEqual(decoded.points.map(p=>[p.slot,p.letter.letter,p.letter.part]),[[75,"H",1],[92,"A",1],[111,"L",1],[132,"L",2],[155,"O",1],[180,"O",2]]);
assert.equal(decode(new URL(link(sampleHalo),"http://localhost").search,14,fakeAt).groups,null);
haloURL.searchParams.set("letters",JSON.stringify([{letter:"X",value:1}]));
assert.throws(()=>decode(haloURL.search,14,fakeAt));
console.log("RESEARCH PATH & LETTER GROUPS: PASS");
