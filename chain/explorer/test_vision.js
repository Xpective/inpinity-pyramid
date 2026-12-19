'use strict';
const assert=require('node:assert/strict');
const vision=require('../../explorer/modules/vision.js');
const tri=require('../../explorer/modules/tripixel.js');
function draw(kind,cx,cy,r,color=190,rotate=false,opaque=true){
  const d=new Uint8ClampedArray(128*128*4);
  for(let j=0;j<128;j++)for(let i=0;i<128;i++){
    const x=rotate?j-cy:i-cx,y=rotate?cx-i:j-cy;
    const box=Math.max(Math.abs(x),Math.abs(y))<=r;
    const inside=kind==='Kreis'?Math.hypot(x,y)<=r:
      kind==='Dreieck'?box&&Math.abs(x)*2<=r+y:kind==='Quadrat'?box:
      kind==='Ring'?Math.hypot(x,y)<=r&&Math.hypot(x,y)>=r/2:
      kind==='Paar'?Math.min(Math.hypot(x-28,y),Math.hypot(x+28,y))<r:false;
    d.set(inside?[color,20,45,255]:[250,250,250,opaque?255:0],4*(j*128+i));
  }
  return d;
}
const analyze=d=>vision.analyze(d,128,128);
const labels=['Kreis','Quadrat','Dreieck'];
const training=labels.map((word,id)=>{
  const d=draw(word,64,64,30);
  const a=analyze(d);
  assert.equal(a.shape.best.word,word);
  return {id,language:'de',word,mask:a.mask,vector:tri.features(d,128,128)};
});
let total=0,colors=0;
const held=[],unique=new Set();
let colorWrong=0,colorAbstained=0;
for(const word of labels)for(const [x,y,r] of [[34,54,22],[72,70,44],[83,73,34]])
  for(const rotated of [false,true])for(const shade of [60,190]){
    const pixels=draw(word,rotated?x-6:x,y,r,shade,rotated,shade===190);
    unique.add(require('node:crypto').createHash('sha256').update(pixels).digest('hex'));
    const a=analyze(pixels);
    assert.equal(a.state,'ok');
    assert.equal(a.shape.best?.word,word);
    const found=vision.match(a.mask,training);
    assert.equal(found.state,'similar',word+' '+r);
    assert.equal(found.best.word,word);
    const old=tri.classify(tri.features(pixels,128,128),training);
    if(old.state!=='similar')colorAbstained++;
    else if(old.best.word===word)colors++;
    else colorWrong++;
    assert.equal(vision.reconstruct(a.mask,5).mask,a.mask);
    held.push({word,language:'de',id:'case'+total,mask:a.mask});
    total++;
  }
assert.equal(vision.evaluate(training).abstained,3);
assert.equal(vision.evaluate([...training,...held]).correct,total+3);
assert.equal(vision.match(training[0].mask,[...training,{...training[0],word:'Ball'}]).state,'ambiguous');
assert.equal(analyze(draw('Paar',64,64,15)).state,'multiple');
assert.equal(analyze(draw('Kreis',0,64,28)).state,'border');
assert.equal(analyze(draw('Kreis',64,64,2)).state,'small');
assert.equal(analyze(draw('leer',64,64,0)).state,'flat');
assert.equal(vision.match(analyze(draw('Ring',64,64,28)).mask,training).state,'unknown');
assert.throws(()=>vision.reconstruct('1',3));
assert.throws(()=>vision.reconstruct(training[0].mask,6));
assert.equal(unique.size,total);
const ring=analyze(draw('Ring',64,64,28));
const ring2=analyze(draw('Ring',41,75,31,100));
assert.equal(ring.shape.state,'unknown');
assert.equal(vision.match(ring2.mask,[{mask:ring.mask,word:'Reifen',language:'de'}]).best.word,'Reifen');
assert.equal(vision.match(ring2.mask,[{mask:ring.mask,word:'Reifen',language:'de'}]).state,'similar');
console.log({total,correct:total,colorOnlyCorrect:colors,colorWrong,colorAbstained});
