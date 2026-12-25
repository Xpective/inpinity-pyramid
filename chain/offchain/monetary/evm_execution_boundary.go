package monetary

import (
 "fmt"
 "math/big"
)

// ReviewEVMExecutionBoundary checks an independently authorized, ordered
// trace for the existing no-fee, no-mint fixture profile. It does not
// authenticate a VM trace, signature, caller, or production permission.
func ReviewEVMExecutionBoundary(before EVMNativeSnapshot,changes []EVMNativeBalanceChange,trace []EVMNativeTransfer)error{
 if len(trace)>4096{return fmt.Errorf("execution trace bound")}
 if _,err:=PlanEVMNativeBalanceChanges(changes);err!=nil{return err}
 _,balances,err:=evmNativeInventory(before);if err!=nil{return err}
 policies:=map[string]EVMNativeBalanceChange{}
 after:=EVMNativeSnapshot{Supply:before.Supply,Balances:map[string]string{}}
 for a,n:=range before.Balances{after.Balances[a]=n}
 for _,c:=range changes{
  n:=balances[c.Address];if n==nil{n=new(big.Int)}
  if n.String()!=c.Before{return fmt.Errorf("stale execution balance")}
  policies[c.Address]=c
  if c.After=="0"{delete(after.Balances,c.Address)}else{after.Balances[c.Address]=c.After}
 }
 for _,v:=range trace{
  f,fok:=policies[v.From];t,tok:=policies[v.To]
  if !fok||!tok||f.Protected||t.Protected||len(v.From)!=40||len(v.To)!=40||v.From==v.To{return fmt.Errorf("execution custody boundary")}
  n,e:=evmNativeInt(v.Amount);if e!=nil||n.Sign()==0{return fmt.Errorf("execution transfer amount")}
  from:=balances[v.From];if from==nil{return fmt.Errorf("execution debit unavailable")}
  locked,_:=evmNativeInt(f.Locked)
  if new(big.Int).Sub(from,n).Cmp(locked)<0{return fmt.Errorf("execution locked balance")}
  from.Sub(from,n)
  if balances[v.To]==nil{balances[v.To]=new(big.Int)}
  balances[v.To].Add(balances[v.To],n)
 }
 return ReviewEVMNativeConservation(before,after,trace)
}
