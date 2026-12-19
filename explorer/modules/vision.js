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
  function rank(mask,rows){
    const variants=rotations(mask);
    return rows.filter(r=>valid(r.mask)).map(({word,language,mask:known})=>({
      word,language,score:Math.max(...variants.map(v=>overlap(v,known)))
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
    let biggest=0,bounds,selected;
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
      if(end>biggest){
        biggest=end;bounds=[x0,y0,x1,y1];selected=queue.slice(0,end);
      }
    }
    const [x0,y0,x1,y1]=bounds,bw=x1-x0+1,bh=y1-y0+1;
    if(biggest<48||Math.min(bw,bh)<8)return {state:'small'};
    if(biggest<total*0.92)return {state:'multiple'};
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
    const shape=match(mask,templates);
    const symX=overlap(mask,grid((x,y)=>mask[y*N+N-1-x]==='1'));
    const symY=overlap(mask,grid((x,y)=>mask[(N-1-y)*N+x]==='1'));
    return {state:'ok',mask,shape,symX,symY,fill:biggest/(bw*bh),bounds,width:w,height:h};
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
  const api={valid,analyze,match,reconstruct,evaluate};
  if(typeof module!=='undefined')module.exports=api;
  else window.InpinityVision=api;
})();
