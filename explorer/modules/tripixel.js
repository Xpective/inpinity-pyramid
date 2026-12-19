/* TRP1, one square split at the top midpoint into R / G / B triangles.
 * Geometry is implicit in the pixel index. No per-triangle object allocations.
 */
(() => {
  'use strict';
  const MAGIC=[84,82,80,49], HEADER=44, BLOCK=16384;
  function size(w,h){
    if(!Number.isInteger(w)||!Number.isInteger(h)||w<1||h<1||w>8192||h>8192||w*h>8000000)
      throw Error('Ungültige Bildgröße');
    return w*h;
  }
  function encode(rgba,w,h){
    const n=size(w,h);
    if(rgba.length!==4*n)throw Error('Unvollständiges Bild');
    const data=new Uint8Array(7*n);
    const view=new DataView(data.buffer);
    for(let i=0,j=0;i<rgba.length;i+=4,j+=7){
      for(let k=0;k<3;k++)view.setInt16(j+2*k,2*rgba[i+k]-255,true);
      data[j+6]=rgba[i+3];
    }
    return {w,h,data};
  }
  function decode({w,h,data}){
    const n=size(w,h);
    if(data.length!==7*n)throw Error('Falsche Datenlänge');
    const view=new DataView(data.buffer,data.byteOffset,data.byteLength);
    const rgba=new Uint8ClampedArray(n*4);
    for(let i=0,j=0;i<rgba.length;i+=4,j+=7){
      for(let k=0;k<3;k++){
        const z=view.getInt16(j+2*k,true);
        if(z< -255||z>255||!(z&1))throw Error('Ungültige Dreieckshöhe');
        rgba[i+k]=(z+255)/2;
      }
      rgba[i+3]=data[j+6];
    }
    return rgba;
  }
  function compare(a,b){
    if(a.length!==b.length||!a.length)throw Error('Unterschiedliche Raster');
    let max=0,errors=0;
    for(let i=0;i<a.length;i++){
      const d=Math.abs(a[i]-b[i]);
      if(d){errors++;max=Math.max(max,d);}
    }
    return {errors,max,channels:a.length};
  }
  const digest=async bytes=>new Uint8Array(await crypto.subtle.digest('SHA-256',bytes));
  const hex=bytes=>Array.from(bytes,b=>b.toString(16).padStart(2,'0')).join('');
  function header(w,h){
    const bytes=new Uint8Array(12),v=new DataView(bytes.buffer);
    bytes.set(MAGIC);v.setUint32(4,w,true);v.setUint32(8,h,true);
    return bytes;
  }
  async function root({w,h,data}){
    if(data.length!==size(w,h)*7)throw Error('Falsche Datenlänge');
    const head=header(w,h);
    let level=[];
    for(let j=0;j<data.length;j+=BLOCK*7){
      const part=data.subarray(j,j+BLOCK*7);
      const leaf=new Uint8Array(17+part.length);
      leaf.set(head,1);
      new DataView(leaf.buffer).setUint32(13,level.length,true);
      leaf.set(part,17);
      level.push(await digest(leaf));
    }
    while(level.length>1){
      const next=[];
      for(let i=0;i<level.length;i+=2){
        const branch=new Uint8Array(65);
        branch[0]=1;branch.set(level[i],1);branch.set(level[i+1]||level[i],33);
        next.push(digest(branch));
      }
      level=await Promise.all(next);
    }
    return level[0];
  }
  async function pack(frame){
    return new Blob([header(frame.w,frame.h),await root(frame),frame.data],{type:'application/octet-stream'});
  }
  async function unpack(bytes){
    if(bytes.length<HEADER||MAGIC.some((b,i)=>bytes[i]!==b))throw Error('Ungültiges TRP1-Format');
    const v=new DataView(bytes.buffer,bytes.byteOffset,bytes.byteLength);
    const w=v.getUint32(4,true),h=v.getUint32(8,true);
    if(bytes.length!==HEADER+7*size(w,h))throw Error('Unvollständige TRP1-Datei');
    const frame={w,h,data:bytes.subarray(HEADER)};
    const hash=await root(frame);
    if(hash.some((b,i)=>bytes[12+i]!==b))throw Error('Prüfsumme stimmt nicht');
    return {w,h,rgba:decode(frame)};
  }
  // Diffuse directional light from the upper left. One normal per source pixel.
  function relief(rgba,w,h,depth){
    if(rgba.length!==size(w,h)*4||!Number.isFinite(depth)||depth<0||depth>100)throw Error('Ungültiges Relief');
    const result=new Uint8ClampedArray(rgba);
    if(!depth)return result;
    const heights=new Int16Array(w*h);
    for(let i=0,j=0;i<rgba.length;i+=4,j++){
      heights[j]=Math.round((299*rgba[i]+587*rgba[i+1]+114*rgba[i+2])/1000);
    }
    for(let y=0,j=0;y<h;y++)for(let x=0;x<w;x++,j++){
      const z=heights[j];
      const neighbor=i=>rgba[i*4+3]?heights[i]:z;
      const dx=(x+1<w?neighbor(j+1):z)-(x?neighbor(j-1):z);
      const dy=(y+1<h?neighbor(j+w):z)-(y?neighbor(j-w):z);
      const shade=(dx+dy)*depth/(4*Math.sqrt(4096+dx*dx+dy*dy));
      for(let k=j*4;k<j*4+3;k++)result[k]+=shade;
    }
    return result;
  }
  // 4x4 spatial descriptor. Sample all pixels, weight colour by coverage.
  function features(rgba,w,h){
    if(rgba.length!==4*size(w,h))throw Error('Unvollständige Bildmerkmale');
    const sums=new Float64Array(64),counts=new Uint32Array(16);
    for(let y=0,i=0;y<h;y++)for(let x=0;x<w;x++,i+=4){
      const cell=4*Math.floor(y*4/h)+Math.floor(x*4/w);
      const alpha=rgba[i+3];
      counts[cell]++;
      for(let k=0;k<3;k++)sums[4*cell+k]+=rgba[i+k]*alpha/255;
      sums[4*cell+3]+=alpha;
    }
    return Array.from(sums,(s,i)=>Math.round(s/(counts[i>>2]||1)));
  }
  function classify(features,examples){
    if(!features.some((v,i)=>i%4===3&&v>0))return {state:'transparent'};
    const ranked=examples.map(item=>{
      let delta=0,cells=0;
      for(let i=0;i<64;i+=4){
        if(!features[i+3]&&!item.vector[i+3])continue;
        cells++;
        const alpha=Math.abs(features[i+3]-item.vector[i+3]);
        for(let k=i;k<i+3;k++)delta+=Math.max(alpha,Math.abs(features[k]-item.vector[k]));
      }
      return {word:item.word,language:item.language,distance:delta/(3*cells)};
    }).sort((a,b)=>a.distance-b.distance);
    const best=ranked[0];
    if(!best||best.distance>26)return {state:'unknown'};
    const other=ranked.find(row=>row.word!==best.word||row.language!==best.language);
    if(other&&other.distance-best.distance<6)return {state:'ambiguous',best,other};
    return {state:'similar',best};
  }
  // Inspect bytes, not a file extension or caller-supplied MIME type.
  // Only passive raster formats; actual decoding remains the browser's job.
  function imageFormat(bytes){
    const at=(offset,...values)=>values.every((v,i)=>bytes[offset+i]===v);
    const ascii=(offset,value)=>at(offset,...Array.from(value,c=>c.charCodeAt(0)));
    if(ascii(0,'TRP1'))return {name:'TRP1',mime:'application/octet-stream',packed:true};
    const raster=(name,mime,animation=false)=>({name,mime,animation,packed:false});
    if(at(0,137,80,78,71,13,10,26,10))return raster('PNG/APNG','image/png',true);
    if(at(0,255,216,255))return raster('JPEG','image/jpeg');
    if(ascii(0,'RIFF')&&ascii(8,'WEBP')&&(ascii(12,'VP8 ')||ascii(12,'VP8L')||ascii(12,'VP8X')))
      return raster('WebP','image/webp',true);
    if(ascii(0,'GIF87a')||ascii(0,'GIF89a'))return raster('GIF','image/gif',true);
    if(ascii(0,'BM'))return raster('BMP','image/bmp');
    if(at(0,0,0,1,0))return raster('ICO','image/x-icon');
    if(at(0,73,73,42,0)||at(0,77,77,0,42))return raster('TIFF','image/tiff',true);
    if(at(0,255,10)||at(0,0,0,0,12,74,88,76,32,13,10,135,10))return raster('JPEG XL','image/jxl',true);
    if(ascii(4,'ftyp')&&bytes.length>=16){
      const size=new DataView(bytes.buffer,bytes.byteOffset,bytes.byteLength).getUint32(0);
      if(size<16)return null;
      const brands=[String.fromCharCode(...bytes.slice(8,12))];
      for(let i=16;i+4<=Math.min(size,bytes.length);i+=4)brands.push(String.fromCharCode(...bytes.slice(i,i+4)));
      if(brands.some(b=>['avif','avis'].includes(b)))return raster('AVIF','image/avif',true);
      if(brands.some(b=>['heic','heix','hevc','hevx','heis','hevm','hevs'].includes(b)))
        return raster('HEIC','image/heic',true);
      if(brands.some(b=>['mif1','msf1'].includes(b)))return raster('HEIF','image/heif',true);
    }
    return null;
  }
  const api={features,classify,encode,decode,compare,root,hex,pack,unpack,relief,imageFormat};
  if(typeof module!=='undefined')module.exports=api;
  else window.InpinityTripixel=api;
})();
