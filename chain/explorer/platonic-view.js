"use strict";
const PlatonicView=(()=>{
  const counts={tetrahedron:[4,6],cube:[8,12],octahedron:[6,12],dodecahedron:[20,30],icosahedron:[12,30]};
  const phi=(1+Math.sqrt(5))/2;
  const coeff=x=>x&&Number.isInteger(x.a)&&Number.isInteger(x.b)&&Math.abs(x.a)<=8&&Math.abs(x.b)<=8;
  const mul=(x,y)=>({a:x.a*y.a+x.b*y.b,b:x.a*y.b+x.b*y.a+x.b*y.b});
  const sub=(x,y)=>({a:x.a-y.a,b:x.b-y.b});
  function validate(doc){
    if(doc?.schema!=="inpinity.geometry.wireframes.v1"||!Array.isArray(doc.meshes)||doc.meshes.length!==5)throw Error("wireframe profile");
    const seen=new Set();
    for(const m of doc.meshes){
      if(!Object.hasOwn(counts,m.name)||seen.has(m.name)||!Array.isArray(m.vertices)||!Array.isArray(m.edges)||!coeff(m.edge_squared))throw Error("wireframe identity");
      seen.add(m.name);const [v,e]=counts[m.name];
      if(m.vertices.length!==v||m.edges.length!==e||m.vertices.some(p=>!Array.isArray(p)||p.length!==3||p.some(x=>!coeff(x))))throw Error("wireframe vertices");
      const edges=new Set();
      for(const pair of m.edges){
        if(!Array.isArray(pair)||pair.length!==2||pair.some(i=>!Number.isInteger(i)||i<0||i>=v)||pair[0]>=pair[1]||edges.has(pair.join(",")))throw Error("wireframe edge");
        edges.add(pair.join(","));
        let a=0,b=0;for(let i=0;i<3;i++){const d=sub(m.vertices[pair[0]][i],m.vertices[pair[1]][i]),q=mul(d,d);a+=q.a;b+=q.b;}
        if(a!==m.edge_squared.a||b!==m.edge_squared.b)throw Error("unequal exact edge");
      }
    }
    return doc;
  }
  function project(m,yaw,pitch){
    if(!Number.isFinite(yaw)||!Number.isFinite(pitch))throw Error("rotation");
    const y=yaw*Math.PI/180,p=pitch*Math.PI/180,cy=Math.cos(y),sy=Math.sin(y),cp=Math.cos(p),sp=Math.sin(p);
    return m.vertices.map(v=>{const [x0,y0,z0]=v.map(q=>q.a+q.b*phi),x=x0*cy+z0*sy,z=-x0*sy+z0*cy;return [x,y0*cp-z*sp,y0*sp+z*cp];});
  }
  return {validate,project};
})();
if(typeof module!=="undefined")module.exports=PlatonicView;
if(typeof document!=="undefined")(async()=>{
  const el=id=>document.getElementById(id);
  try{
    const response=await fetch("/api/v1/celestial/wireframes",{cache:"no-store"});
    if(!response.ok)throw Error("HTTP "+response.status);
    const bytes=await response.arrayBuffer();if(bytes.byteLength>65536)throw Error("wireframe size");
    const doc=PlatonicView.validate(JSON.parse(new TextDecoder("utf-8",{fatal:true}).decode(bytes)));
    const ctx=el("solid-canvas").getContext("2d");
    function draw(){
      const m=doc.meshes.find(m=>m.name===el("solid").value),v=PlatonicView.project(m,Number(el("solid-yaw").value),Number(el("solid-pitch").value));
      const scale=155/Math.max(...v.map(p=>Math.hypot(...p))),xy=p=>[320+p[0]*scale,210-p[1]*scale];
      ctx.fillStyle="#080f21";ctx.fillRect(0,0,640,420);
      ctx.strokeStyle="#344968";ctx.beginPath();ctx.arc(320,210,165,0,Math.PI*2);ctx.stroke();
      const depth=m.edges.slice().sort((a,b)=>(v[a[0]][2]+v[a[1]][2])-(v[b[0]][2]+v[b[1]][2]));
      for(const [a,b] of depth){ctx.beginPath();ctx.moveTo(...xy(v[a]));ctx.lineTo(...xy(v[b]));ctx.strokeStyle=v[a][2]+v[b][2]<0?"#64788e":"#e6c77e";ctx.lineWidth=2;ctx.stroke();}
      for(const p of v){ctx.beginPath();ctx.arc(...xy(p),3,0,Math.PI*2);ctx.fillStyle="#e6c77e";ctx.fill();}
      el("solid-counts").textContent=m.vertices.length+" / "+m.edges.length+" / "+(2-m.vertices.length+m.edges.length);
      el("solid-edge").textContent=m.edge_squared.a+" + ("+m.edge_squared.b+")φ";
    }
    for(const id of ["solid","solid-yaw","solid-pitch"])el(id).addEventListener("input",draw);
    el("solid-reset").onclick=()=>{el("solid-yaw").value=35;el("solid-pitch").value=25;draw();};
    draw();el("solid-view").hidden=false;el("solid-status").textContent="Five local exact-coordinate wireframes · offline study";
  }catch(e){el("solid-view").hidden=true;el("solid-status").textContent="Wireframes unavailable: "+e.message;}
})();
