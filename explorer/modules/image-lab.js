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
  function pixel(){
    if(!x.value||!y.value||!x.validity.valid||!y.validity.valid){
      el('pixel-info').textContent='Wähle eine ganze Zahl innerhalb der Bildfläche.';
      return null;
    }
    const [r,g,b,a]=ctx.getImageData(+x.value-1,+y.value-1,1,1).data;
    const digits=[r,g,b].map(n=>String(n).padStart(3,'0')).join('');
    el('pixel-info').textContent='RGB '+[r,g,b].join(' · ')+'   /   Alpha '+a+'   /   Code '+digits;
    return {column:+x.value,row:+y.value,rgba:[r,g,b,a],digits};
  }
  function render(){
    const w=original.width,h=original.height;
    edited.width=turn%2?h:w;
    edited.height=turn%2?w:h;
    ctx.setTransform(...[[1,0,0,1,0,0],[0,1,-1,0,h,0],[-1,0,0,-1,w,h],[0,-1,1,0,0,w]][turn]);
    ctx.drawImage(original,0,0);
    const offset=Number(el('light').value), mode=el('colors').value;
    el('light-value').value=String(offset);
    if(offset||mode!=='color'){
      const image=ctx.getImageData(0,0,edited.width,edited.height),d=image.data;
      for(let i=0;i<d.length;i+=4){
        const gray=Math.round((299*d[i]+587*d[i+1]+114*d[i+2])/1000);
        for(let k=i;k<i+3;k++)
          d[k]=(mode==='gray'?gray:mode==='invert'?255-d[k]:d[k])+offset;
      }
      ctx.putImageData(image,0,0);
    }
    x.max=edited.width;y.max=edited.height;
    if(!x.validity.valid||!x.value)x.value=1;
    if(!y.validity.valid||!y.value)y.value=1;
    pixel();
    message(edited.width+' × '+edited.height+' Pixel · '+turn*90+'° · '+(offset||mode!=='color'?'Farbwerte verändert, eventuell verlustbehaftet':'Originalfarben'));
  }
  function reset(){
    turn=0;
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
      if(!['image/png','image/jpeg'].includes(file.type)||file.size>12*1024*1024)throw Error();
      const bytes=await file.arrayBuffer(),header=new Uint8Array(bytes);
      if(!(header[0]===255&&header[1]===216)&&
        ![137,80,78,71,13,10,26,10].every((v,i)=>header[i]===v))throw Error();
      const hash=await sha(bytes);
      bitmap=await createImageBitmap(file);
      if(token!==generation)return;
      if(bitmap.width*bitmap.height>8000000||Math.max(bitmap.width,bitmap.height)>8192)throw Error();
      original.width=bitmap.width;original.height=bitmap.height;
      original.getContext('2d',{colorSpace:'srgb'}).drawImage(bitmap,0,0);
      sourceHash=hash;
      reset();
      el('image-tools').hidden=false;
    }catch{
      if(token===generation)message('Bild nicht lesbar oder zu groß. PNG/JPEG bis 12 MiB, 8 Megapixel und 8192 Pixel pro Seite wählen.');
    }finally{bitmap?.close();}
  };
  document.addEventListener('studio-word',e=>{
    association=e.detail;
    el('image-link').textContent='Manuell zugeordnet · '+association.word+' ('+association.language+'). Keine automatische Bilderkennung.';
    el('unlink').hidden=false;
  });
  el('unlink').onclick=()=>{
    association=null;
    el('image-link').textContent='';
    el('unlink').hidden=true;
  };
  x.oninput=y.oninput=pixel;
  edited.onclick=e=>{
    const rect=edited.getBoundingClientRect();
    x.value=1+Math.floor((e.clientX-rect.left)*edited.width/rect.width);
    y.value=1+Math.floor((e.clientY-rect.top)*edited.height/rect.height);
    pixel();
  };
  el('light').oninput=el('colors').onchange=render;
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
      point,association};
    try{
      report.rgba_sha256=await sha(ctx.getImageData(0,0,edited.width,edited.height).data);
      download(new Blob([JSON.stringify(report,null,2)],{type:'application/json'}),'inpinity-bild.json');
    }catch{message('Prüfsumme konnte nicht erstellt werden.');}
  };
})();
