/* InpImage — deterministic local illustration. Generated rasters are never training data. */
(() => {
  'use strict';
  const colors={Rot:[205,53,45],Grün:[43,146,86],Blau:[37,104,197],Gelb:[241,189,37],Violett:[145,71,172]};
  function hints(text){
    const t=text.toLowerCase();
    const matches=Object.keys(colors).filter(c=>new RegExp('(?:^|[^a-zäöü])'+c.toLowerCase()+'(?:e|en|er|es|em)?(?=$|[^a-zäöü])').test(t));
    return {color:matches.length===1?matches[0]:'',
      style:['Aquarell','Pointillismus','Schraffur'].find(s=>t.includes(s.toLowerCase()))||'Relief'};
  }
  function draw(canvas,item,style,light,color){
    const size=512, ctx=canvas.getContext('2d'), model=item.model;
    const mask=!model&&item.mask, w=model?.width||(mask?32:4),h=model?.height||(mask?32:4);
    const tile=document.createElement('canvas');
    tile.width=w;tile.height=h;
    const t=tile.getContext('2d'),pixels=t.createImageData(w,h);
    const avg=[0,1,2].map(c=>item.vector.reduce((sum,v,i)=>sum+(i%4===c?v:0),0)/16);
    for(let i=0;i<w*h;i++){
      const rgba=model?Array.from(model.cells.slice(4*i,4*i+4),x=>parseInt(x,16)*17):
        mask?[...avg,mask[i]==='1'?255:0]:item.vector.slice(4*i,4*i+4);
      pixels.data.set(rgba,i*4);
    }
    t.putImageData(pixels,0,0);
    const scale=420/Math.max(w,h);
    ctx.clearRect(0,0,size,size);
    ctx.imageSmoothingEnabled=true;
    ctx.drawImage(tile,(size-w*scale)/2,(size-h*scale)/2,w*scale,h*scale);
    const frame=ctx.getImageData(0,0,size,size),data=frame.data;
    const height=new Float32Array(size*size);
    for(let i=0;i<height.length;i++){
      const j=4*i;
      height[i]=(0.4+0.6*(data[j]*0.3+data[j+1]*0.59+data[j+2]*0.11)/255)*data[j+3]/255;
    }
    let seed=937;
    const random=()=>((seed=Math.imul(seed,1664525)+1013904223>>>0)/4294967296);
    for(let y=0;y<size;y++)for(let x=0;x<size;x++){
      const i=y*size+x,j=i*4,a=data[j+3]/255;
      const grain=(random()-0.5)*12;
      const dx=(height[i+4]||0)-(height[i-4]||0);
      const dy=(height[i+size*4]||0)-(height[i-size*4]||0);
      const shade=1+0.65*(dy-light*dx)+(light*(x-256)+256-y)/1050;
      const shadow=(height[i-size*13+light*9]||0)*38;
      const luminance=height[i]/(a||1);
      const ink=(x+y)%8<2||(luminance<0.7&&(x-y+512)%7<2);
      for(let c=0;c<3;c++){
        const paper=249-c*7+grain-shadow;
        let v=(colors[color]?colors[color][c]*luminance:data[j+c])*shade+grain;
        if(style==='Aquarell')v=v*0.72+paper*0.28+9*Math.sin(x/17+Math.sin(y/11))+grain;
        if(style==='Schraffur')v=ink?30+80*luminance:paper*luminance-220*Math.hypot(dx,dy);
        data[j+c]=a*v+(1-a)*paper;
      }
      data[j+3]=255;
    }
    ctx.putImageData(frame,0,0);
    if(style==='Pointillismus'){
      ctx.fillStyle='#f9f0dd';ctx.fillRect(0,0,size,size);
      for(let i=0;i<24000;i++){
        const x=Math.floor(random()*size),y=Math.floor(random()*size),j=4*(y*size+x);
        ctx.fillStyle='rgb('+[0,1,2].map(k=>Math.round(data[j+k]+random()*38-19)).join(',')+')';
        ctx.beginPath();ctx.arc(x,y,1+random()*4,0,Math.PI*2);ctx.fill();
      }
    }
  }
  window.InpImage={draw,hints};
})();
