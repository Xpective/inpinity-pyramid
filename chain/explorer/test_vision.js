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
      kind==='Rechteck'?box&&Math.abs(y)<=r/2:
      kind==='Ellipse'?Math.hypot(x,2*y)<=r:
      kind==='Raute'?Math.abs(x)+Math.abs(y)<=r:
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
assert.equal(ring.holes,1);
assert.equal(ring.shape.best.word,'Ring');
assert.equal(analyze(draw('Paar',64,64,15)).components,2);
for(const kind of ['Rechteck','Ellipse','Raute','Ring']){
  for(const rotated of [false,true]){
    const sample=analyze(draw(kind,50,59,32,220,rotated));
    assert.equal(sample.shape.best?.word,kind);
  }
}
assert.equal(vision.match(ring2.mask,[{mask:ring.mask,word:'Reifen',language:'de'}]).best.word,'Reifen');
assert.equal(vision.match(ring2.mask,[{mask:ring.mask,word:'Reifen',language:'de'}]).state,'similar');
// Exact digital geometry on deliberately simple masks.
const full=vision.geometry('1'.repeat(1024));
assert.equal(full.area,1024);assert.equal(full.perimeter,128);assert.equal(full.holes,0);
assert.deepEqual(full.centroid,[15.5,15.5]);assert.equal(full.aspect,1);
assert.equal(vision.geometry(ring.mask).holes,1);
assert.equal(vision.geometry(ring.mask).components,1);
const choices=vision.alternatives(training[0].mask,training,null);
assert.ok(choices.length<=3);assert.equal(choices[0].word,'Kreis');
assert.equal(new Set(choices.map(c=>c.language+':'+c.word)).size,choices.length);
assert.deepEqual(vision.alternatives(undefined,[],null),[]);
const languages=['de','he'];
const sample={...training[0],id:'a'.repeat(64),note:'Runde Scheibe'};
let saved=vision.saveExample([],sample,languages);
assert.equal(saved.rows.length,1);assert.equal(saved.rows[0].reviews,1);
assert.equal(vision.saveExample(saved.rows,sample,languages).changed,false);
const correction=vision.saveExample(saved.rows,{...sample,word:'Scheibe'},languages);
assert.equal(correction.rows.length,1);assert.equal(correction.rows[0].reviews,2);
assert.equal(correction.rows[0].note,'Runde Scheibe');
assert.equal(vision.match(sample.mask,correction.rows).best.word,'Scheibe');
const retrieved=vision.alternatives(sample.mask,correction.rows,null)[0];
assert.equal(retrieved.word,'Scheibe');assert.equal(retrieved.note,'Runde Scheibe');
assert.equal(retrieved.exampleId,sample.id);
assert.equal(retrieved.kind,'example');
const backup={schema:'inpinity-visual-examples-v1',examples:correction.rows};
assert.deepEqual(vision.mergeExamples([],JSON.parse(JSON.stringify(backup)),languages),correction.rows);
assert.throws(()=>vision.mergeExamples(saved.rows,backup,languages));
assert.throws(()=>vision.validateExamples([sample,sample],languages));
assert.throws(()=>vision.saveExample([], {...sample,note:'x'.repeat(241)},languages));
assert.equal(vision.validateExamples([{...sample,note:undefined}],languages)[0].reviews,1);
// Internal regions must remain visible even inside a dark card.
const card=new Uint8ClampedArray(128*128*4);
for(let y=0;y<128;y++)for(let x=0;x<128;x++){
  const color=x<8||x>=120||y<8||y>=120?[250,250,250,255]:
    (x-64)**2+(y-65)**2<24**2?[240,192,20,255]:
    y>=14&&y<28&&x>=45&&x<80?[25,180,40,255]:[30,30,30,255];
  card.set(color,4*(y*128+x));
}
const internal=vision.layers(card,128,128);
assert.ok(internal.regions.some(r=>r.label===3));
assert.ok(internal.regions.some(r=>r.label===4));
assert.ok(internal.edges>0);
const leaf=internal.regions.find(r=>r.label===4).geometry;
assert.equal(leaf.area,490);
assert.equal(leaf.perimeter,98);
assert.equal(leaf.hullArea,490);
assert.equal(leaf.coverage,1);
assert.equal(leaf.hull.length,4);
assert.equal(leaf.triangles.length,2);
assert.deepEqual(leaf.angles,[90,90,90,90]);
assert.deepEqual(leaf.centroid,[62.5,21]);
const concave=new Uint8ClampedArray(32*32*4);
for(let y=0;y<32;y++)for(let x=0;x<32;x++)
  concave.set(x>=4&&x<20&&y>=4&&y<20&&(x<8||y>=16)?[240,192,20,255]:[0,0,0,255],4*(y*32+x));
