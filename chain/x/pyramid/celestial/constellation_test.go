package celestial

import (
 "sort"
 "testing"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)
func TestRomanAtlasCoverage(t *testing.T){
 a,err:=LoadConstellationAtlas();if err!=nil{t.Fatal(err)}
 if len(a.Regions())!=88||len(a.rules)!=357||!validDigest(a.Digest()){t.Fatal("atlas identity")}
 raSet:=map[uint64]bool{0:true,geometry.SkyTurnMAS:true}
 decSet:=map[int64]bool{-poleMAS:true,poleMAS:true}
 for _,r:=range a.rules{raSet[r.RALowMAS]=true;raSet[r.RAHighMAS]=true;decSet[r.DecMinMAS]=true}
 ra:=[]uint64{};dec:=[]int64{}
 for x:=range raSet{ra=append(ra,x)}
 for x:=range decSet{dec=append(dec,x)}
 sort.Slice(ra,func(i,j int)bool{return ra[i]<ra[j]})
 sort.Slice(dec,func(i,j int)bool{return dec[i]<dec[j]})
 seen:=map[string]bool{}
 for _,x:=range ra[:len(ra)-1]{for _,y:=range dec[:len(dec)-1]{
  r,err:=a.ClassifyB1875(x,y);if err!=nil{t.Fatalf("uncovered cell %d %d: %v",x,y,err)}
  seen[r.Code]=true
 }}
 if len(seen)!=88||(len(ra)-1)*(len(dec)-1)!=47200{t.Fatal("coverage")}
 b,err:=LoadConstellationAtlas();if err!=nil||a.Digest()!=b.Digest(){t.Fatal("atlas replay")}
 regions:=a.Regions();regions[0].Name="changed";if a.Regions()[0].Name=="changed"{t.Fatal("shared mutation")}
}
func TestRomanReferenceCoordinates(t *testing.T){
 a,err:=LoadConstellationAtlas();if err!=nil{t.Fatal(err)}
 for _,v:=range []struct{ra uint64;dec int64;code string}{
 {0,324000000,"UMi"},
 {0,-324000000,"Oct"},
 {1004400000,144000000,"Lyr"},
 {1117800000,162000000,"Cyg"},
 {1069200000,32400000,"Aql"},
 {297000000,0,"Ori"},
 }{
  r,err:=a.ClassifyB1875(v.ra,v.dec);if err!=nil||r.Code!=v.code{t.Fatalf("reference %+v: %+v %v",v,r,err)}
 }
 for _,v:=range []struct{ra uint64;dec int64}{{geometry.SkyTurnMAS,0},{0,poleMAS+1},{0,-poleMAS-1}}{
  if _,err:=a.ClassifyB1875(v.ra,v.dec);err==nil{t.Fatal("invalid coordinate")}
 }
 var empty ConstellationAtlas
 if _,err:=empty.ClassifyB1875(0,0);err==nil{t.Fatal("uninitialized atlas")}
}
