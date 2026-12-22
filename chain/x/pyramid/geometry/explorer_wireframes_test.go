package geometry

import (
 "encoding/json"
 "os"
 "reflect"
 "testing"
)

// The browser artifact must be identical to the exact Go reference for
// vertices, edge order and squared edge length. Faces are not exported.
func TestExplorerPlatonicWireframes(t *testing.T) {
 raw,err:=os.ReadFile("testdata/platonic_wireframes_v1.json")
 if err!=nil{t.Fatal(err)}
 var doc struct {
  Schema string `json:"schema"`
  Meshes []PlatonicMesh `json:"meshes"`
 }
 if err=json.Unmarshal(raw,&doc);err!=nil{t.Fatal(err)}
 names:=[]string{"tetrahedron","cube","octahedron","dodecahedron","icosahedron"}
 if doc.Schema!="inpinity.geometry.wireframes.v1"||len(doc.Meshes)!=len(names){t.Fatal("wireframe envelope")}
 for i,m:=range doc.Meshes{
  ref,err:=PlatonicTemplate(names[i]);if err!=nil{t.Fatal(err)}
  if m.Name!=ref.Name||!reflect.DeepEqual(m.Vertices,ref.Vertices)||!reflect.DeepEqual(m.Edges,ref.Edges)||m.EdgeSquared!=ref.EdgeSquared||len(m.Faces)!=0{
   t.Fatalf("browser wireframe diverges from exact atlas: %s",names[i])
  }
 }
}