const lShape=vision.layers(concave,32,32).regions.find(r=>r.label===3).geometry;
assert.equal(lShape.area,112);
assert.ok(lShape.hullArea>lShape.area);
assert.ok(lShape.coverage<1);
assert.ok(lShape.triangles.length>2);
assert.equal(lShape.rasterMesh.area,112);
assert.equal(lShape.rasterMesh.triangleCount,4);
assert.equal(leaf.rasterMesh.triangleCount,2);
{
  const meshRing=new Uint8ClampedArray(32*32*4);
  for(let y=0;y<32;y++)for(let x=0;x<32;x++)
    meshRing.set(x>=4&&x<20&&y>=4&&y<20&&!(x>=8&&x<16&&y>=8&&y<16)?[240,192,20,255]:[0,0,0,255],4*(y*32+x));
  const rg=vision.layers(meshRing,32,32).regions.find(r=>r.label===3).geometry;
  assert.equal(rg.rasterMesh.area,192);
  assert.equal(rg.hullArea,256);
  const seenCells=new Set();
  for(const r of rg.rasterMesh.rectangles)for(let y=r.y;y<r.y+r.height;y++)for(let x=r.x;x<r.x+r.width;x++){
    assert.ok(!(x>=8&&x<16&&y>=8&&y<16));
    const k=y*32+x;assert.ok(!seenCells.has(k));seenCells.add(k);
    assert.equal(meshRing[4*k],240);
  }
  assert.equal(seenCells.size,192);
}
console.log('Exact sampled mesh: PASS (hole preserved)');
console.log('Polygon geometry: PASS (rectangle and concave control)');
const piece=vision.crop(card,128,128,{x:45,y:14,width:35,height:14});
assert.deepEqual([...piece.rgba.slice(0,4)],[25,180,40,255]);
assert.throws(()=>vision.crop(card,128,128,{x:127,y:0,width:2,height:1}));
const patterns=['10000/10000/10000/10000/10000/10000/11111',
  '11111/10000/10000/11110/10000/10000/11111',
  '10001/11011/10101/10101/10001/10001/10001',
  '01110/10001/10001/10001/10001/10001/01110',
  '10001/11001/10101/10011/10001/10001/10001',
  '01111/10000/10000/01110/00001/00001/11110'].map(s=>s.split('/'));
const tw=6*24+4,th=36,raster=new Uint8ClampedArray(tw*th*4);
for(let i=0;i<raster.length;i+=4)raster.set([10,10,10,255],i);
for(let i=0;i<6;i++)for(let y=0;y<7;y++)for(let x=0;x<5;x++)
  if(patterns[i][y][x]==='1')for(let dy=0;dy<4;dy++)for(let dx=0;dx<4;dx++)
    raster.set([250,250,250,255],4*((4+y*4+dy)*tw+2+i*24+x*4+dx));
