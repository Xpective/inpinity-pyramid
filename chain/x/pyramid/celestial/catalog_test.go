package celestial

import (
 "os"
 "strings"
 "testing"
)
func seed(t *testing.T) Catalog{
 t.Helper()
 raw,err:=os.ReadFile("testdata/bright_stars_v1.json");if err!=nil{t.Fatal(err)}
 c,err:=Parse(raw);if err!=nil{t.Fatal(err)}
 return c
}
func TestCatalogAndGrowth(t *testing.T){
 c:=seed(t)
 if len(c.Stars)!=4||len(c.Patterns)!=1||len(c.Patterns[0].Edges)!=3{t.Fatal("seed shape")}
 a,err:=Project(c,1000000,1000000);if err!=nil{t.Fatal(err)}
 b,err:=Project(c,5256000000,5256000000);if err!=nil{t.Fatal(err)}
 if a.CatalogSHA256!=b.CatalogSHA256||b.Extent.CompleteRows!=72498||a.SymbolicOriginSlot!=1{t.Fatal("growth identity")}
 for i,x:=range a.Stars{
  y:=b.Stars[i]
  if x.ID!=y.ID||x.Position.RadiusMAS!=y.Position.RadiusMAS||
   x.Position.AzimuthMAS!=y.Position.AzimuthMAS||x.Position.Coordinate.Index==y.Position.Coordinate.Index||
   y.Position.Coordinate.Index>=b.Extent.CompleteSlots{t.Fatalf("growth %s",x.ID)}
  if x.ID=="hip:11767"&&(x.Position.RadiusMAS==0||x.Position.Coordinate.Index==0){t.Fatal("measured Polaris erased")}
 }
 x,err:=MapDigest(c,1000000,1000000);if err!=nil{t.Fatal(err)}
 y,err:=MapDigest(c,1000000,1000000);if err!=nil||x!=y{t.Fatal("historical replay")}
 z,err:=MapDigest(c,5256000000,5256000000);if err!=nil||x==z{t.Fatal("map revision")}
 if _,err:=Project(c,10,11);err==nil{t.Fatal("unavailable view")}
}
func TestCatalogLineageAndRejection(t *testing.T){
 c:=seed(t);pin,err:=c.Digest();if err!=nil{t.Fatal(err)}
 next:=seed(t);next.Revision=2;next.PreviousSHA256=pin
 next.Stars[1].Name="Polaris revised"
 if err:=VerifySuccessor(c,pin,next);err!=nil{t.Fatal(err)}
 if err:=VerifySuccessor(c,strings.Repeat("0",64),next);err==nil{t.Fatal("wrong pin")}
 next.Stars=append(next.Stars[:1],next.Stars[2:]...)
 if err:=VerifySuccessor(c,pin,next);err==nil{t.Fatal("missing identity")}
 bad:=seed(t);bad.Stars[0].Active=false
 if err:=bad.Validate();err==nil{t.Fatal("retired pattern endpoint")}
 bad=seed(t);bad.Patterns[0].Edges[1]=bad.Patterns[0].Edges[0]
 if err:=bad.Validate();err==nil{t.Fatal("duplicate edge")}
 bad=seed(t);bad.Stars[0].RAMAS=1296000000
 if err:=bad.Validate();err==nil{t.Fatal("RA out of range")}
 bad=seed(t);bad.Stars[0].DecMAS=-324000001
 if err:=bad.Validate();err==nil{t.Fatal("Dec out of range")}
 raw,_:=c.Canonical()
 for _,s:=range []string{string(raw)+"\n",strings.Replace(string(raw),"\"revision\":\"1\"","\"revision\":\"1\",\"revision\":\"1\"",1),strings.Replace(string(raw),"\"schema\":","\"unknown\":1,\"schema\":",1)}{
  if _,err:=Parse([]byte(s));err==nil{t.Fatal("noncanonical accepted")}
 }
}
