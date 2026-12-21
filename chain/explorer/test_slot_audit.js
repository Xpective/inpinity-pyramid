const assert = require("node:assert/strict");
const audit = require("../../explorer/modules/slot-audit.js");
const fs = require("node:fs");
(async () => {
  for (const [row,position] of [[1,1],[2,3],[1000,1999]]) {
    const link = audit.link(row,position);
    assert.deepEqual(audit.parse(link), {row,position});
    for (const invalid of [link+"/", link.replace(audit.root,"0".repeat(64)),
        link.replace(audit.network,"wrong")]) assert.throws(()=>audit.parse(invalid));
  }
  assert.throws(()=>audit.link(1000,2000));
  const index = {network:audit.network, height:"12", app_hash:"a".repeat(64)};
  audit.compare(index,index);
  for (const change of [{network:"wrong"}, {height:"13"}, {app_hash:"b".repeat(64)}])
    assert.throws(()=>audit.compare(index,{...index,...change}));
  if (process.argv[2]) {
    const pages = JSON.parse(fs.readFileSync(process.argv[2],"utf8"));
    const raw = fs.readFileSync("artifacts/genesis/manifest.json","utf8");
    for (const page of pages) {
      const v = page.items[0];
      const selected = {...v,pi:String(v.pi),phi:String(v.phi)};
      const verify = p => audit.verify(p,selected,raw);
      const bundle = await verify(page);
      await verify(JSON.parse(JSON.stringify(bundle)));
      for (const change of [{manifest:raw+" "},{root:"0".repeat(64)},{version:2},
          {items:[{...v,pi:(v.pi+1)%10}]},{items:[{...v,siblings:v.siblings.slice(1)}]},
          {items:[{...v,siblings:[...v.siblings].reverse()}]}])
        await assert.rejects(verify({...page,...change}));
    }
    assert.equal(pages.length,3);
  }
  console.log("PASS slot audit", process.argv[2] ? "with Genesis paths" : "links and index");
})().catch(error=>{console.error(error);process.exitCode=1;});
