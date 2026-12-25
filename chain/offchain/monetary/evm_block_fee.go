package monetary

import (
 "fmt"
 "math/big"
)

// NextEVMBaseFee computes a bounded EIP-1559-style next-block price.
// This is an offline policy candidate, not an authorized fee market.
// Parent limit must be even; target is half and denominator is eight.
func NextEVMBaseFee(parent string, used, limit uint64, minimum, maximum string) (string,error) {
 if limit<2||limit%2!=0||used>limit{return "",fmt.Errorf("invalid parent block gas")}
 p,e:=evmNativeInt(parent);if e!=nil{return "",e}
 lo,e:=evmNativeInt(minimum);if e!=nil{return "",e}
 hi,e:=evmNativeInt(maximum);if e!=nil{return "",e}
 if lo.Sign()==0||lo.Cmp(hi)>0||p.Cmp(lo)<0||p.Cmp(hi)>0{return "",fmt.Errorf("invalid base fee bounds")}
 target:=limit/2
 if used==target{return p.String(),nil}
 distance:=target-used
 if used>target{distance=used-target}
 delta:=new(big.Int).Mul(p,new(big.Int).SetUint64(distance))
 delta.Quo(delta,new(big.Int).SetUint64(target));delta.Quo(delta,big.NewInt(8))
 next:=new(big.Int).Set(p)
 if used>target{
  if delta.Sign()==0{delta.SetInt64(1)}
  next.Add(next,delta)
 }else{next.Sub(next,delta)}
 if next.Cmp(lo)<0{next.Set(lo)}
 if next.Cmp(hi)>0{next.Set(hi)}
 return next.String(),nil
}
