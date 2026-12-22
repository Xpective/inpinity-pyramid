package commitment

import (
 "strings"
 "testing"
)

func TestPrivateGenomeOpeningVector(t *testing.T){
 fields:=[]string{PrivateGenomeOpening,"private-study",
  "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356",
  "inpi1fixture","100","",strings.Repeat("a",64),strings.Repeat("b",64),
  strings.Repeat("c",64),strings.Repeat("d",64)}
 const expected="da28eaec365c2117d7ad2240e570e0ebe1886dac7dbd67e5bd0d74bb699381d9"
 got,err:=PrivateGenomeCommitment(fields)
 if err!=nil||got!=expected{t.Fatalf("opening vector: %q %v",got,err)}
 for _,i:=range []int{1,2,3,4,5,6,7,8,9}{
  changed:=append([]string(nil),fields...)
  switch i{case 1:changed[i]="other";case 3:changed[i]="inpi1other";case 4:changed[i]="200";default:changed[i]=strings.Repeat("e",64)}
  value,e:=PrivateGenomeCommitment(changed);if e!=nil||value==expected{t.Fatalf("unbound field %d",i)}
 }
 for _,w:=range []string{"0","99","0100","-100","9223372036854775900"}{
  changed:=append([]string(nil),fields...);changed[4]=w
  if _,e:=PrivateGenomeCommitment(changed);e==nil{t.Fatalf("invalid window %s",w)}
 }
}
