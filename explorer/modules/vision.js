/* Local geometric evidence. A descriptor is a normalized 32x32 silhouette.
 * Colour suggestions and word labels never participate in segmentation.
 */
(() => {
  'use strict';
  const N=32;
  function grid(fn){
    let out='';
    for(let y=0;y<N;y++)for(let x=0;x<N;x++)out+=fn(x,y)?'1':'0';
    return out;
  }
  function valid(mask){
    return typeof mask==='string'&&/^[01]{1024}$/.test(mask)&&mask.includes('1');
  }
  function overlap(a,b){
    let same=0,union=0;
    for(let i=0;i<N*N;i++){
      if(a[i]==='1'||b[i]==='1')union++;
      if(a[i]==='1'&&b[i]==='1')same++;
    }
    return union?same/union:0;
  }
  function rotations(mask){
    const choices=[mask];
    for(let i=1;i<4;i++)choices.push(grid((x,y)=>choices[i-1][(N-1-x)*N+y]==='1'));
    return choices;
  }
  function rank(mask,rows,evidence=false){
    const variants=rotations(mask);
    return rows.filter(r=>valid(r.mask)).map(({word,language,mask:known,id,note})=>({
      word,language,score:Math.max(...variants.map(v=>overlap(v,known))),
      ...(evidence?{exampleId:id,note:note||''}:{})
    })).sort((a,b)=>b.score-a.score);
  }
  function match(mask,rows){
    if(!valid(mask))return {state:'unavailable'};
    const ranked=rank(mask,rows);
    const best=ranked[0];
    if(!best||best.score<0.90)return {state:'unknown'};
    const other=ranked.find(r=>r.word!==best.word||r.language!==best.language);
    if(other&&best.score-other.score<0.06)return {state:'ambiguous',best,other};
    return {state:'similar',best};
  }
  const templates=[
    {word:'Kreis',mask:grid((x,y)=>(x-15.5)**2+(y-15.5)**2<=256)},
    {word:'Quadrat',mask:'1'.repeat(1024)},
    {word:'Dreieck',mask:grid((x,y)=>2*Math.abs(x-15.5)<=y+0.5)}
  ];
  // Geometry measured on the normalized mask, not real-world dimensions.
  function shapeDetails(mask,bw,bh,openings){
    const aspect=Math.min(bw,bh)/Math.max(bw,bh);
    const candidates=[{word:'Raute',mask:grid((x,y)=>Math.abs(x-15.5)+Math.abs(y-15.5)<=16)}];
    if(openings.length===1&&aspect>=0.9){
      const radius=Math.sqrt(openings[0]/Math.PI);
      candidates.push({word:'Ring',mask:grid((x,y)=>{
        const distance=Math.hypot(x-15.5,y-15.5);
        return distance<=16&&distance>=radius;
      })});
    }else if(!openings.length){
      candidates.push(...templates);
      if(aspect<0.90){
        const limit=16*aspect;
        candidates.push({word:'Rechteck',mask:grid((x,y)=>Math.abs(y-15.5)<limit)},
          {word:'Ellipse',mask:grid((x,y)=>((x-15.5)/16)**2+((y-15.5)/limit)**2<=1)});
      }
    }
    return {shape:match(mask,candidates.filter(r=>geometry(r.mask).holes===openings.length)),
      holes:openings.length,aspect};
  }
  function geometry(mask,openings=[]){
    if(!valid(mask))throw Error('Ungültige Kontur');
    let area=0,perimeter=0,sx=0,sy=0,minX=N,minY=N,maxX=0,maxY=0;
    const visited=new Uint8Array(N*N);
    const neighbors=i=>{
      const x=i%N,y=Math.floor(i/N);
      return [x?i-1:-1,x<N-1?i+1:-1,y?i-N:-1,y<N-1?i+N:-1];
    };
    for(let i=0;i<N*N;i++)if(mask[i]==='1'){
      const x=i%N,y=Math.floor(i/N);
      area++;sx+=x;sy+=y;minX=Math.min(minX,x);maxX=Math.max(maxX,x);
      minY=Math.min(minY,y);maxY=Math.max(maxY,y);
      perimeter+=neighbors(i).filter(j=>j<0||mask[j]==='0').length;
    }
    let holes=0,components=0;
    for(let i=0;i<N*N;i++){
      if(visited[i])continue;
      const value=mask[i],queue=[i];visited[i]=1;
      let border=false;
      for(let k=0;k<queue.length;k++)for(const j of neighbors(queue[k])){
        if(j<0){border=true;continue;}
        if(!visited[j]&&mask[j]===value){visited[j]=1;queue.push(j);}
      }
      if(value==='1')components++;
      else if(!border){holes++;if(queue.length>=4)openings.push(queue.length);}
    }
    return {area,perimeter,holes,components,centroid:[sx/area,sy/area],
      aspect:(maxX-minX+1)/(maxY-minY+1),
      circularity:4*Math.PI*area/(perimeter*perimeter),
      symmetry:[overlap(mask,grid((x,y)=>mask[y*N+N-1-x]==='1')),
                overlap(mask,grid((x,y)=>mask[(N-1-y)*N+x]==='1'))]};
  }
  // Alternatives are evidence for a human, never automatic labels.
  function alternatives(mask,rows,color){
    const choices=[],seen=new Set();
    function add(row,kind){
      const language=row.language||'de',key=JSON.stringify([language,row.word]);
      if(seen.has(key)||choices.length===3)return;
      seen.add(key);
      choices.push({word:row.word,language,kind,
        ...(kind==='colour'?{distance:row.distance}:{score:row.score}),
        ...(kind==='example'?{exampleId:row.exampleId,note:row.note}:{})});
    }
    if(valid(mask)){
      // Preserve competing names. Do not turn weak overlap into a claim.
      for(const row of rank(mask,rows,true))if(row.score>=0.60)add(row,'example');
      for(const row of rank(mask,templates))if(row.score>=0.60)add(row,'template');
    }
    if(color&&(color.state==='similar'||color.state==='ambiguous')){
      for(const row of [color.best,color.other]){
        if(!row)continue;
        add(row,'colour');
      }
    }
    return choices;
  }
  const LIMIT=100;
  function cleanText(value,max,empty=false){
    return typeof value==='string'&&value.length<=max&&
      (empty||value.length>0)&&value===value.trim()&&!/[\x00-\x1f\x7f-\x9f]/.test(value);
  }

  // Compare the heights of adjacent TRP1 colour triangles after reversible
  // decoding. Sampled 4x4 spatial descriptor, not a physical 3D surface.
  function structure(rgba,w,h){
    const s=sampleRaster(rgba,w,h,256,256),sw=s.width,sh=s.height;
    const directions=[[1,0],[0,1],[1,1],[-1,1]],sum=new Float64Array(64),count=new Uint32Array(64);
    for(let y=0;y<sh;y++)for(let x=0;x<sw;x++){
      const i=4*(y*sw+x);
      if(s.data[i+3]<32)continue;
      const tile=Math.floor(y*4/sh)*4+Math.floor(x*4/sw);
      for(let d=0;d<4;d++){
        const [dx,dy]=directions[d],nx=x+dx,ny=y+dy;
        if(nx<0||nx>=sw||ny>=sh)continue;
        const j=4*(ny*sw+nx);
        if(s.data[j+3]<32)continue;
        // z=2*c-255; delta_z/2 is a colour-channel difference.
        const delta=(Math.abs(s.data[i]-s.data[j])+Math.abs(s.data[i+1]-s.data[j+1])+
                     Math.abs(s.data[i+2]-s.data[j+2]))/3;
        sum[tile*4+d]+=delta;count[tile*4+d]++;
      }
    }
    const signature=Array.from(sum,(v,i)=>count[i]?Math.round(v/count[i]):0);
    const means=directions.map((_,d)=>{
      let n=0,v=0;for(let i=d;i<64;i+=4){n+=count[i];v+=sum[i];}
      return n?Math.round(v/n*100)/100:0;
    });
    return {policy:'trp1-direction-grid-v1',width:sw,height:sh,signature,means,
      directions:['horizontal','vertical','diagonal_down_right','diagonal_down_left']};
  }
  function validStructure(v){
    return Array.isArray(v)&&v.length===64&&v.every(x=>Number.isInteger(x)&&x>=0&&x<=255);
  }
  function structureMatches(signature,rows){
    if(!validStructure(signature))throw Error('Ungültige Struktur');
    const ranked=rows.filter(r=>validStructure(r.structure)).map(r=>({
      word:r.word,language:r.language,id:r.id,note:r.note||'',
      distance:Math.round(signature.reduce((n,v,i)=>n+Math.abs(v-r.structure[i]),0)/64*100)/100
    })).sort((a,b)=>a.distance-b.distance||a.id.localeCompare(b.id));
    const seen=new Set(),out=[];
    for(const r of ranked){
      const k=JSON.stringify([r.language,r.word]);
      if(seen.has(k))continue;
      seen.add(k);out.push(r);
      if(out.length===3)break;
    }
    return out;
  }

  // Bounded horizontal text proposals from similarly sized foreground
  // components. No semantic label; both polarities and fixed thresholds.
  function textRegions(rgba,w,h,rows=[]){
    const s=sampleRaster(rgba,w,h,768,768),sw=s.width,sh=s.height,n=sw*sh;
    const gray=new Uint8Array(n),results=[];
    for(let i=0;i<n;i++)gray[i]=Math.round((299*s.data[4*i]+587*s.data[4*i+1]+114*s.data[4*i+2])/1000);
    for(const polarity of ['light','dark'])for(const threshold of [100,160,210]){
      const mask=Uint8Array.from(gray,(v,i)=>s.data[4*i+3]>=32&&
        (polarity==='light'?v>=threshold:v<=threshold)?1:0);
      const visited=new Uint8Array(n),parts=[];
      for(let i=0;i<n;i++){
        if(!mask[i]||visited[i])continue;
        let x0=sw,y0=sh,x1=0,y1=0;const q=[i];visited[i]=1;
        for(let k=0;k<q.length;k++){
          const j=q[k],x=j%sw,y=Math.floor(j/sw);
          x0=Math.min(x0,x);y0=Math.min(y0,y);x1=Math.max(x1,x);y1=Math.max(y1,y);
          // Diagonal strokes belong to the same glyph (M, N, S, etc.).
          for(let dy=-1;dy<=1;dy++)for(let dx=-1;dx<=1;dx++){
            if(!dx&&!dy)continue;
            const nx=x+dx,ny=y+dy;
            if(nx<0||nx>=sw||ny<0||ny>=sh)continue;
            const z=ny*sw+nx;
            if(mask[z]&&!visited[z]){visited[z]=1;q.push(z);}
          }
        }
        const bw=x1-x0+1,bh=y1-y0+1;
        if(x0===0||y0===0||x1===sw-1||y1===sh-1||bh<7||bh>sh*.9||
           bw<2||bw/bh>2.8||q.length<8||q.length>bw*bh*.96)continue;
        parts.push({x0,y0,x1,y1,bh});
      }
      // Avoid quadratic grouping on highly textured input.
      if(parts.length>1500)continue;
      parts.sort((a,b)=>a.y1-b.y1||a.x0-b.x0);
      const lines=[];
      for(const p of parts){
        let line=lines.find(l=>Math.abs(p.y1-l.base)<=Math.max(2,l.height*.25)&&
          p.bh>=l.height*.65&&p.bh<=l.height*1.5);
        if(!line){line={base:p.y1,height:p.bh,parts:[]};lines.push(line);}
        line.parts.push(p);
      }
      for(const line of lines){
        const sorted=line.parts.sort((a,b)=>a.x0-b.x0);
        let run=[];
        function emit(){
          if(run.length<3||run.length>32||results.length>=96)return;
          const x0=Math.min(...run.map(p=>p.x0)),x1=Math.max(...run.map(p=>p.x1)),
            y0=Math.min(...run.map(p=>p.y0)),y1=Math.max(...run.map(p=>p.y1));
          if(x1-x0+1<1.6*(y1-y0+1))return;
          const pad=1;
          const x=Math.floor(Math.max(0,x0-pad)*w/sw),y=Math.floor(Math.max(0,y0-pad)*h/sh),
            right=Math.ceil(Math.min(sw,x1+1+pad)*w/sw),bottom=Math.ceil(Math.min(sh,y1+1+pad)*h/sh);
          const box={x,y,width:right-x,height:bottom-y};
          if(results.some(r=>r.polarity===polarity&&Math.abs(r.box.x-x)<=2*w/sw&&
             Math.abs(r.box.y-y)<=2*h/sh&&Math.abs(r.box.width-box.width)<=4*w/sw&&
             Math.abs(r.box.height-box.height)<=4*h/sh))return;
          const region=crop(rgba,w,h,box),read=readText(region.rgba,region.width,region.height,polarity,rows);
          results.push({box,polarity,components:run.length,state:read.state,text:read.text,
            known:[...read.text].filter(c=>c!=='?').length});
        }
        for(const p of sorted){
          const last=run[run.length-1];
          if(last&&(p.x0-last.x1>line.height*.8||p.x0<=last.x1)){emit();run=[];}
          run.push(p);
        }
        emit();
      }
    }
    results.sort((a,b)=>Number(b.state==='candidate')-Number(a.state==='candidate')||
      b.known-a.known||b.components-a.components||a.box.y-b.box.y||a.box.x-b.box.x);
    return {width:sw,height:sh,preview:s.data,candidates:results.slice(0,12)};
  }

  function checkedGlyphs(word,items){
    if(!/^[A-Z]{1,32}$/.test(word)||!Array.isArray(items)||items.length!==word.length||
       items.some((g,i)=>!g||g.letter!==word[i]||!(/^[01]{35}$/.test(g.bits))||
         !g.bits.includes('0')||!g.bits.includes('1')))throw Error('Buchstaben müssen einzeln getrennt und bestätigt sein');
    return items.map(g=>({letter:g.letter,bits:g.bits}));
  }
  function glyphTraining(read,word){
    if(!read||!Array.isArray(read.characters))throw Error('Zuerst Schrift lesen');
    return checkedGlyphs(word,read.characters.map((g,i)=>({letter:word[i],bits:g.bits})));
  }

  // Compact local colour geometry. Each cell has four 4-bit RGBA channels.
  // This is a sampled approximation, not the original image or a 3D scan.
  function rememberModel(rgba,w,h){
    const s=sampleRaster(rgba,w,h,32,32);
    let cells='';
    for(let i=0;i<s.data.length;i+=4){
      const a=Math.round(s.data[i+3]/17);
      cells+=a?[...s.data.subarray(i,i+3)].map(v=>Math.round(v/17).toString(16)).join('')+a.toString(16):'0000';
    }
    return checkedModel({policy:'trp1-mosaic-v1',width:s.width,height:s.height,cells});
  }
  function checkedModel(m){
    if(!m||m.policy!=='trp1-mosaic-v1'||!Number.isInteger(m.width)||!Number.isInteger(m.height)||
       m.width<1||m.height<1||m.width>32||m.height>32||typeof m.cells!=='string'||
       m.cells.length!==4*m.width*m.height||!/^[0-9a-f]+$/.test(m.cells))
      throw Error('Ungültiges Rekonstruktionsmodell');
    return {policy:m.policy,width:m.width,height:m.height,cells:m.cells};
  }
  // Recover either the remembered colour mosaic, or an older silhouette.
  // Transformations are explicit user choices and never become lessons.
  function construct(item,{mode='colour',rotation=0,stretch=100,scale=8,mirror=false}={}){
    if(typeof mirror!=='boolean')throw Error('Ungültige Spiegelung');
    if(!['colour','silhouette'].includes(mode)||![0,90,180,270].includes(rotation)||
       !Number.isInteger(stretch)||stretch<50||stretch>150||!Number.isInteger(scale)||scale<2||scale>16)
      throw Error('Ungültige Konstruktionsparameter');
    let m;
    if(mode==='colour'&&item.model!==undefined)m=checkedModel(item.model);
    else if(valid(item.mask))m={width:32,height:32,cells:[...item.mask].map(b=>b==='1'?'4bef':'0000').join('')};
    else throw Error('Kein passendes Modell gespeichert');
    const rotated=rotation===90||rotation===270,sw=rotated?m.height:m.width,sh=rotated?m.width:m.height;
    const dx=Math.round(scale*stretch/100),dy=scale,w=sw*dx,h=sh*dy;
    const groups=new Map(),rgba=new Uint8ClampedArray(w*h*4);
    let occupied=0;
    for(let y=0;y<sh;y++)for(let x=0;x<sw;x++){
      const [u,v]=rotation===90?[y,m.height-1-x]:rotation===180?[m.width-1-x,m.height-1-y]:
        rotation===270?[m.width-1-y,x]:[x,y];
      const code=m.cells.slice(4*(v*m.width+u),4*(v*m.width+u)+4);
      const color=[...code].map(c=>parseInt(c,16)*17);
      if(!color[3])continue;
      occupied++;
      const x0=(mirror?sw-1-x:x)*dx,y0=y*dy,x1=x0+dx,y1=y0+dy;
      for(let j=y0;j<y1;j++)for(let i=x0;i<x1;i++)rgba.set(color,4*(j*w+i));
      // Two triangles per occupied cell, grouped by colour. Numeric paths
      // only, no user text, scripts, external references or image payloads.
      const path='M'+x0+' '+y0+'L'+x1+' '+y0+'L'+x1+' '+y1+'ZM'+x0+' '+y0+'L'+x1+' '+y1+'L'+x0+' '+y1+'Z';
      if(!groups.has(code))groups.set(code,[]);
      groups.get(code).push(path);
    }
    const paths=[...groups].map(([code,parts])=>{
      const rgb=[...code.slice(0,3)].map(c=>c+c).join('');
      // One compound path per colour; the triangles have disjoint interiors.
      return '<path fill="#'+rgb+'" opacity="'+(parseInt(code[3],16)/15).toFixed(6)+'" d="'+parts.join('')+'"/>';
    }).join('');
    const svg='<svg xmlns="http://www.w3.org/2000/svg" width="'+w+'" height="'+h+'" viewBox="0 0 '+w+' '+h+'">'+paths+'</svg>';
    return {width:w,height:h,rgba,svg,occupied,triangles:occupied*2,mode,rotation,stretch,scale,
      source:item.model&&mode==='colour'?'sampled_colour_model':'remembered_silhouette'};
  }

  // Explicit interpolation between two operator-selected silhouettes.
  // Align only by quarter turns; reject weak overlap rather than invent a
  // correspondence. Signed distances refer to 32x32 sample cells.
  function blendMasks(a,b,weight=50){
    if(!valid(a)||!valid(b)||![25,50,75].includes(weight))throw Error('Ungültige Formmischung');
    let aligned=b,angle=0,score=-1;
    rotations(b).forEach((m,i)=>{
      const s=overlap(a,m);
      if(s>score){score=s;aligned=m;angle=i*90;}
    });
    if(score<.5)throw Error('Formen zu verschieden für eine geometrische Zwischenform');
    function signed(mask){
      const on=[],off=[];
      for(let y=-1;y<=N;y++)for(let x=-1;x<=N;x++){
        if(x>=0&&x<N&&y>=0&&y<N&&mask[y*N+x]==='1')on.push([x,y]);
        else off.push([x,y]);
      }
      return Array.from({length:N*N},(_,i)=>{
        const x=i%N,y=Math.floor(i/N),inside=mask[i]==='1';
        let best=Infinity;
        for(const [u,v] of inside?off:on)best=Math.min(best,(x-u)**2+(y-v)**2);
        return (inside?1:-1)*Math.sqrt(best);
      });
    }
    const da=signed(a),db=signed(aligned);
    const mask=da.map((v,i)=>v*(100-weight)+db[i]*weight>0?'1':'0').join('');
    if(!valid(mask))throw Error('Zwischenform ist leer');
    return {mask,weight,alignment:angle,inputOverlap:score,overlapA:overlap(a,mask),
      overlapB:overlap(aligned,mask),geometry:geometry(mask)};
  }
  const VIEW_NAMES=['front','side','top'];
  function checkedView(view){
    if(!view||!cleanText(view.object,48)||!VIEW_NAMES.includes(view.direction))
      throw Error('Ungültige Objektansicht');
    return {object:view.object.normalize('NFC'),direction:view.direction};
  }
  function assignView(rows,id,view,languages){
    const checked=validateExamples(rows,languages),row=checked.find(r=>r.id===id);
    if(!row||!valid(row.mask))throw Error('Keine bestätigte Silhouette vorhanden');
    const next={...row};
    if(view===null)next.view=null;
    else{
      next.view=checkedView(view);
      if(checked.some(r=>r.id!==id&&r.word.normalize('NFC')===row.word.normalize('NFC')&&r.language===row.language&&
        r.view?.object===next.view.object&&r.view.direction===next.view.direction))
        throw Error('Diese Objektansicht ist bereits belegt. Zuerst die alte Zuordnung lösen.');
    }
    return saveExample(checked,next,languages);
  }
  function perspectiveGroups(rows,word,language,languages){
    const groups=new Map();
    for(const row of validateExamples(rows,languages)){
      if(row.word.normalize('NFC')!==word.normalize('NFC')||row.language!==language||!row.view)continue;
      if(!groups.has(row.view.object))groups.set(row.view.object,{object:row.view.object,views:{front:[],side:[],top:[]}});
      groups.get(row.view.object).views[row.view.direction].push(row);
    }
    return [...groups.values()].map(g=>({...g,ready:VIEW_NAMES.every(v=>g.views[v].length===1),
      ambiguous:VIEW_NAMES.some(v=>g.views[v].length>1)}));
  }
  // Orthographic visual hull in a shared normalized cube. No camera
  // calibration or physical scale is inferred from independent masks.
  function visualHull(group){
    if(!group||!VIEW_NAMES.every(v=>Array.isArray(group.views?.[v])&&group.views[v].length===1&&valid(group.views[v][0].mask)))
      throw Error('Genau eine Vorder-, Seiten- und Draufsicht erforderlich');
    const n=16, masks=VIEW_NAMES.map(v=>group.views[v][0].mask);
    const sampled=masks.map(m=>Array.from({length:n*n},(_,i)=>{
      const x=2*(i%n),y=2*Math.floor(i/n);
      return [m[y*32+x],m[y*32+x+1],m[(y+1)*32+x],m[(y+1)*32+x+1]].filter(b=>b==='1').length>=2?'1':'0';
    }).join(''));
    if(sampled.some(m=>!m.includes('1')))throw Error('Ansicht zu fein für das 16³-Modell');
    const [f,s,t]=sampled,vox=new Uint8Array(n*n*n);
    const index=(x,y,z)=>(y*n+z)*n+x;
    const at=(x,y,z)=>x>=0&&y>=0&&z>=0&&x<n&&y<n&&z<n&&vox[index(x,y,z)];
    const projections=sampled.map(()=>Array(n*n).fill('0'));let occupied=0;
    for(let y=0;y<n;y++)for(let z=0;z<n;z++)for(let x=0;x<n;x++)
      if(f[y*n+x]==='1'&&s[y*n+z]==='1'&&t[z*n+x]==='1'){
        vox[index(x,y,z)]=1;occupied++;
        projections[0][y*n+x]=projections[1][y*n+z]=projections[2][z*n+x]='1';
      }
    if(!occupied)throw Error('Ansichten ergeben kein gemeinsames Volumen');
    const comparisons=projections.map((p,i)=>{
      const expected=[...sampled[i]].filter(b=>b==='1').length,covered=p.filter(b=>b==='1').length;
      return {direction:VIEW_NAMES[i],expected,covered,coverage:covered/expected,
        mask:grid((x,y)=>p[Math.floor(y/2)*n+Math.floor(x/2)]==='1')};
    });
    // Inconsistent silhouettes should not be presented as a verified model.
    if(comparisons.some(p=>p.coverage<.8))throw Error('Ansichten passen im gemeinsamen Raster nicht ausreichend zusammen');
    const faces=[
      {d:[-1,0,0],v:[[0,0,0],[0,0,1],[0,1,1],[0,1,0]]},
      {d:[1,0,0],v:[[1,0,0],[1,1,0],[1,1,1],[1,0,1]]},
      {d:[0,-1,0],v:[[0,0,0],[1,0,0],[1,0,1],[0,0,1]]},
      {d:[0,1,0],v:[[0,1,0],[0,1,1],[1,1,1],[1,1,0]]},
      {d:[0,0,-1],v:[[0,0,0],[0,1,0],[1,1,0],[1,0,0]]},
      {d:[0,0,1],v:[[0,0,1],[1,0,1],[1,1,1],[0,1,1]]}
    ],vertices=[],triangles=[],ids=new Map();
    function vertex(x,y,z){
      const k=[x,y,z].join(',');
      if(!ids.has(k)){ids.set(k,vertices.length+1);vertices.push([x/n,1-y/n,z/n]);}
      return ids.get(k);
    }
    for(let y=0;y<n;y++)for(let z=0;z<n;z++)for(let x=0;x<n;x++){
      if(!at(x,y,z))continue;
      for(const face of faces){
        const [dx,dy,dz]=face.d;if(at(x+dx,y+dy,z+dz))continue;
        const [a,b,c,d]=face.v.map(([u,v,w])=>vertex(x+u,y+v,z+w));
        // Reflecting raster y to upward OBJ y reverses winding.
        triangles.push([a,c,b],[a,d,c]);
      }
    }
    const obj='# Inpinity normalized visual hull; not calibrated 3D\n'+
      vertices.map(v=>'v '+v.join(' ')).join('\n')+'\n'+triangles.map(f=>'f '+f.join(' ')).join('\n')+'\n';
    return {policy:'orthographic-hull-v1',resolution:n,occupied,vertexCount:vertices.length,
      triangleCount:triangles.length,comparisons,obj,sourceIds:VIEW_NAMES.map(v=>group.views[v][0].id)};
  }

  // Compare rendered pixels with every label in the selected language.
  // Silhouettes already use a normalized frame. Sampling alpha in that
  // frame preserves edge gaps and aspect changes without a second crop.
  function reviewRender({rgba,width,height,mode},rows){
    if(mode==='silhouette'){
      checkRaster(rgba,width,height);
      const side=Math.max(width,height);
      const mask=grid((x,y)=>{
        const u=Math.floor((x+.5)*side/N-(side-width)/2);
        const v=Math.floor((y+.5)*side/N-(side-height)/2);
        return u>=0&&u<width&&v>=0&&v<height&&rgba[4*(v*width+u)+3]>=128;
      });
      return valid(mask)?match(mask,rows):{state:'unavailable',reason:'flat'};
    }
    const scan=analyze(rgba,width,height);
    if(scan.state!=='ok')return {state:'unavailable',reason:scan.state};
    return match(scan.mask,rows);
  }

  // Only actual reviewed visual models are candidates. A dictionary word
  // by itself cannot create a visual model. Use the existing exact label scope.
  function generationSources(rows,language,word,languages){
    const checked=validateExamples(rows,languages);
    if(!languages.includes(language)||typeof word!=='string')throw Error('Ungültige Motivabfrage');
    const wanted=word.trim().normalize('NFC');
    return checked.filter(r=>r.language===language&&r.word.normalize('NFC')===wanted&&(r.model||valid(r.mask)));
  }
  function regionOrigin(r){
    if(!r||!(/^[a-f0-9]{64}$/.test(r.parentRoot))||
       !['x','y','width','height','parentWidth','parentHeight'].every(k=>Number.isInteger(r[k]))||
       r.x<0||r.y<0||r.width<1||r.height<1||r.parentWidth<1||r.parentHeight<1||
       r.parentWidth*r.parentHeight>8000000||Math.max(r.parentWidth,r.parentHeight)>8192||
       r.x+r.width>r.parentWidth||r.y+r.height>r.parentHeight||
       (r.width===r.parentWidth&&r.height===r.parentHeight))
      throw Error('Ungültige Ausschnitt-Herkunft');
    return {parentRoot:r.parentRoot,x:r.x,y:r.y,width:r.width,height:r.height,
      parentWidth:r.parentWidth,parentHeight:r.parentHeight};
  }
  function validateExamples(rows,languages){
    if(!Array.isArray(rows)||rows.length>LIMIT)throw Error('Ungültige Beispielsammlung');
    const seen=new Set();
    return rows.map(r=>{
      if(!r||!cleanText(r.word,64)||!languages.includes(r.language)||
         !/^[a-f0-9]{64}$/.test(r.id)||seen.has(r.id)||
         !Array.isArray(r.vector)||r.vector.length!==64||
         !r.vector.every(v=>Number.isInteger(v)&&v>=0&&v<=255)||
         (r.mask!==undefined&&!valid(r.mask))||
         (r.note!==undefined&&!cleanText(r.note,240,true))||
         (r.structure!==undefined&&!validStructure(r.structure))||
         (r.reviews!==undefined&&(!Number.isSafeInteger(r.reviews)||r.reviews<1)))
        throw Error('Ungültiges Bildbeispiel');
      seen.add(r.id);
      // Canonicalize old examples without inventing a label or source.
      return {id:r.id,word:r.word,language:r.language,vector:r.vector.slice(),
        ...(r.mask===undefined?{}:{mask:r.mask}),note:r.note||'',reviews:r.reviews??1,
        ...(r.region===undefined?{}:{region:regionOrigin(r.region)}),
        ...(r.structure===undefined?{}:{structure:r.structure.slice()}),
        ...(r.glyphs===undefined?{}:{glyphs:checkedGlyphs(r.word,r.glyphs)}),
        ...(r.model===undefined?{}:{model:checkedModel(r.model)}),
        ...(r.view===undefined?{}:{view:valid(r.mask)?checkedView(r.view):(()=>{throw Error('Ansicht ohne Silhouette');})()})};
    });
  }
  function saveExample(rows,item,languages){
    const current=validateExamples(rows,languages);
    const old=current.find(r=>r.id===item.id);
    // Explicit deletion uses view:null; ordinary re-confirmation preserves
    // perspective only while label, language and silhouette are unchanged.
    const input={...item};
    if(input.view===null)delete input.view;
    else if(input.view===undefined&&old?.view&&old.word===input.word&&old.language===input.language&&old.mask===input.mask)input.view=old.view;
    const next=validateExamples([{...input,reviews:1}],languages)[0];
    const previous=current.find(r=>r.id===next.id);
    if(previous){
      const comparable=r=>JSON.stringify({...r,reviews:1});
      if(comparable(previous)===comparable(next))return {rows:current,changed:false};
      if(previous.reviews===Number.MAX_SAFE_INTEGER)throw Error('Revisionslimit erreicht');
      next.reviews=previous.reviews+1;
    }else if(current.length>=LIMIT)throw Error('Speicher voll');
    return {rows:[...current.filter(r=>r.id!==next.id),next],changed:true};
  }
  function mergeExamples(rows,backup,languages){
    if(!backup||backup.schema!=='inpinity-visual-examples-v1')throw Error('Ungültige Sicherung');
    const current=validateExamples(rows,languages),incoming=validateExamples(backup.examples,languages);
    const byId=new Map(current.map(r=>[r.id,r]));
    for(const row of incoming){
      const old=byId.get(row.id);
      if(old&&JSON.stringify(old)!==JSON.stringify(row))throw Error('Widersprüchliche Bildzuordnung');
      byId.set(row.id,row);
    }
    return validateExamples([...byId.values()],languages);
  }
  // A shared recorded parent raster is spatial provenance, not a synonym.
  // No inferred semantic links; imported examples are operator assertions.
  function relatedExamples(rows,id,languages){
    const checked=validateExamples(rows,languages),focus=checked.find(r=>r.id===id);
    if(!focus)return [];
    const parent=focus.region?.parentRoot||focus.id;
    const matches=checked.filter(r=>r.id!==id&&(
      (r.id===parent&&!r.region)||
      (r.region?.parentRoot===parent&&(!focus.region||
        (r.region.parentWidth===focus.region.parentWidth&&r.region.parentHeight===focus.region.parentHeight)))
    ));
    return matches.map(r=>({id:r.id,word:r.word,language:r.language,note:r.note,
      relation:r.region?(focus.region?'shared_parent_raster':'recorded_crop'):'recorded_parent',
      ...(r.region?{region:r.region}:{})}));
  }
  function analyze(rgba,width,height){
    if(!Number.isInteger(width)||!Number.isInteger(height)||width<=0||height<=0||
      width*height>8000000||rgba.length!==width*height*4)throw Error('Ungültiges Bildraster');
    // Keep sampling resolution independent of TRP1 storage resolution.
    const scale=Math.min(1,256/Math.max(width,height));
    const w=Math.round(width*scale),h=Math.round(height*scale);
    if(Math.min(w,h)<12)return {state:'small'};
    const data=new Uint8ClampedArray(w*h*4);
    const border=[[],[],[],[]];
    for(let y=0,j=0;y<h;y++)for(let x=0;x<w;x++,j+=4){
      const i=4*(Math.floor((y+0.5)*height/h)*width+Math.floor((x+0.5)*width/w));
      for(let k=0;k<4;k++){
        data[j+k]=k===3?rgba[i+3]:rgba[i+k]*rgba[i+3]/255;
        if(!x||!y||x===w-1||y===h-1)border[k].push(data[j+k]);
      }
    }
    const bg=border.map(a=>a.sort((x,y)=>x-y)[a.length>>1]);
    const field=new Uint8Array(w*h);
    let total=0,rim=0;
    for(let i=0;i<field.length;i++){
      let d=0;
      for(let k=0;k<4;k++)d=Math.max(d,Math.abs(data[4*i+k]-bg[k]));
      if(d<40)continue;
      field[i]=1;total++;
      if(i<w||i>=w*(h-1)||i%w===0||i%w===w-1)rim++;
    }
    if(!total)return {state:'flat'};
    if(rim>border[0].length*0.04)return {state:'border'};
    // Four-connected components. Discard isolated specks, reject competing motifs.
    const queue=new Int32Array(total);
    let biggest=0,bounds,selected,components=0;
    for(let i=0;i<field.length;i++){
      if(field[i]!==1)continue;
      let end=0,x0=w,x1=0,y0=h,y1=0;
      const add=j=>{if(field[j]===1){field[j]=2;queue[end++]=j;}};
      add(i);
      for(let cursor=0;cursor<end;cursor++){
        const j=queue[cursor],x=j%w,y=Math.floor(j/w);
        x0=Math.min(x,x0);x1=Math.max(x,x1);y0=Math.min(y,y0);y1=Math.max(y,y1);
        if(x)add(j-1);
        if(x<w-1)add(j+1);
        if(y)add(j-w);
        if(y<h-1)add(j+w);
      }
      if(end>=48)components++;
      if(end>biggest){
        biggest=end;bounds=[x0,y0,x1,y1];selected=queue.slice(0,end);
      }
    }
    const [x0,y0,x1,y1]=bounds,bw=x1-x0+1,bh=y1-y0+1;
    if(biggest<48||Math.min(bw,bh)<8)return {state:'small'};
    if(biggest<total*0.92)return {state:'multiple',components};
    if(!x0||!y0||x1===w-1||y1===h-1)return {state:'border'};
    field.fill(0);
    for(const i of selected)field[i]=1;
    const side=Math.max(bw,bh);
    const mask=grid((x,y)=>{
      const u=Math.floor((x+0.5)*side/N-(side-bw)/2);
      const v=Math.floor((y+0.5)*side/N-(side-bh)/2);
      return u>=0&&v>=0&&u<bw&&v<bh&&field[(y0+v)*w+x0+u];
    });
    if(!valid(mask))return {state:'small'};
    const openings=[],metrics=geometry(mask,openings);
    const details=shapeDetails(mask,bw,bh,openings);
    const symX=overlap(mask,grid((x,y)=>mask[y*N+N-1-x]==='1'));
    const symY=overlap(mask,grid((x,y)=>mask[(N-1-y)*N+x]==='1'));
    return {state:'ok',mask,...details,symX,symY,fill:biggest/(bw*bh),bounds,width:w,height:h,geometry:metrics};
  }
  // Split mixed regions recursively. Each terminal square stores one bit.
  function reconstruct(mask,depth){
    if(!valid(mask)||!Number.isInteger(depth)||depth<0||depth>5)throw Error('Ungültige Kontur');
    const cells=[];
    function split(x,y,s,d){
      let count=0;
      for(let j=y;j<y+s;j++)for(let i=x;i<x+s;i++)if(mask[j*N+i]==='1')count++;
      if(!d||!count||count===s*s){cells.push({x,y,s,value:count*2>=s*s?'1':'0'});return;}
      for(const b of [y,y+s/2])for(const a of [x,x+s/2])split(a,b,s/2,d-1);
    }
    split(0,0,N,depth);
    const raster=Array(1024);
    for(const {x,y,s,value} of cells)for(let j=y;j<y+s;j++)raster.fill(value,j*N+x,j*N+x+s);
    const decoded=raster.join('');
    return {mask:decoded,regions:cells.length,score:overlap(mask,decoded)};
  }
  function evaluate(rows){
    const pool=rows.filter(r=>valid(r.mask));
    const result={total:pool.length,correct:0,wrong:0,abstained:0};
    for(const row of pool){
      const r=match(row.mask,pool.filter(other=>other.id!==row.id));
      if(r.state!=='similar')result.abstained++;
      else if(r.best.word===row.word&&r.best.language===row.language)result.correct++;
      else result.wrong++;
    }
    return result;
  }

  // Internal RGB regions from the decoded TRP1 raster. Colour groups are
  // hypotheses, not semantic segmentation or real surface depth.
  const layerNames=['Transparent','Dunkel','Hell / neutral','Gelb / Gold','Grün','Türkis / Blau','Rot / Magenta','Sonstige'];
  const layerPalette=[[0,0,0,0],[32,35,48,255],[230,230,230,255],[255,194,44,255],[75,192,85,255],[43,170,220,255],[211,72,106,255],[150,125,100,255]];
  function checkRaster(rgba,w,h){
    if(!Number.isInteger(w)||!Number.isInteger(h)||w<1||h<1||w*h>8000000||
       Math.max(w,h)>8192||rgba.length!==w*h*4)throw Error('Ungültiges Raster');
  }
  function crop(rgba,w,h,box){
    checkRaster(rgba,w,h);
    const {x,y,width,height}=box;
    if(![x,y,width,height].every(Number.isInteger)||x<0||y<0||width<1||height<1||
       x+width>w||y+height>h)throw Error('Ausschnitt außerhalb des Bildes');
    const data=new Uint8ClampedArray(width*height*4);
    for(let j=0;j<height;j++)data.set(rgba.subarray(4*((y+j)*w+x),4*((y+j)*w+x+width)),j*width*4);
    return {rgba:data,width,height};
  }
  function sampleRaster(rgba,w,h,maxW,maxH){
    checkRaster(rgba,w,h);
    const scale=Math.min(1,maxW/w,maxH/h),width=Math.max(1,Math.round(w*scale)),height=Math.max(1,Math.round(h*scale));
    const data=new Uint8ClampedArray(width*height*4);
    for(let y=0;y<height;y++)for(let x=0;x<width;x++){
      const i=4*(Math.floor((y+.5)*h/height)*w+Math.floor((x+.5)*w/width));
      data.set(rgba.subarray(i,i+4),4*(y*width+x));
    }
    return {data,width,height};
  }
  function colourClass(r,g,b,a){
    if(a<32)return 0;
    const max=Math.max(r,g,b),min=Math.min(r,g,b),diff=max-min;
    if(max<65)return 1;
    if(diff<35)return max>=165?2:7;
    // Hue on the RGB hexagon; no semantic meaning assigned.
    const hue=((max===r?(g-b)/diff:max===g?2+(b-r)/diff:4+(r-g)/diff)*60+360)%360;
    return hue>=30&&hue<80?3:hue>=80&&hue<165?4:hue>=165&&hue<265?5:hue>=265||hue<30?6:7;
  }
  // Geometry of the sampled colour component, not a reconstruction of 3D depth.
  // Boundary edges count the actual raster outline; the convex hull is an
  // explicitly separate approximation that may bridge holes and concavities.
  // Exact sampled component coverage, preserving holes and concavities.
  function rasterMesh(cells,w){
    const ordered=cells.slice().sort((a,b)=>a-b),rectangles=[];
    let active=new Map(),index=0,previous=-2;
    while(index<ordered.length){
      const y=Math.floor(ordered[index]/w),next=new Map();
      if(y!==previous+1)active=new Map();
      while(index<ordered.length&&Math.floor(ordered[index]/w)===y){
        const x=ordered[index]%w;let end=x+1;index++;
        while(index<ordered.length&&Math.floor(ordered[index]/w)===y&&ordered[index]%w===end){end++;index++;}
        const key=x+':'+end;
        let rect=active.get(key);
        if(rect)rect.height++;
        else{rect={x,y,width:end-x,height:1};rectangles.push(rect);}
        next.set(key,rect);
      }
      active=next;previous=y;
    }
    const area=rectangles.reduce((n,r)=>n+r.width*r.height,0);
    if(area!==cells.length)throw Error('Rasterflächenprüfung fehlgeschlagen');
    return {rectangles,area,triangleCount:rectangles.length*2};
  }
  function componentGeometry(cells,labels,label,w,h){
    const points=[],seen=new Set();let perimeter=0,sx=0,sy=0;
    const add=(x,y)=>{const k=y*(w+1)+x;if(!seen.has(k)){seen.add(k);points.push([x,y]);}};
    for(const i of cells){
      const x=i%w,y=Math.floor(i/w);sx+=x+.5;sy+=y+.5;
      if(!x||labels[i-1]!==label){perimeter++;add(x,y);add(x,y+1);}
      if(x===w-1||labels[i+1]!==label){perimeter++;add(x+1,y);add(x+1,y+1);}
      if(!y||labels[i-w]!==label){perimeter++;add(x,y);add(x+1,y);}
      if(y===h-1||labels[i+w]!==label){perimeter++;add(x,y+1);add(x+1,y+1);}
    }
    points.sort((a,b)=>a[0]-b[0]||a[1]-b[1]);
    const cross=(a,b,c)=>(b[0]-a[0])*(c[1]-a[1])-(b[1]-a[1])*(c[0]-a[0]);
    const half=ps=>{
      const out=[];
      for(const p of ps){while(out.length>=2&&cross(out[out.length-2],out[out.length-1],p)<=0)out.pop();out.push(p);}
      return out;
    };
    const lo=half(points),hi=half(points.slice().reverse());
    const hull=lo.slice(0,-1).concat(hi.slice(0,-1));
    let hullArea=0;const triangles=[];
    for(let i=1;i+1<hull.length;i++){
      const area=cross(hull[0],hull[i],hull[i+1])/2;
      if(area>0){hullArea+=area;triangles.push([0,i,i+1]);}
    }
    const angles=hull.map((p,i)=>{
      const a=hull[(i+hull.length-1)%hull.length],b=hull[(i+1)%hull.length];
      const u=[a[0]-p[0],a[1]-p[1]],v=[b[0]-p[0],b[1]-p[1]];
      return Math.round(Math.acos(Math.max(-1,Math.min(1,(u[0]*v[0]+u[1]*v[1])/(Math.hypot(...u)*Math.hypot(...v)))))*180/Math.PI*10)/10;
    });
    return {area:cells.length,perimeter,centroid:[sx/cells.length,sy/cells.length],
      hull,hullArea,triangles,angles,coverage:hullArea?cells.length/hullArea:0,rasterMesh:rasterMesh(cells,w)};
  }
  function layers(rgba,w,h){
    const s=sampleRaster(rgba,w,h,256,256),sw=s.width,sh=s.height,n=sw*sh;
    const labels=new Uint8Array(n),visited=new Uint8Array(n);
    const map=new Uint8ClampedArray(n*4),edgeMap=new Uint8ClampedArray(n*4);
    for(let i=0;i<n;i++){
      labels[i]=colourClass(...s.data.subarray(4*i,4*i+4));
      map.set(layerPalette[labels[i]],i*4);
    }
    let edges=0;
    function differs(i,j){
      let d=0;
      for(let k=0;k<4;k++)d=Math.max(d,Math.abs(s.data[4*i+k]-s.data[4*j+k]));
      return d>=40;
    }
    for(let i=0;i<n;i++){
      const edge=(i%sw<sw-1&&differs(i,i+1))||(i+sw<n&&differs(i,i+sw));
      if(edge)edges++;
      edgeMap.set(edge?[255,255,255,255]:[12,18,30,255],4*i);
    }
    const regions=[];
    for(let i=0;i<n;i++){
      if(visited[i])continue;
      const label=labels[i],q=[i];visited[i]=1;
      let x0=sw,y0=sh,x1=0,y1=0;
      for(let k=0;k<q.length;k++){
        const j=q[k],x=j%sw,y=Math.floor(j/sw);
        x0=Math.min(x0,x);y0=Math.min(y0,y);x1=Math.max(x1,x);y1=Math.max(y1,y);
        for(const z of [x?j-1:-1,x<sw-1?j+1:-1,y?j-sw:-1,y<sh-1?j+sw:-1])
          if(z>=0&&!visited[z]&&labels[z]===label){visited[z]=1;q.push(z);}
      }
      if(q.length<Math.max(4,n*.0008)||label===0)continue;
      const x=Math.floor(x0*w/sw),y=Math.floor(y0*h/sh);
      const right=Math.ceil((x1+1)*w/sw),bottom=Math.ceil((y1+1)*h/sh);
      regions.push({label,name:layerNames[label],cells:q.length,box:{x,y,width:right-x,height:bottom-y},geometry:componentGeometry(q,labels,label,sw,sh)});
    }
    regions.sort((a,b)=>b.cells-a.cells||a.label-b.label||a.box.y-b.box.y||a.box.x-b.box.x);
    // Keep interior colour groups visible even beside a dominant background.
    const selected=[],counts={};
    for(const r of regions){
      if((counts[r.label]||0)>=4)continue;
      counts[r.label]=(counts[r.label]||0)+1;selected.push(r);
      if(selected.length===24)break;
    }
    return {width:sw,height:sh,map,edgeMap,edges,regions:selected,totalRegions:regions.length};
  }
  // Fixed, local 5x7 uppercase Latin glyph templates. A deliberately narrow
  // raster reading experiment, not a general OCR engine.
  const glyphs={
    A:'01110/10001/10001/11111/10001/10001/10001',B:'11110/10001/10001/11110/10001/10001/11110',
    C:'01111/10000/10000/10000/10000/10000/01111',D:'11110/10001/10001/10001/10001/10001/11110',
    E:'11111/10000/10000/11110/10000/10000/11111',F:'11111/10000/10000/11110/10000/10000/10000',
    G:'01111/10000/10000/10111/10001/10001/01111',H:'10001/10001/10001/11111/10001/10001/10001',
    I:'11111/00100/00100/00100/00100/00100/11111',J:'00111/00010/00010/00010/10010/10010/01100',
    K:'10001/10010/10100/11000/10100/10010/10001',L:'10000/10000/10000/10000/10000/10000/11111',
    M:'10001/11011/10101/10101/10001/10001/10001',N:'10001/11001/10101/10011/10001/10001/10001',
    O:'01110/10001/10001/10001/10001/10001/01110',P:'11110/10001/10001/11110/10000/10000/10000',
    Q:'01110/10001/10001/10001/10101/10010/01101',R:'11110/10001/10001/11110/10100/10010/10001',
    S:'01111/10000/10000/01110/00001/00001/11110',T:'11111/00100/00100/00100/00100/00100/00100',
    U:'10001/10001/10001/10001/10001/10001/01110',V:'10001/10001/10001/10001/10001/01010/00100',
    W:'10001/10001/10001/10101/10101/11011/10001',X:'10001/10001/01010/00100/01010/10001/10001',
    Y:'10001/10001/01010/00100/00100/00100/00100',Z:'11111/00001/00010/00100/01000/10000/11111'
  };
  function readText(rgba,w,h,polarity='light',rows=[]){
    if(!['light','dark'].includes(polarity))throw Error('Ungültiger Schriftkontrast');
    const s=sampleRaster(rgba,w,h,1024,256),sw=s.width,sh=s.height;
    const gray=new Uint8Array(sw*sh);
    let lo=255,hi=0;
    for(let i=0;i<gray.length;i++){
      const [r,g,b,a]=s.data.subarray(i*4,i*4+4);
      const background=polarity==='dark'?255:0;
      gray[i]=Math.round(((299*r+587*g+114*b)/1000*a+background*(255-a))/255);
      lo=Math.min(lo,gray[i]);hi=Math.max(hi,gray[i]);
    }
    if(hi-lo<50)return {state:'unknown',reason:'contrast',text:'',characters:[]};
    const threshold=(lo+hi)/2,mask=Uint8Array.from(gray,v=>polarity==='light'?+(v>threshold):+(v<threshold));
    const columns=Array(sw).fill(0);
    let ink=0,top=sh,bottom=-1;
    for(let y=0;y<sh;y++)for(let x=0;x<sw;x++)if(mask[y*sw+x]){
      columns[x]++;ink++;top=Math.min(top,y);bottom=Math.max(bottom,y);
    }
    const unknown=reason=>({state:'unknown',reason,text:'',characters:[]});
    if(!ink||ink>mask.length*.65||bottom-top+1<7)return unknown('foreground');
    const spans=[];
    for(let x=0;x<sw;){
      if(!columns[x]){x++;continue;}
      const start=x;while(x<sw&&columns[x])x++;
      spans.push([start,x]);
    }
    if(!spans.length||spans.length>32)return unknown('segments');
    // Wide runs may contain two touching glyphs. Split only at a pronounced
    // low-ink valley, not by guessing a desired word or number of letters.
    const lineHeight=bottom-top+1,segmented=[];
    function split(left,right,depth=0){
      const width=right-left;
      if(width>1.3*lineHeight&&depth<3){
        const minWidth=Math.max(2,Math.ceil(lineHeight*.35));
        let best=-1,bestInk=Infinity;
        for(let x=left+minWidth;x<=right-minWidth;x++){
          const ink=columns[x-1]+columns[x];
          if(ink<bestInk||(ink===bestInk&&Math.abs(x-(left+right)/2)<Math.abs(best-(left+right)/2))){
            best=x;bestInk=ink;
          }
        }
        if(best>left&&best<right&&bestInk<=lineHeight*.4){
          split(left,best,depth+1);split(best,right,depth+1);return;
        }
      }
      segmented.push([left,right]);
    }
    for(const [left,right] of spans)split(left,right);
    if(segmented.length>32)return unknown('segments');
    const characters=[];
    for(const [left,right] of segmented){
      let y0=sh,y1=-1;
      for(let y=top;y<=bottom;y++)for(let x=left;x<right;x++)if(mask[y*sw+x]){y0=Math.min(y0,y);y1=Math.max(y1,y);}
      const bw=right-left,bh=y1-y0+1;
      if(bh<7||bw<2||bw/bh>1.3||bh<(bottom-top+1)*.65){characters.push({letter:'?',distance:null,margin:null});continue;}
      let bits='';
      for(let y=0;y<7;y++)for(let x=0;x<5;x++){
        const a=left+Math.floor(x*bw/5),b=left+Math.max(Math.floor(x*bw/5)+1,Math.ceil((x+1)*bw/5));
        const c=y0+Math.floor(y*bh/7),d=y0+Math.max(Math.floor(y*bh/7)+1,Math.ceil((y+1)*bh/7));
        let filled=0,count=0;
        for(let v=c;v<d;v++)for(let u=a;u<b;u++){filled+=mask[v*sw+u];count++;}
        bits+=filled*2>=count?'1':'0';
      }
      const distance=pattern=>[...pattern].reduce((n,v,i)=>n+(v!==bits[i]),0);
      const scores=Object.entries(glyphs).map(([letter,pattern])=>({letter,distance:distance(pattern.replaceAll('/','')),personal:false}));
      for(const row of rows){
        for(const glyph of row.glyphs||[]){
          if(!/^[A-Z]$/.test(glyph.letter)||!(/^[01]{35}$/.test(glyph.bits)))continue;
          const score=scores.find(s=>s.letter===glyph.letter),d=distance(glyph.bits);
          if(d<score.distance){score.distance=d;score.personal=true;}
          else if(d===score.distance)score.personal=true;
        }
      }
      scores.sort((a,b)=>a.distance-b.distance||a.letter.localeCompare(b.letter));
      const [best,second]=scores,margin=second.distance-best.distance;
      characters.push({letter:best.distance<=5&&margin>=2?best.letter:'?',distance:best.distance,margin,bits,personal:best.personal});
    }
    const text=characters.map(c=>c.letter).join('');
    return {state:text.includes('?')?'partial':'candidate',text,characters,polarity};
  }

  const api={valid,analyze,match,reconstruct,evaluate,geometry,alternatives,validateExamples,saveExample,mergeExamples,layers,crop,readText,structure,structureMatches,textRegions,glyphTraining,relatedExamples,rememberModel,construct,blendMasks,assignView,perspectiveGroups,visualHull,reviewRender,generationSources};
  if(typeof module!=='undefined')module.exports=api;
  else window.InpinityVision=api;
})();
