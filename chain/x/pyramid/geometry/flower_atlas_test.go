package geometry

import "testing"

func TestFlowerLatticeRoundTrip(t *testing.T) {
	count,_:=FlowerCellCount(100)
	for i:=uint64(0);i<count;i++ {
		c,err:=FlowerCellFromIndex(i);if err!=nil{t.Fatal(err)}
		back,err:=FlowerCellAt(c.Q,c.T)
		if err!=nil||back!=c||c.Index!=i {t.Fatalf("roundtrip %d: %+v %+v %v",i,c,back,err)}
		if i>1 {
			prev,_:=FlowerCellFromIndex(i-1)
			if prev.Ring==c.Ring {
				dq,dt:=c.Q-prev.Q,c.T-prev.T
				if max(flowerAxialAbs(dq),flowerAxialAbs(dt),flowerAxialAbs(dq+dt))!=1 {t.Fatalf("ring neighbor %d",i)}
			}
		}
	}
	last,_:=FlowerCellCount(MaxFlowerRing)
	for _,i:=range []uint64{last-1,last-6,last-6*MaxFlowerRing} {
		c,err:=FlowerCellFromIndex(i);if err!=nil||c.Index!=i||c.Ring!=MaxFlowerRing {t.Fatalf("limit %d %+v %v",i,c,err)}
	}
	if _,err:=FlowerCellFromIndex(last);err==nil{t.Fatal("out of range")}
	if _,err:=FlowerCellAt(-1<<63,0);err==nil{t.Fatal("overflow accepted")}
	if _,err:=FlowerCellAt(int64(MaxFlowerRing),1);err==nil{t.Fatal("radius overflow accepted")}
	if _,err:=FlowerCellCount(MaxFlowerRing+1);err==nil{t.Fatal("count overflow accepted")}
}

func TestPlatonicExactAtlas(t *testing.T) {
	for _,v:=range []struct{name string;vertices,edges,faces,degree,size int}{
		{"tetrahedron",4,6,4,3,3},{"cube",8,12,6,3,4},{"octahedron",6,12,8,4,3},
		{"dodecahedron",20,30,12,3,5},{"icosahedron",12,30,20,5,3},
	} {
		m,err:=PlatonicTemplate(v.name)
		if err!=nil{t.Fatal(err)}
		if len(m.Vertices)!=v.vertices||len(m.Edges)!=v.edges||len(m.Faces)!=v.faces||
			len(m.Vertices)-len(m.Edges)+len(m.Faces)!=2 {t.Fatalf("topology %s: %+v",v.name,m)}
		degree:=make([]int,v.vertices)
		incidence:=map[[2]int]int{}
		for _,e:=range m.Edges {
			degree[e[0]]++;degree[e[1]]++
			if gd2(m.Vertices[e[0]],m.Vertices[e[1]])!=m.EdgeSquared{t.Fatal("unequal edges")}
			incidence[e]=0
		}
		for _,d:=range degree{if d!=v.degree{t.Fatal("degree")}}
		for _,f:=range m.Faces {
			if len(f)!=v.size{t.Fatalf("face size %s: %v",v.name,f)}
			diagonal:=gd2(m.Vertices[f[0]],m.Vertices[f[2%len(f)]])
			for i,a:=range f {
				b:=f[(i+1)%len(f)];c:=f[(i+2)%len(f)]
				if gd2(m.Vertices[a],m.Vertices[c])!=diagonal{t.Fatal("irregular face")}
				if a>b{a,b=b,a}
				e:=[2]int{a,b};if _,ok:=incidence[e];!ok{t.Fatal("nonedge")};incidence[e]++
			}
		}
		for e,n:=range incidence{if n!=2{t.Fatalf("nonmanifold %v %d",e,n)}}
	}
	a,err:=GeometryAtlasDigest();if err!=nil||len(a)!=64{t.Fatalf("digest %s %v",a,err)}
	b,err:=GeometryAtlasDigest();if err!=nil||a!=b{t.Fatal("unstable digest")}
	m,_:=PlatonicTemplate("cube");m.Vertices[0]=GoldenVertex{}
	c,_:=GeometryAtlasDigest();if c!=a{t.Fatal("mutable shared template")}
	if _,err:=PlatonicTemplate("unknown");err==nil{t.Fatal("unknown template")}
}
