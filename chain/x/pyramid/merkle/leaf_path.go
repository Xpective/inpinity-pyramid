package merkle

import(
 "fmt"
 "math/bits"
)
// LeafPath is a bounded proof for an arbitrary ordered segment of real
// leaves using the existing canonical padding and internal-node domains.
// The caller must independently verify the manifest, count and leaf index.
func LeafPath(leaves []Hash,index uint64,expected Hash)([]Hash,error){
 count:=uint64(len(leaves))
 if count==0||count>MaxProofSlots||index>=count{return nil,ErrInvalidCount}
 capacity,err:=treeCapacity(count);if err!=nil{return nil,err}
 nodes:=make([]Hash,2*capacity)
 copy(nodes[capacity:],leaves)
 for i:=count;i<capacity;i++{nodes[capacity+i]=paddingHash}
 for i:=capacity-1;i>0;i--{nodes[i]=internalHash(nodes[2*i],nodes[2*i+1])}
 if nodes[1]!=expected{return nil,fmt.Errorf("segment root mismatch")}
 out:=make([]Hash,0,bits.Len64(capacity)-1)
 for i:=capacity+index;i>1;i>>=1{out=append(out,nodes[i^1])}
 return out,nil
}
func VerifyLeafPath(leaf Hash,index,count uint64,path []Hash,root Hash)error{
 if count==0||count>MaxProofSlots||index>=count{return ErrInvalidCount}
 capacity,err:=treeCapacity(count);if err!=nil{return err}
 if len(path)!=bits.Len64(capacity)-1{return fmt.Errorf("invalid segment proof depth")}
 for _,sibling:=range path{
  if index&1==0{leaf=internalHash(leaf,sibling)}else{leaf=internalHash(sibling,leaf)}
  index>>=1
 }
 if leaf!=root{return fmt.Errorf("segment proof mismatch")}
 return nil
}
