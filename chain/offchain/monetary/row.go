// Package monetary independently checks the offline row-boundary arithmetic.
package monetary

import (
 "fmt"
 "math/big"
 "sort"
 "strings"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)
const L uint64=499320000
var unit=new(big.Int).Exp(big.NewInt(10),big.NewInt(18),nil)
var capUnits=new(big.Int).Mul(big.NewInt(100000000000),unit)
var initial=new(big.Int).Mul(big.NewInt(100),unit)
func u(n uint64)*big.Int{return new(big.Int).SetUint64(n)}
func Boundary(k uint64)*big.Int{
 x:=new(big.Int).Mul(u(k),u(L));r:=new(big.Int).Sqrt(x)
 if new(big.Int).Mul(r,r).Cmp(x)!=0{r.Add(r,big.NewInt(1))}
 return r.Mul(r,r)
}
func Epoch(s uint64)uint64{
 if s==0{panic("zero ordinal")}
 row,_:=geometry.FromGlobalIndex(s-1);base:=(row-1)*(row-1)
 return base/L+1
}
func Reward(s uint64)*big.Int{
 k:=Epoch(s)-1
 if k>=uint64(initial.BitLen()){return new(big.Int)}
 return new(big.Int).Rsh(initial,uint(k))
}
var weights=map[string]int64{"validators":45,"community":10,"chain_creator":10,"token_creator":13,"rarity":2,"burn":10,"humanity":10}
func Split(amount *big.Int)map[string]*big.Int{
 type rem struct{k string;r int64}
 parts:=map[string]*big.Int{};order:=[]rem{};total:=new(big.Int)
 for k,w:=range weights{
  q,r:=new(big.Int),new(big.Int);q.QuoRem(new(big.Int).Mul(amount,big.NewInt(w)),big.NewInt(100),r)
  parts[k]=q;total.Add(total,q);order=append(order,rem{k,r.Int64()})
 }
 sort.Slice(order,func(i,j int)bool{if order[i].r==order[j].r{return order[i].k<order[j].k};return order[i].r>order[j].r})
 for i:=int64(0);i<new(big.Int).Sub(amount,total).Int64();i++{parts[order[i].k].Add(parts[order[i].k],big.NewInt(1))}
 return parts
}
type Projection struct{Gross,Burned,Net,Unissued *big.Int;Buckets map[string]*big.Int;RewardBlocks uint64}
func Project(blocks uint64,genesis *big.Int)Projection{
 if genesis.Sign()<0||genesis.Cmp(capUnits)>0{panic("invalid genesis")}
 out:=Projection{Gross:new(big.Int).Set(genesis),Buckets:map[string]*big.Int{}}
 for k:=range weights{out.Buckets[k]=new(big.Int)}
 var last uint64
 for k:=uint64(1);last<blocks&&out.Gross.Cmp(capUnits)<0;k++{
  scheduled:=new(big.Int).Rsh(initial,uint(k-1));if scheduled.Sign()==0{break}
  end:=blocks;if b:=Boundary(k);b.IsUint64()&&b.Uint64()<end{end=b.Uint64()}
  count:=end-last;capacity:=new(big.Int).Sub(capUnits,out.Gross)
  full:=count;q:=new(big.Int).Quo(capacity,scheduled);if q.Cmp(u(count))<0{full=q.Uint64()}
  subtotal:=new(big.Int).Mul(u(full),scheduled);partial:=new(big.Int)
  if full<count{partial.Sub(capacity,subtotal)}
  a,b:=Split(scheduled),Split(partial)
  for key:=range weights{out.Buckets[key].Add(out.Buckets[key],new(big.Int).Mul(a[key],u(full)));out.Buckets[key].Add(out.Buckets[key],b[key])}
  out.Gross.Add(out.Gross,subtotal);out.Gross.Add(out.Gross,partial)
  out.RewardBlocks+=full;if partial.Sign()>0{out.RewardBlocks++};last=end
 }
 out.Burned=new(big.Int).Set(out.Buckets["burn"]);out.Net=new(big.Int).Sub(out.Gross,out.Burned);out.Unissued=new(big.Int).Sub(capUnits,out.Gross)
 return out
}
func Parse(s string)(*big.Int,error){
 if len(s)==0||len(s)>32{return nil,fmt.Errorf("amount length")}
 a:=strings.Split(s,".");if len(a)>2||len(a[0])==0||(len(a[0])>1&&a[0][0]=='0'){return nil,fmt.Errorf("amount form")}
 frac:="";if len(a)==2{frac=a[1];if len(frac)==0||len(frac)>18{return nil,fmt.Errorf("precision")}}
 for _,c:=range a[0]+frac{if c<'0'||c>'9'{return nil,fmt.Errorf("digit")}}
 v,ok:=new(big.Int).SetString(a[0]+frac+strings.Repeat("0",18-len(frac)),10)
 if !ok||v.Cmp(capUnits)>0{return nil,fmt.Errorf("cap")};return v,nil
}
