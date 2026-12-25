package monetary

import (
 "strconv"
 "testing"
)

func TestNextEVMBaseFee(t *testing.T){
 for _,row:=range []struct{p string;used uint64;want string}{
  {"100",100,"100"},{"100",200,"112"},{"100",0,"88"},
  {"1",101,"2"},{"1",0,"1"},{"1000",200,"1000"},
 }{got,e:=NextEVMBaseFee(row.p,row.used,200,"1","1000");if e!=nil||got!=row.want{t.Fatal(row,got,e)}}
 for p:=uint64(1);p<=100;p++{for used:=uint64(0);used<=20;used++{
  want:=p;var delta uint64
  if used>10{delta=p*(used-10)/10/8;if delta==0{delta=1};want+=delta}else{delta=p*(10-used)/10/8;want-=delta}
  if want<1{want=1};if want>100{want=100}
  got,e:=NextEVMBaseFee(strconv.FormatUint(p,10),used,20,"1","100")
  if e!=nil||got!=strconv.FormatUint(want,10){t.Fatal(p,used,got,e)}
 }}
 for _,row:=range []struct{p,lo,hi string;used,limit uint64}{
  {"1","1","2",0,0},{"1","1","2",0,3},{"1","1","2",3,2},
  {"01","1","2",1,2},{"1","0","2",1,2},{"3","1","2",1,2},
 }{if _,e:=NextEVMBaseFee(row.p,row.used,row.limit,row.lo,row.hi);e==nil{t.Fatal("accepted invalid",row)}}
 max:="115792089237316195423570985008687907853269984665640564039457584007913129639935"
 if got,e:=NextEVMBaseFee(max,2,2,"1",max);e!=nil||got!=max{t.Fatal(got,e)}
}
