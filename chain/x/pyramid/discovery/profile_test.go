package discovery

import "testing"

func TestObservationBoundaries(t *testing.T){
 p:=Profile{scores:map[uint64]uint32{1:195,3:220}}
 var block,a,b,c [32]byte
 block[0]=1;a[0]=2;b[0]=3;c[0]=4
 txs:=[]Tx{{0,a,"g",true,true},{1,b,"g",true,true},{2,c,"bad",false,true}}
 got,err:=p.Observe(Block{1,block,txs},1)
 if err!=nil||!got.Qualifies||len(got.Groups)!=1||got.Groups[0]!="g"{t.Fatalf("%+v %v",got,err)}
 for _,h:=range []uint64{2,1000001}{
  got,err=p.Observe(Block{h,block,txs},1)
  if err!=nil||got.Qualifies||len(got.Groups)!=0{t.Fatalf("%+v %v",got,err)}
 }
 txs[2].Hash=a
 if _,err=p.Observe(Block{1,block,txs},1);err==nil{t.Fatal("duplicate tx accepted")}
 if _,err=NewProfile(nil,nil,block);err==nil{t.Fatal("bad profile accepted")}
}
