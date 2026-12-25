package monetary

import (
 "fmt"
 "math/big"
 "strings"
)

// NativeSupplyChange represents exactly one independently expected native
// mint or burn. SourcePin references separately authenticated issuance or
// burn evidence; a hash is not itself proof of authority. No bank writes.
type NativeSupplyChange struct {
 Kind, Account, Units, SourcePin string
}

func validateNativeSupplyChange(c NativeSupplyChange) error {
 if (c.Kind!="mint"&&c.Kind!="burn")||!evmNativeAddress.MatchString(c.Account)||c.Account==strings.Repeat("0",len(c.Account))||!validCheckpointHash(c.SourcePin){
  return fmt.Errorf("native supply change identity")
 }
 n,err:=evmNativeInt(c.Units);if err!=nil||n.Sign()==0{return fmt.Errorf("native supply change amount")}
 return nil
}

// ApplySupplyChange is atomic in the existing single-threaded review
// index. Both supply and the touched account must match the declared delta;
// burns cannot consume backing of open claims. Fees remain ordinary sends.
// This does not enforce issuance schedule, burn authorization or cap.
func (x *NativeCustodyReviewIndex) ApplySupplyChange(supply string,c NativeSupplyChange,observed map[string]string)error{
 if x==nil||x.balances==nil||len(observed)!=1{return fmt.Errorf("native supply observation scope")}
 if err:=validateNativeSupplyChange(c);err!=nil{return err}
 n,_:=evmNativeInt(c.Units)
 total,err:=evmNativeInt(x.supply);if err!=nil{return err}
 balance:=new(big.Int);if old:=x.balances[c.Account];old!=nil{balance.Set(old)}
 _,had:=x.balances[c.Account]
 if c.Kind=="mint"{total.Add(total,n);balance.Add(balance,n)}else{total.Sub(total,n);balance.Sub(balance,n)}
 if total.Sign()<0||balance.Sign()<0||total.BitLen()>256||balance.BitLen()>256{return fmt.Errorf("native supply delta bound")}
 if owed:=x.owed[c.Account];owed!=nil&&balance.Cmp(owed)<0{return fmt.Errorf("native burn underfunds custody")}
 actual,err:=evmNativeInt(observed[c.Account]);if err!=nil||actual.Cmp(balance)!=0||supply!=total.String(){return fmt.Errorf("native supply delta mismatch")}
 if !had&&balance.Sign()>0&&len(x.balances)>=100000{return fmt.Errorf("native supply inventory bound")}
 if balance.Sign()==0{delete(x.balances,c.Account)}else{x.balances[c.Account]=balance}
 x.supply=supply
 return nil
}
