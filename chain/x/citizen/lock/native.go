package lock

import (
 "encoding/binary"
 "fmt"
 "math/big"
)

const NativeDenom = "uinpi"
const NativeDepositUnits = "1000000000000000000000"
const NativeHistoryLimit = 4096

// NativeHistory decodes the isolated fixed-deposit history. The whole-unit
// model is used only for eligibility; native bank amounts never use uint64.
func NativeHistory(owner string, raw []byte, now int64) (History, Balance, error) {
 h := History{Owner:owner, Budget:Minimum}
 if len(raw)%8 != 0 || len(raw)/8 > NativeHistoryLimit {return History{}, Balance{}, fmt.Errorf("invalid native history length")}
 for i:=0;i<len(raw)/8;i++ {
  at:=int64(binary.BigEndian.Uint64(raw[i*8:]))
  if at<=0 || at>now || (i>0 && at<h.Events[i-1].At) {return History{}, Balance{}, fmt.Errorf("invalid native history time")}
  if i%2==1 && at-h.Events[i-1].At<Year {return History{}, Balance{}, fmt.Errorf("premature historical refund")}
  h.Events=append(h.Events, Event{At:at,Purpose:Citizen,Amount:Minimum,Release:i%2==1})
 }
 b,e:=Replay(h,now);if e!=nil{return History{},Balance{},e};return h,b,nil
}

type NativeBalances struct{ Owner,Vault,Supply string }
func nativeAmount(s string)(*big.Int,error){
 if len(s)==0||len(s)>78||(len(s)>1&&s[0]=='0'){return nil,fmt.Errorf("invalid native amount")}
 for _,c:=range s{if c<'0'||c>'9'{return nil,fmt.Errorf("invalid native amount")}}
 n,ok:=new(big.Int).SetString(s,10);if !ok||n.BitLen()>256{return nil,fmt.Errorf("invalid native amount")};return n,nil
}
// CheckNativeDelta checks the exact fixed principal movement. Existing
// excess balance is preserved; no mint/burn or third-party refund implied.
func CheckNativeDelta(before,after NativeBalances,refund bool)error{
 parse:=func(b NativeBalances)([3]*big.Int,error){
  var out [3]*big.Int
  for i,s:=range []string{b.Owner,b.Vault,b.Supply}{n,e:=nativeAmount(s);if e!=nil{return out,e};out[i]=n}
  if new(big.Int).Add(out[0],out[1]).Cmp(out[2])>0{return out,fmt.Errorf("native balance coverage")};return out,nil
 }
 b,e:=parse(before);if e!=nil{return e};a,e:=parse(after);if e!=nil{return e}
 n,_:=nativeAmount(NativeDepositUnits);if refund{n.Neg(n)}
 if b[2].Cmp(a[2])!=0||new(big.Int).Sub(b[0],n).Cmp(a[0])!=0||new(big.Int).Add(b[1],n).Cmp(a[1])!=0{return fmt.Errorf("native principal delta mismatch")};return nil
}
