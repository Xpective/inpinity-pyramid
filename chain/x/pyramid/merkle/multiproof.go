package merkle

import (
 "fmt"
 "sort"
)

// CompactProofVersion is independent of the legacy single-proof format.
// The existing Genesis root and leaf encoding remain unchanged.
const CompactProofVersion = 1

type CompactLeaf struct {
 Coordinate Coordinate
 Pi, Phi byte
}
type CompactNode struct {
 Index uint64 // binary heap index, root = 1
 Hash Hash
}
type CompactProof struct {
 Version, EncodingVersion uint32
 SlotCount uint64
 Root Hash
 Leaves []CompactLeaf
 Nodes []CompactNode
}

func sortedKeys[V any](m map[uint64]V) []uint64 {
 keys:=make([]uint64,0,len(m))
 for k:=range m {keys=append(keys,k)}
 sort.Slice(keys,func(i,j int)bool{return keys[i]<keys[j]})
 return keys
}

// Compact generates a canonical proof in row-major order. Each missing
// sibling occurs once; known sibling subtrees are reconstructed instead.
func (t *GenesisProofTree) Compact(coords []Coordinate)(CompactProof,error){
 if t==nil||t.capacity==0||len(coords)==0||len(coords)>MaxProofBatch{return CompactProof{},fmt.Errorf("invalid compact batch")}
 selected:=map[uint64]CompactLeaf{}
 for _,c:=range coords{
  i,err:=proofIndex(t.count,c);if err!=nil{return CompactProof{},err}
  if _,ok:=selected[i];ok{return CompactProof{},fmt.Errorf("duplicate coordinate")}
  p,f,err:=proofDigits(t.pi,t.phi,i);if err!=nil{return CompactProof{},err}
  selected[i]=CompactLeaf{c,p,f}
 }
 out:=CompactProof{Version:CompactProofVersion,EncodingVersion:DraftEncodingVersion,SlotCount:t.count,Root:t.nodes[1],Leaves:[]CompactLeaf{},Nodes:[]CompactNode{}}
 frontier:=map[uint64]bool{}
 for _,i:=range sortedKeys(selected){out.Leaves=append(out.Leaves,selected[i]);frontier[t.capacity+i]=true}
 helpers:=map[uint64]Hash{}
 for len(frontier)!=1||!frontier[1]{
  next:=map[uint64]bool{}
  for i:=range frontier{
   if !frontier[i^1]{helpers[i^1]=t.nodes[i^1]}
   next[i/2]=true
  }
  frontier=next
 }
 for _,i:=range sortedKeys(helpers){out.Nodes=append(out.Nodes,CompactNode{i,helpers[i]})}
 return out,nil
}

// VerifyCompact verifies exactly the externally requested canonical set,
// rejects superfluous nodes and never treats padding as a real coordinate.
func VerifyCompact(p CompactProof,root Hash,count uint64,requested []Coordinate)error{
 if p.Version!=CompactProofVersion||p.EncodingVersion!=DraftEncodingVersion||p.Root!=root||p.SlotCount!=count||
 len(requested)==0||len(requested)>MaxProofBatch||len(p.Leaves)!=len(requested)||len(p.Nodes)>MaxProofBatch*20{
  return fmt.Errorf("invalid compact descriptor")
 }
 cap,err:=treeCapacity(count);if err!=nil||count>MaxProofSlots{return ErrInvalidCount}
 wants:=map[uint64]bool{}
 for _,c:=range requested{i,e:=proofIndex(count,c);if e!=nil{return e};if wants[i]{return fmt.Errorf("duplicate request")};wants[i]=true}
 keys:=sortedKeys(wants)
 frontier:=map[uint64]Hash{}
 for j,l:=range p.Leaves{
  i,e:=proofIndex(count,l.Coordinate);if e!=nil{return e}
  if i!=keys[j]||i==0&&(l.Pi!=3||l.Phi!=1){return fmt.Errorf("wrong canonical leaf")}
  h,e:=SlotLeafHash(l.Coordinate.Row,l.Coordinate.Position,l.Pi,l.Phi);if e!=nil{return e};frontier[cap+i]=h
 }
 helpers:=map[uint64]Hash{}
 var prior uint64
 for _,n:=range p.Nodes{
  if n.Index<=1||n.Index>=2*cap||n.Index<=prior{return fmt.Errorf("invalid helper order/index")}
  prior=n.Index;helpers[n.Index]=n.Hash
 }
 for {
  if h,ok:=frontier[1];ok{
   if len(frontier)!=1||len(helpers)!=0||h!=root{return fmt.Errorf("compact root or unused helper mismatch")}
   return nil
  }
  next:=map[uint64]Hash{}
  for _,i:=range sortedKeys(frontier){
   if _,ok:=next[i/2];ok{continue}
   h:=frontier[i];other,ok:=frontier[i^1]
   if !ok{other,ok=helpers[i^1];if !ok{return fmt.Errorf("missing helper")};delete(helpers,i^1)}
   if i&1==0{next[i/2]=internalHash(h,other)}else{next[i/2]=internalHash(other,h)}
  }
  frontier=next
 }
}
