/* Local only. Neither images nor their metadata are sent to the server. */
(() => {
  'use strict';
  const el=id=>document.getElementById(id);
  const original=el('original'), edited=el('edited');
  const ctx=edited.getContext('2d',{willReadFrequently:true,colorSpace:'srgb'});
  const x=el('pixel-x'), y=el('pixel-y');
  let turn=0, generation=0, sourceHash, association=null;
  const message=t=>{el('image-status').textContent=t;};
  const sha=async data=>Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',data)),
    b=>b.toString(16).padStart(2,'0')).join('');
  function download(blob,name){
    const a=document.createElement('a');
    a.href=URL.createObjectURL(blob);
    a.download=name;
    a.click();
    setTimeout(()=>URL.revokeObjectURL(a.href),30000);
  }
  const tri=window.InpinityTripixel;
  const surface=el('surface'), facets=el('facets');
  let frame, restored, score, raw, zoom=1, renderPending=0;
  const depth=()=>Number(el('depth').value);
  const channelNames=['Rot','Grün','Blau'];
  function preview(){
    const {w,h}=frame;
    const strength=depth();
    el('depth-value').value=strength+' %';
    surface.width=w;
    surface.height=h;
    const raster=tri.relief(restored,w,h,strength);
    surface.getContext('2d').putImageData(new ImageData(raster,w,h),0,0);
    pixel();
  }
  function magnify(col,row){
    const c=facets.getContext('2d'), {w,h,data}=frame;
    const z=new DataView(data.buffer,data.byteOffset,data.byteLength);
    const height=(i,k)=>z.getInt16(7*i+2*k,true);
    const active=row*w+col;
    el('tri-heights').replaceChildren(...channelNames.map((name,k)=>{
      const badge=document.createElement('span'),value=height(active,k);
      badge.textContent=name+' '+restored[active*4+k]+' · Höhe '+(value>0?'+':'')+value;
      return badge;
    }));
    c.fillStyle='#07101e';c.fillRect(0,0,720,540);
    const unit=680/(zoom+0.3),half=(zoom-1)/2;
    const planar=[[0,0],[0.5,0],[1,0],[1,1],[0,1]];
    const triangles=[[0,1,4],[1,3,4],[1,2,3]];
    function face(points,fill,stroke){
      c.beginPath();for(const [a,b] of points)c.lineTo(a,b);
      c.closePath();c.fillStyle=fill;c.fill();
      c.strokeStyle=stroke;c.lineWidth=zoom===1?2:1;c.stroke();
    }
    for(let dy=-half;dy<=half;dy++)for(let dx=-half;dx<=half;dx++){
      const u=col+dx,v=row+dy;
      if(u<0||u>=w||v<0||v>=h)continue;
      const i=v*w+u;
      const points=planar.map(([a,b])=>[360+unit*((dx+a-0.5)*0.84-(dy+b-0.5)*0.16),
        270+unit*((dy+b-0.5)*0.48+(dx+a-0.5)*0.11)]);
      const lift=unit*0.18*depth()/100;
      const outline=i===active?'#e4f0ff':'#405066';
      const faces=triangles.map((indices,k)=>{
        const value=height(i,k);
        const base=indices.map(index=>points[index]);
        const top=base.map(([a,b])=>[a,b-lift*value/255]);
        const color=[9,12,19];color[k]=restored[i*4+k];
        return {base,top,color,value};
      }).sort((a,b)=>a.value-b.value);
      // The dashed outline marks the undeformed cell, even for transparent pixels.
      for(const {base,top,color} of faces){
        c.globalAlpha=data[i*7+6]/255;
        for(let j=0;j<3;j++){
          const n=(j+1)%3;
          face([base[j],base[n],top[n],top[j]],'rgb('+color.map(a=>Math.round(a*0.48))+')','#101927');
        }
        face(top,'rgb('+color+')',outline);
        c.globalAlpha=1;
      }
      if(i===active){
        c.beginPath();for(const [a,b] of points)c.lineTo(a,b);
        c.closePath();c.setLineDash([6,6]);c.strokeStyle='#ffda8c';c.lineWidth=2;c.stroke();c.setLineDash([]);
      }
    }
  }
  function select(e){
    const canvas=e.currentTarget,rect=canvas.getBoundingClientRect();
    const scale=Math.min(rect.width/frame.w,rect.height/frame.h);
    const col=Math.floor((e.clientX-rect.left-rect.width/2)/scale+frame.w/2);
    const row=Math.floor((e.clientY-rect.top-rect.height/2)/scale+frame.h/2);
    if(col<0||row<0||col>=frame.w||row>=frame.h)return;
    x.value=col+1;y.value=row+1;
    pixel();
  }
  for(const button of el('tri-zoom').querySelectorAll('button')){
    button.onclick=()=>{
      zoom=Number(button.dataset.size);
      for(const b of el('tri-zoom').querySelectorAll('button'))b.setAttribute('aria-pressed',String(b===button));
      pixel();
    };
  }
  el('depth').oninput=()=>{
    cancelAnimationFrame(renderPending);
    renderPending=requestAnimationFrame(preview);
  };
  el('save-tri').onclick=async()=>{
    const button=el('save-tri'),snapshot=frame;
    button.disabled=true;
    try{
      const blob=await tri.pack(snapshot);
      if(snapshot===frame)download(blob,'inpinity.itri');
      else el('tri-status').textContent='Bild geändert. Bitte erneut speichern.';
    }catch{el('tri-status').textContent='Dreiecksdatei konnte nicht gespeichert werden.';}
    finally{button.disabled=false;}
  };
  for(const [id,canvas,name] of [['save-surface',surface,'relief'],['save-facets',facets,'dreiecke']]){
    el(id).onclick=()=>canvas.toBlob(blob=>{
      if(blob)download(blob,'inpinity-'+name+'.png');
      else message('PNG konnte nicht erstellt werden.');
    },'image/png');
  }
  function pixel(){
    if(!x.value||!y.value||!x.validity.valid||!y.validity.valid){
      el('pixel-info').textContent='Wähle eine ganze Zahl innerhalb der Bildfläche.';
      return null;
    }
    const col=+x.value-1,row=+y.value-1;
    const i=4*(row*frame.w+col);
    const [r,g,b,a]=restored.subarray(i,i+4);
    magnify(col,row);
    const digits=[r,g,b].map(n=>String(n).padStart(3,'0')).join('');
    el('pixel-info').textContent='RGB '+[r,g,b].join(' · ')+'   /   Alpha '+a+'   /   Code '+digits;
    return {column:+x.value,row:+y.value,rgba:[r,g,b,a],digits};
  }
  // Examples are private to the current browser origin, never an AI ledger write.
  const key='inpinity.tripixel.examples.v1';
  let vector;
  function examples(){
    const rows=JSON.parse(localStorage.getItem(key)??'[]');
    if(!Array.isArray(rows)||rows.length>100||!rows.every(r=>
      typeof r.word==='string'&&r.word.length<=64&&typeof r.language==='string'&&
      /^[a-f0-9]{64}$/.test(r.id)&&Array.isArray(r.vector)&&r.vector.length===64&&
      r.vector.every(v=>Number.isInteger(v)&&v>=0&&v<=255)))throw Error();
    return rows;
  }
  function suggest(){
    const button=el('learn-image');
    button.disabled=true;
    el('forget-images').disabled=false;
    try{
      const rows=examples();
      el('forget-images').disabled=!rows.length;
      const r=tri.classify(vector,rows);
      let prompt='Welche Bezeichnung passt zu diesem Bild? Verknüpfe ein Wort aus dem Lerndialog.';
      if(r.state==='transparent')prompt='Keine sichtbare Fläche für einen Vergleich.';
      if(r.state==='similar')prompt='Ähnliche Farbverteilung wie bei „'+r.best.word+'“ ('+r.best.language+
        '). Mittlere Abweichung im Raster · '+r.best.distance.toFixed(1)+' von 255. Passt das Wort auch hier?';
      if(r.state==='ambiguous')prompt='Die Muster für „'+r.best.word+'“ und „'+r.other.word+
        '“ liegen zu nah beieinander. Woran erkennst du den Unterschied?';
      el('image-question').textContent=rows.length+' / 100 Beispiele · '+prompt;
      button.disabled=!association||r.state==='transparent';
      button.textContent=association?'„'+association.word+'“ als Beispiel bestätigen':'Erst ein Wort verbinden';
    }catch{el('image-question').textContent='Lokale Beispiele sind nicht lesbar. Prüfe den Browserspeicher.';}
  }
  el('learn-image').onclick=async()=>{
    if(!association||!vector)return;
    const label=association,current=frame;
    const button=el('learn-image');
    button.disabled=true;
    try{
      const id=tri.hex(await tri.root(current));
      if(current!==frame||label!==association)return;
      const rows=examples().filter(e=>e.id!==id);
      if(rows.length>=100){el('image-question').textContent='Speicher voll. Kein Beispiel hinzugefügt.';return;}
      if(!window.confirm('„'+label.word+'“ und das 4 × 4-Farbraster lokal im Browser speichern? Eine frühere Zuordnung für dasselbe Bild wird ersetzt.'))return;
      rows.push({id,word:label.word,language:label.language,vector});
      localStorage.setItem(key,JSON.stringify(rows));
      suggest();
    }catch{el('image-question').textContent='Beispiel konnte nicht gespeichert werden.';}
    finally{if(current===frame&&label===association)button.disabled=false;}
  };
  el('forget-images').onclick=()=>{
    if(!window.confirm('Alle lokalen Bildbeispiele dieses Browsers für diese Explorer-Adresse löschen?'))return;
    try{localStorage.removeItem(key);suggest();}
    catch{el('image-question').textContent='Löschen nicht möglich. Prüfe den Browserspeicher.';}
  };
  function render(){
    const w=original.width,h=original.height;
    edited.width=turn%2?h:w;
    edited.height=turn%2?w:h;
    const offset=Number(el('light').value), mode=el('colors').value;
    el('light-value').value=String(offset);
    const gains=['red','green','blue'].map(id=>{
      const value=Number(el(id).value);
      el(id+'-value').value=value+' %';
      return value/100;
    });
    const d=new Uint8ClampedArray(raw.length);
    for(let row=0;row<h;row++)for(let col=0;col<w;col++){
      const i=(row*w+col)*4;
      const j=4*(turn===0?i/4:turn===1?col*h+h-1-row:turn===2?w*h-1-i/4:(w-1-col)*h+row);
      const gray=Math.round((299*raw[i]+587*raw[i+1]+114*raw[i+2])/1000);
      for(let k=0;k<3;k++)
        d[j+k]=Math.round((mode==='gray'?gray:mode==='invert'?255-raw[i+k]:raw[i+k])*gains[k])+offset;
      d[j+3]=raw[i+3];
    }
    frame=tri.encode(d,edited.width,edited.height);
    restored=tri.decode(frame);
    score=tri.compare(d,restored);
    vector=tri.features(restored,frame.w,frame.h);
    suggest();
    if(score.errors)throw Error('Fehler bei der Rückwandlung');
    ctx.putImageData(new ImageData(restored,frame.w,frame.h),0,0);
    const count=frame.w*frame.h;
    el('tri-count').textContent=count.toLocaleString('de-DE')+' Pixel · '+
      (count*3).toLocaleString('de-DE')+' Dreiecke · Alle RGBA-Werte exakt zurückgewonnen';
    el('tri-status').textContent='Die Datei .itri enthält das ganze Bild. Du kannst sie oben wieder öffnen.';
    x.max=edited.width;y.max=edited.height;
    if(!x.validity.valid||!x.value)x.value=1;
    if(!y.validity.valid||!y.value)y.value=1;
    preview();
    message(edited.width+' × '+edited.height+' Pixel · '+turn*90+'° · '+(offset||mode!=='color'||gains.some(v=>v!==1)?'Farbwerte verändert, eventuell verlustbehaftet':'Originalfarben'));
  }
  function reset(){
    turn=0;
    el('depth').value=55;
    for(const id of ['red','green','blue'])el(id).value=100;
    el('light').value=0;
    el('colors').value='color';
    x.value=y.value=1;
    render();
  }
  el('image-open').onchange=async e=>{
    const file=e.target.files[0];
    if(!file)return;
    const token=++generation;
    el('image-tools').hidden=true;
    message('Bild wird geprüft …');
    let bitmap;
    try{
      const packed=file.name.toLowerCase().endsWith('.itri');
      if(packed?file.size>56000044:(!['image/png','image/jpeg'].includes(file.type)||file.size>12*1024*1024))throw Error();
      const bytes=await file.arrayBuffer(),header=new Uint8Array(bytes);
      const hash=await sha(bytes);
      if(token!==generation)return;
      if(packed){
        const decoded=await tri.unpack(header);
        if(token!==generation)return;
        original.width=decoded.w;original.height=decoded.h;
        raw=decoded.rgba;
        original.getContext('2d').putImageData(new ImageData(raw,decoded.w,decoded.h),0,0);
      }else{
        if(!(header[0]===255&&header[1]===216)&&
          ![137,80,78,71,13,10,26,10].every((v,i)=>header[i]===v))throw Error();
        bitmap=await createImageBitmap(file);
        if(token!==generation)return;
        if(bitmap.width*bitmap.height>8000000||Math.max(bitmap.width,bitmap.height)>8192)throw Error();
        original.width=bitmap.width;original.height=bitmap.height;
        const source=original.getContext('2d',{colorSpace:'srgb'});
        source.drawImage(bitmap,0,0);
        raw=source.getImageData(0,0,bitmap.width,bitmap.height).data;
      }
      sourceHash=hash;
      reset();
      el('image-tools').hidden=false;
    }catch{
      if(token===generation)message(file.name.toLowerCase().endsWith('.itri')?'TRP1-Datei ungültig oder Prüfsumme falsch.':'Bild nicht lesbar oder zu groß. PNG/JPEG bis 12 MiB, 8 Megapixel und 8192 Pixel pro Seite wählen.');
    }finally{bitmap?.close();if(token===generation)e.target.value='';}
  };
  document.addEventListener('studio-word',e=>{
    association=e.detail;
    el('image-link').textContent='Manuell zugeordnet · '+association.word+' ('+association.language+'). Keine automatische Bilderkennung.';
    el('unlink').hidden=false;
    if(vector)suggest();
  });
  el('unlink').onclick=()=>{
    association=null;
    el('image-link').textContent='';
    el('unlink').hidden=true;
    if(vector)suggest();
  };
  x.oninput=y.oninput=pixel;
  edited.onclick=surface.onclick=select;
  for(const id of ['light','red','green','blue'])el(id).oninput=render;
  el('colors').onchange=render;
  el('rotate').onclick=()=>{turn=(turn+1)%4;render();};
  el('restore').onclick=reset;
  el('pixel-lab').onclick=()=>{
    const point=pixel();
    if(point)document.dispatchEvent(new CustomEvent('studio-pixel',{detail:point.digits}));
  };
  el('save-image').onclick=()=>edited.toBlob(blob=>{
    if(blob)download(blob,'inpinity.png');
    else message('PNG konnte nicht erstellt werden.');
  },'image/png');
  el('save-data').onclick=async()=>{
    const point=pixel();
    if(!point)return;
    const report={schema:'inpinity-image-v1',source_sha256:sourceHash,
      encoding:'canvas-sRGB-RGBA8-row-major',width:edited.width,height:edited.height,
      clockwise:turn*90,mode:el('colors').value,offset:Number(el('light').value),
      gains_percent:['red','green','blue'].map(id=>Number(el(id).value)),
      point,association,tripolygon:{format:'TRP1',triangles:frame.w*frame.h*3,depth:depth(),zoom,score}};
    const snapshot=frame;
    try{
      report.rgba_sha256=await sha(restored);
      report.tripolygon.root=tri.hex(await tri.root(snapshot));
      download(new Blob([JSON.stringify(report,null,2)],{type:'application/json'}),'inpinity-bild.json');
    }catch{message('Prüfsumme konnte nicht erstellt werden.');}
  };
})();
