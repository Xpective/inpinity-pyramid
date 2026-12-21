package merkle

import (
 "reflect"
 "testing"
 "path/filepath"
)

func TestCompactProofCanonicalAndTamper(t *testing.T){
 tree,root:=smallProofTree(t)
 coords:=[]Coordinate{{2,2},{1,1},{2,1}}
 p,err:=tree.Compact(coords);if err!=nil{t.Fatal(err)}
 if len(p.Nodes)!=1||p.Nodes[0].Hash!=PaddingHash(){t.Fatal("expected only padding helper")}
 q,err:=tree.Compact([]Coordinate{{1,1},{2,1},{2,2}});if err!=nil||!reflect.DeepEqual(p,q){t.Fatal("noncanonical output")}
 if err=VerifyCompact(p,root,3,coords);err!=nil{t.Fatal(err)}
 for _,mutate:=range []func(*CompactProof){
  func(p *CompactProof){p.Nodes[0].Hash[0]^=1},
  func(p *CompactProof){p.Nodes=append(p.Nodes,p.Nodes[0])},
  func(p *CompactProof){p.Nodes=nil},
  func(p *CompactProof){p.Leaves[0].Pi=4},
  func(p *CompactProof){p.Leaves[0],p.Leaves[1]=p.Leaves[1],p.Leaves[0]},
  func(p *CompactProof){p.EncodingVersion++},
 }{
  bad:=p;bad.Nodes=append([]CompactNode(nil),p.Nodes...);bad.Leaves=append([]CompactLeaf(nil),p.Leaves...);mutate(&bad)
  if VerifyCompact(bad,root,3,coords)==nil{t.Fatal("tamper accepted")}
 }
 if VerifyCompact(p,root,3,coords[:2])==nil{t.Fatal("wrong request accepted")}
 for _,bad:=range [][]Coordinate{nil,{{1,1},{1,1}},{{2,3}}}{
  if _,err=tree.Compact(bad);err==nil{t.Fatal("invalid batch accepted")}
 }
}

func TestCompactProofProduction(t *testing.T){
 dir:=filepath.Join("..","..","..","..","artifacts","genesis")
 pi:=readGzipDigits(t,filepath.Join(dir,"pi_dec.bin.gz"));phi:=readGzipDigits(t,filepath.Join(dir,"phi_dec.bin.gz"))
 root:=mustHash(t,"ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356")
 tree,err:=BuildGenesisProofTree(pi,phi,MaxProofSlots,root);if err!=nil{t.Fatal(err)}
 for _,coords:=range [][]Coordinate{
  {{1,1}},{{1,1},{2,1},{2,2},{500,500},{1000,1000},{1000,1999}},
  func()[]Coordinate{a:=make([]Coordinate,64);for i:=range a{a[i]=Coordinate{1000,uint64(i+1)}};return a}(),
 }{
  p,err:=tree.Compact(coords);if err!=nil{t.Fatal(err)}
  if err=VerifyCompact(p,root,MaxProofSlots,coords);err!=nil{t.Fatal(err)}
  if len(p.Nodes)>20*len(coords){t.Fatal("excess helpers")}
  t.Logf("%d slots: %d independent hashes vs %d compact hashes (hash bytes only: %d vs %d)",len(coords),20*len(coords),len(p.Nodes),640*len(coords),32*len(p.Nodes))
 }
}
