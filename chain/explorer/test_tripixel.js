'use strict';
const assert=require('node:assert/strict');
const t=require('../../explorer/modules/tripixel.js');
const {createHash}=require('node:crypto');
const hash=bytes=>createHash('sha256').update(bytes).digest();

async function test(){
  const formats=[
    [Buffer.from('89504e470d0a1a0a','hex'),'PNG/APNG'],
    [Buffer.from('ffd8ff','hex'),'JPEG'],
    [Buffer.from('RIFF0000WEBPVP8X'),'WebP'],
    [Buffer.from('GIF89a'),'GIF'],[Buffer.from('BM'),'BMP'],
    [Buffer.of(0,0,1,0),'ICO'],[Buffer.of(73,73,42,0),'TIFF'],
    [Buffer.from('000000146674797061766966000000006d696631','hex'),'AVIF'],
    [Buffer.from('000000146674797068656963000000006d696631','hex'),'HEIC'],
    [Buffer.of(255,10),'JPEG XL'],[Buffer.from('TRP1'),'TRP1']
  ];
  for(const [bytes,name] of formats)assert.equal(t.imageFormat(bytes).name,name);
  for(const bytes of [Buffer.from('<svg/>'),Buffer.from('RIFF0000WAVE'),Buffer.from(''),Buffer.from('00000014667479706d703432000000006d703432','hex')])
    assert.equal(t.imageFormat(bytes),null);
  const raster=new Uint8ClampedArray(256*4);
  for(let i=0;i<256;i++)raster.set([i,255-i,(i*17)%256,i],4*i);
  const a=t.encode(raster,16,16);
  assert.deepEqual(t.decode(a),raster);
  assert.equal(t.compare(raster,t.decode(a)).errors,0);
  assert.deepEqual([...a.data.slice(0,7)],[1,255,255,0,1,255,0]);
  assert.deepEqual(t.relief(raster,16,16,0),raster);
  assert.notDeepEqual(t.relief(raster,16,16,100),raster);
  assert.throws(()=>t.encode(raster,8192,8192));
  assert.throws(()=>t.decode({...a,data:new Uint8Array(a.data.length)}));
  const b=new Uint8Array(await (await t.pack(a)).arrayBuffer());
  assert.deepEqual((await t.unpack(b)).rgba,raster);
  for(const idx of [0,4,8,12,44,b.length-1]){
    const bad=b.slice();
    bad[idx]^=1;
    await assert.rejects(t.unpack(bad));
  }
  await assert.rejects(t.unpack(b.slice(0,-1)));
  const big=t.encode(new Uint8ClampedArray(257*129*4),257,129);
  const packed=Buffer.from(await (await t.pack(big)).arrayBuffer());
  const leaves=[0,1,2].map(i=>hash(Buffer.concat([
    Buffer.of(0),packed.subarray(0,12),Buffer.of(i,0,0,0),
    packed.subarray(44+i*16384*7,44+(i+1)*16384*7)])));
  const pair=(x,y)=>hash(Buffer.concat([Buffer.of(1),x,y]));
  assert.deepEqual(packed.subarray(12,44),pair(pair(leaves[0],leaves[1]),pair(leaves[2],leaves[2])));
  const red=t.features([255,0,0,255],1,1);
  const examples=[{word:'Rot',language:'de',vector:red}];
  assert.equal(t.classify(red,examples).best.distance,0);
  assert.equal(t.classify(t.features([240,1,5,255],1,1),examples).state,'similar');
  assert.equal(t.classify(t.features([0,255,0,255],1,1),examples).state,'unknown');
  assert.equal(t.classify(t.features([0,0,0,0],1,1),examples).state,'transparent');
  assert.equal(t.classify(red,[...examples,{word:'Apfel',language:'de',vector:red}]).state,'ambiguous');
  console.log('TRP1 · Raster, Höhen, Transparenz, Relief, Merkle-Baum, Bildvergleich und Formaterkennung bestanden');
}
test().catch(error=>{console.error(error);process.exitCode=1;});
