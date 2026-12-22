package geometry

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

// GoldenNumber represents A+B*phi exactly, with phi^2=phi+1.
// Arithmetic below is private and used only on the small fixed templates.
type GoldenNumber struct { A int64 `json:"a"`; B int64 `json:"b"` }
type GoldenVertex [3]GoldenNumber

type PlatonicMesh struct {
	Name string `json:"name"`
	Vertices []GoldenVertex `json:"vertices"`
	Edges [][2]int `json:"edges"`
	Faces [][]int `json:"faces"`
	EdgeSquared GoldenNumber `json:"edge_squared"`
}

func gn(a int64) GoldenNumber { return GoldenNumber{A:a} }
func gadd(x,y GoldenNumber) GoldenNumber { return GoldenNumber{x.A+y.A,x.B+y.B} }
func gneg(x GoldenNumber) GoldenNumber { return GoldenNumber{-x.A,-x.B} }
func gsub(x,y GoldenNumber) GoldenNumber { return gadd(x,gneg(y)) }
func gmul(x,y GoldenNumber) GoldenNumber {
	return GoldenNumber{x.A*y.A+x.B*y.B,x.A*y.B+x.B*y.A+x.B*y.B}
}

// sign(A+B*phi) = sign(2*A+B+B*sqrt(5)), exactly. The squared
// intermediates are bounded by the fixed, small template coefficients.
func gsign(x GoldenNumber) int {
	a,b:=2*x.A+x.B,x.B
	if a==0 && b==0 {return 0}
	if a>=0 && b>=0 {return 1}
	if a<=0 && b<=0 {return -1}
	if a*a>5*b*b {
		if a>0 {return 1};return -1
	}
	if b>0 {return 1};return -1
}
func gvsub(a,b GoldenVertex) GoldenVertex {
	return GoldenVertex{gsub(a[0],b[0]),gsub(a[1],b[1]),gsub(a[2],b[2])}
}
func gdot(a,b GoldenVertex) GoldenNumber {
	return gadd(gadd(gmul(a[0],b[0]),gmul(a[1],b[1])),gmul(a[2],b[2]))
}
func gcross(a,b GoldenVertex) GoldenVertex {
	return GoldenVertex{gsub(gmul(a[1],b[2]),gmul(a[2],b[1])),
		gsub(gmul(a[2],b[0]),gmul(a[0],b[2])),gsub(gmul(a[0],b[1]),gmul(a[1],b[0]))}
}
func gd2(a,b GoldenVertex) GoldenNumber {d:=gvsub(a,b);return gdot(d,d)}

func platonicVertices(name string) ([]GoldenVertex,GoldenNumber,error) {
	v:=[]GoldenVertex{}
	phi:=GoldenNumber{0,1}
	inv:=GoldenNumber{-1,1}
	signs:=[]int64{-1,1}
	cube:=func(tetra bool){
		for _,x:=range signs {for _,y:=range signs {for _,z:=range signs {
			if !tetra||x*y*z==1 {v=append(v,GoldenVertex{gn(x),gn(y),gn(z)})}
		}}}
	}
	cyclic:=func(a,b GoldenNumber){
		for i:=0;i<3;i++ {for _,s:=range signs {for _,t:=range signs {
			w:=GoldenVertex{}
			w[(i+1)%3]=gmul(gn(s),a);w[(i+2)%3]=gmul(gn(t),b)
			v=append(v,w)
		}}}
	}
	switch name {
	case "tetrahedron":cube(true);return v,gn(8),nil
	case "cube":cube(false);return v,gn(4),nil
	case "octahedron":
		for i:=0;i<3;i++ {for _,s:=range signs {w:=GoldenVertex{};w[i]=gn(s);v=append(v,w)}}
		return v,gn(2),nil
	case "icosahedron":cyclic(gn(1),phi);return v,gn(4),nil
	case "dodecahedron":cube(false);cyclic(inv,phi);return v,GoldenNumber{8,-4},nil
	default:return nil,GoldenNumber{},fmt.Errorf("unknown platonic template")
	}
}

// PlatonicTemplate returns a fresh exact mesh. Supporting planes are
// identified algebraically (no float tolerance); face lists are canonical
// edge cycles starting at the smallest vertex, with lexicographic direction.
// They are not outward-wound rendering normals.
func PlatonicTemplate(name string) (PlatonicMesh,error) {
	v,d,err:=platonicVertices(name)
	if err!=nil {return PlatonicMesh{},err}
	m:=PlatonicMesh{Name:name,Vertices:v,Edges:[][2]int{},Faces:[][]int{},EdgeSquared:d}
	for i:=range v {for j:=i+1;j<len(v);j++ {
		if gd2(v[i],v[j])==d {m.Edges=append(m.Edges,[2]int{i,j})}
	}}
	seen:=map[uint32]bool{}
	for i:=range v {for j:=i+1;j<len(v);j++ {for k:=j+1;k<len(v);k++ {
		n:=gcross(gvsub(v[j],v[i]),gvsub(v[k],v[i]))
		if n==(GoldenVertex{}) {continue}
		var mask uint32
		pos,neg:=false,false
		for h:=range v {
			switch gsign(gdot(n,gvsub(v[h],v[i]))) {
			case -1:neg=true
			case 1:pos=true
			default:mask|=uint32(1)<<h
			}
		}
		if pos&&neg || seen[mask] {continue}
		seen[mask]=true
		f:=[]int{}
		for h:=range v {if mask&(uint32(1)<<h)!=0 {f=append(f,h)}}
		cycle:=[]int{f[0]}
		for len(cycle)<len(f) {
			last:=cycle[len(cycle)-1]
			next:=-1
			for _,h:=range f {
				used:=false
				for _,x:=range cycle {if x==h {used=true}}
				if !used && gd2(v[last],v[h])==d {next=h;break}
			}
			if next<0 {return PlatonicMesh{},fmt.Errorf("invalid face cycle")}
			cycle=append(cycle,next)
		}
		if gd2(v[cycle[len(cycle)-1]],v[cycle[0]])!=d {return PlatonicMesh{},fmt.Errorf("open face cycle")}
		m.Faces=append(m.Faces,cycle)
	}}}
	sort.Slice(m.Faces,func(i,j int)bool{
		a,b:=m.Faces[i],m.Faces[j]
		for k:=0;k<len(a)&&k<len(b);k++ {if a[k]!=b[k] {return a[k]<b[k]}}
		return len(a)<len(b)
	})
	return m,nil
}

// GeometryAtlasDigest binds the ordered exact template bytes and lattice
// profile identifier. It is an offline artifact pin, not a consensus proof,
// a source signature or a commitment to all future lattice coordinates.
func GeometryAtlasDigest() (string,error) {
	meshes:=[]PlatonicMesh{}
	for _,name:=range []string{"tetrahedron","cube","octahedron","dodecahedron","icosahedron"} {
		m,err:=PlatonicTemplate(name);if err!=nil{return "",err};meshes=append(meshes,m)
	}
	doc:=struct {
		Profile string `json:"profile"`
		MaxRing uint64 `json:"max_ring,string"`
		Meshes []PlatonicMesh `json:"meshes"`
	}{"flower-axial-ring-v1",MaxFlowerRing,meshes}
	raw,err:=json.Marshal(doc);if err!=nil{return "",err}
	h:=sha256.New();h.Write([]byte("inpinity.geometry-atlas.v1\x00"));h.Write(raw)
	return hex.EncodeToString(h.Sum(nil)),nil
}
