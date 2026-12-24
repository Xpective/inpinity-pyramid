import assert from 'node:assert/strict';
import { mkdtempSync, readFileSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { init, review, simulate, compare } from './index.mjs';
const dir = mkdtempSync(join(tmpdir(),'inpi-sdk-'));
try {
  for (const template of ['game-crafting','nft-marketplace','staking','dex-quote','dao-governance']) {
    const path = join(dir,template+'.json');
    init(template,path);
    const result = review(path);
    assert.equal(result.body.execution_authorized,false);
    assert.equal(simulate(path).vm_executed,false);
    const bundle=JSON.parse(readFileSync(path,'utf8'));
    bundle.manifest.components[0].version='fixture-v2';
    const updated=join(dir,template+'-v2.json');writeFileSync(updated,JSON.stringify(bundle));
    assert.equal(compare(path,updated).body.review_required,true);
    assert.equal(review(updated).body.product,result.body.product);
    assert.throws(()=>init(template,path));
    console.log('PASS '+template);
  }
} finally { rmSync(dir,{recursive:true,force:true}); }