const read=vision.readText(raster,tw,th,'light');
assert.equal(read.state,'candidate',JSON.stringify(read));assert.equal(read.text,'LEMONS');
const inverse=Uint8ClampedArray.from(raster,(v,i)=>i%4===3?v:255-v);
assert.equal(vision.readText(inverse,tw,th,'dark').text,'LEMONS');
assert.equal(vision.readText(new Uint8ClampedArray(128*128*4),128,128).state,'unknown');
const origin={parentRoot:'f'.repeat(64),x:45,y:14,width:35,height:14,parentWidth:128,parentHeight:128};
const regionSave=vision.saveExample([],{...sample,region:origin},languages);
assert.deepEqual(regionSave.rows[0].region,origin);
assert.deepEqual(vision.mergeExamples([],{schema:'inpinity-visual-examples-v1',examples:regionSave.rows},languages),regionSave.rows);
assert.throws(()=>vision.saveExample([],{...sample,region:{...origin,x:120}},languages));
const structure=vision.structure(card,128,128);
assert.equal(structure.signature.length,64);
assert.ok(structure.means.some(x=>x>0));
assert.ok(vision.structure(new Uint8ClampedArray(128*128*4),128,128).signature.every(x=>x===0));
const savedStructure=vision.saveExample([],{...sample,structure:structure.signature},languages);
assert.equal(vision.structureMatches(structure.signature,savedStructure.rows)[0].distance,0);
assert.throws(()=>vision.saveExample([],{...sample,structure:[1]},languages));
assert.deepEqual(vision.mergeExamples([],{schema:'inpinity-visual-examples-v1',examples:savedStructure.rows},languages),savedStructure.rows);
const detected=vision.textRegions(raster,tw,th);
assert.ok(detected.candidates.some(t=>t.text==='LEMONS'&&t.polarity==='light'),JSON.stringify(detected.candidates));
assert.ok(vision.textRegions(inverse,tw,th).candidates.some(t=>t.text==='LEMONS'&&t.polarity==='dark'));
assert.equal(vision.textRegions(new Uint8ClampedArray(128*128*4),128,128).candidates.length,0);
// Touching strokes: a one-pixel bridge across a narrow gap.
const joined=raster.slice();
for(let x=21;x<=26;x++)joined.set([250,250,250,255],4*(17*tw+x));
const joinedRead=vision.readText(joined,tw,th,'light');
assert.equal(joinedRead.characters.length,6,JSON.stringify(joinedRead));
const learnedGlyphs=vision.glyphTraining(read,'LEMONS');
const withGlyphs=vision.saveExample([],{...sample,word:'LEMONS',region:origin,glyphs:learnedGlyphs},languages);
const recalled=vision.readText(raster,tw,th,'light',withGlyphs.rows);
assert.equal(recalled.text,'LEMONS');
assert.ok(recalled.characters.every(c=>c.personal));
assert.throws(()=>vision.glyphTraining(read,'LEMON'));
assert.throws(()=>vision.saveExample([],{...sample,word:'ABC',glyphs:learnedGlyphs},languages));
const rootExample={...sample,id:origin.parentRoot,word:'Karte'};
const sibling={...sample,id:'b'.repeat(64),word:'Zitrone',region:{...origin,x:8}};
const unrelated={...sample,id:'c'.repeat(64),word:'Apfel'};
const graphRows=[rootExample,sibling,unrelated,...withGlyphs.rows];
const related=vision.relatedExamples(graphRows,sample.id,languages);
assert.deepEqual(related.map(r=>[r.word,r.relation]),[['Karte','recorded_parent'],['Zitrone','shared_parent_raster']]);
assert.equal(vision.relatedExamples(graphRows,rootExample.id,languages).length,2);
assert.deepEqual(vision.relatedExamples(graphRows,unrelated.id,languages),[]);
assert.equal(vision.relatedExamples(graphRows.filter(r=>r.id!==sibling.id),sample.id,languages).length,1);
console.log({layers:'PASS',crop:'PASS',fixedGlyphReading:read.text,triangleStructure:'PASS',textRegions:'PASS',glyphMemory:'PASS',regionRelations:'PASS'});
// Reconstruct from the stored model alone, including alpha and proportions.
{
  const pixels=new Uint8ClampedArray([255,0,0,255,0,255,0,255,0,0,0,0,0,0,255,255,255,255,0,255,255,0,255,255]);
  const model=vision.rememberModel(pixels,3,2);
  assert.deepEqual(model,{policy:'trp1-mosaic-v1',width:3,height:2,cells:'f00f0f0f000000ffff0ff0ff'});
  const row=vision.saveExample([],{...sample,model},languages).rows[0];
  const restored=vision.construct(row,{scale:2});
  assert.equal(restored.width,6);assert.equal(restored.height,4);
  assert.equal(restored.occupied,5);assert.equal(restored.triangles,10);
  assert.deepEqual([...restored.rgba.slice(0,4)],[255,0,0,255]);
  assert.deepEqual([...restored.rgba.slice(16,20)],[0,0,0,0]);
  const mirrored=vision.construct(row,{mirror:true,scale:2});
  assert.deepEqual([...mirrored.rgba.slice(16,20)],[255,0,0,255]);
  assert.match(mirrored.svg,/fill="#ff0000"[^>]+d="M4 0L6 0/);
  assert.throws(()=>vision.construct(row,{mirror:'false'}),/Spiegelung/);
  const turned=vision.construct(row,{rotation:90,scale:2});
  assert.equal(turned.width,4);assert.equal(turned.height,6);
  assert.deepEqual([...turned.rgba.slice(0,4)],[0,0,255,255]);
  assert.equal(vision.construct(row,{stretch:150,scale:4}).width,18);
  assert.equal(vision.construct(sample,{mode:'silhouette'}).source,'remembered_silhouette');
  const copy=vision.mergeExamples([],{schema:'inpinity-visual-examples-v1',examples:[row]},languages)[0];
  assert.equal(vision.construct(copy,{scale:2}).svg,restored.svg);
  assert.ok(!restored.svg.includes('<image'));
  assert.ok(!restored.svg.includes(sample.word));
  assert.throws(()=>vision.construct(row,{scale:100}));
  assert.throws(()=>vision.saveExample([],{...sample,model:{...model,cells:'<script>'}},languages));
  assert.throws(()=>vision.construct({...sample,mask:undefined},{mode:'silhouette'}));
  const sourceRows=[row,{...row,id:'e'.repeat(64),word:'Andere Form'}];
  assert.deepEqual(vision.generationSources(sourceRows,row.language,row.word,languages),[row]);
  assert.deepEqual(vision.generationSources(sourceRows,row.language,'UnbekanntesMotiv',languages),[]);
  assert.deepEqual(vision.generationSources(sourceRows,'he',row.word,languages),[]);
  assert.throws(()=>vision.generationSources(sourceRows,'xx',row.word,languages),/Ungültige Motivabfrage/);
  const withoutModel={...row,mask:undefined,model:undefined};
  assert.deepEqual(vision.generationSources([withoutModel],row.language,row.word,languages),[]);
  const sourceSnapshot=JSON.stringify(sourceRows);
  assert.equal(vision.construct(vision.generationSources(sourceRows,row.language,row.word,languages)[0],{scale:2}).svg,restored.svg);
  assert.equal(JSON.stringify(sourceRows),sourceSnapshot);
  console.log('Standalone generation sources: PASS');
  const rendered=vision.construct({mask:ring.mask},{mode:'silhouette',rotation:90,mirror:true});
  const known={mask:ring.mask,language:'de',word:'Ring'};
  assert.equal(vision.reviewRender(rendered,training).state,'unknown');
  assert.equal(vision.reviewRender(rendered,[...training,known]).best.word,'Ring');
  assert.equal(vision.reviewRender(rendered,[known,{...known,word:'Reifen'}]).state,'ambiguous');
  const blank={...rendered,rgba:new Uint8ClampedArray(rendered.rgba.length)};
  assert.deepEqual(vision.reviewRender(blank,[known]),{state:'unavailable',reason:'flat'});
  const colour=vision.construct({model:vision.rememberModel(draw('Quadrat',64,64,32),128,128)});
  assert.equal(vision.reviewRender(colour,training).best.word,'Quadrat');
  console.log('Mirror & rendered pixel recognition: PASS');
  console.log('Remembered colour geometry & variants: PASS');
  const a=Array.from({length:1024},(_,i)=>i%32>=4&&i%32<28&&Math.floor(i/32)>=4&&Math.floor(i/32)<28?'1':'0').join('');
  const b=Array.from({length:1024},(_,i)=>i%32>=7&&i%32<25&&Math.floor(i/32)>=4&&Math.floor(i/32)<28?'1':'0').join('');
  const mixed=vision.blendMasks(a,b,50);
  assert.ok(mixed.geometry.area>vision.geometry(b).area);
  assert.ok(mixed.geometry.area<vision.geometry(a).area);
  assert.ok(mixed.overlapA>=.5&&mixed.overlapB>=.5);
  assert.equal(vision.blendMasks(a,a,50).mask,a);
  assert.throws(()=>vision.blendMasks(a,'1'+'0'.repeat(1023)));
  assert.throws(()=>vision.blendMasks(a,b,99));
  console.log('Selected silhouette interpolation: PASS');
}
{
  const mask=Array.from({length:1024},(_,i)=>i%32>=8&&i%32<24&&Math.floor(i/32)>=8&&Math.floor(i/32)<24?'1':'0').join('');
  let rows=['1','2','3'].map(c=>({...sample,id:c.repeat(64),mask}));
  for(const [i,direction] of ['front','side','top'].entries())rows=vision.assignView(rows,(i+1).toString().repeat(64),{object:'cube-01',direction},languages).rows;
  const g=vision.perspectiveGroups(rows,sample.word,'de',languages)[0];
  assert.ok(g.ready);
  const hull=vision.visualHull(g);
  assert.equal(hull.occupied,512);
  assert.equal(hull.triangleCount,768);
  assert.ok(hull.comparisons.every(p=>p.coverage===1));
  assert.equal(hull.obj.split('\n').filter(l=>l.startsWith('f ')).length,768);
  assert.throws(()=>vision.assignView(rows,'2'.repeat(64),{object:'cube-01',direction:'front'},languages));
  assert.equal(vision.saveExample(rows,{...rows[0],view:undefined},languages).changed,false);
  const removed=vision.assignView(rows,'3'.repeat(64),null,languages).rows;
  assert.equal(vision.perspectiveGroups(removed,sample.word,'de',languages)[0].ready,false);
  assert.throws(()=>vision.visualHull(vision.perspectiveGroups(removed,sample.word,'de',languages)[0]));
  const corrected=vision.saveExample(rows,{...rows[0],word:'Andere Form',view:undefined},languages).rows;
  assert.equal(corrected.find(r=>r.id===rows[0].id).view,undefined);
  const backup=vision.mergeExamples([],{schema:'inpinity-visual-examples-v1',examples:rows},languages);
  assert.equal(vision.visualHull(vision.perspectiveGroups(backup,sample.word,'de',languages)[0]).obj,hull.obj);
  const invalidMask=Array.from({length:1024},(_,i)=>Math.floor(i/32)<4?'1':'0').join('');
  const incompatible={...g,views:{...g.views,side:[{...g.views.side[0],mask:invalidMask}]}};
  assert.throws(()=>vision.visualHull(incompatible),/gemeinsames Volumen/);
  const duplicate={...g.views.front[0],id:'4'.repeat(64)};
  const conflict=vision.perspectiveGroups([...rows,duplicate],sample.word,'de',languages)[0];
  assert.ok(conflict.ambiguous);assert.equal(conflict.ready,false);
  assert.throws(()=>vision.visualHull(conflict));
  // All exported cube faces must point outward in the upward-Y OBJ frame.
  const lines=hull.obj.trim().split('\n'),vertices=lines.filter(l=>l.startsWith('v ')).map(l=>l.slice(2).split(' ').map(Number));
  for(const line of lines.filter(l=>l.startsWith('f '))){
    const [a,b,c]=line.slice(2).split(' ').map(i=>vertices[Number(i)-1]);
    const u=b.map((v,i)=>v-a[i]),v=c.map((v,i)=>v-a[i]);
    const normal=[u[1]*v[2]-u[2]*v[1],u[2]*v[0]-u[0]*v[2],u[0]*v[1]-u[1]*v[0]];
    assert.ok(normal.reduce((sum,n,i)=>sum+n*(a[i]-.5),0)>0);
  }
  console.log('Perspective DNA & normalized visual hull: PASS');
}
console.log({total,correct:total,colorOnlyCorrect:colors,colorWrong,colorAbstained,
  geometry:'PASS',alternatives:'PASS',reviewedExamples:'PASS',backup:'PASS'});
