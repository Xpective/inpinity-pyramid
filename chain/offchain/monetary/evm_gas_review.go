package monetary

import (
 "fmt"
 "math/big"
)

// EVMGasQuote describes a fixed-price, fee-transfer-only rehearsal.
// No base fee burn, refunds from opcodes, fee market or authorization.
type EVMGasQuote struct{ Maximum, Charged, Unused string }

func ReviewEVMGasQuote(limit,used uint64,price string)(EVMGasQuote,error){
 if limit==0||used==0||used>limit{return EVMGasQuote{},fmt.Errorf("invalid gas use")}
 n,e:=evmNativeInt(price);if e!=nil||n.Sign()<=0{return EVMGasQuote{},fmt.Errorf("invalid gas price")}
 max:=new(big.Int).Mul(n,new(big.Int).SetUint64(limit))
 if max.BitLen()>256{return EVMGasQuote{},fmt.Errorf("gas fee overflow")}
 charged:=new(big.Int).Mul(n,new(big.Int).SetUint64(used))
 return EVMGasQuote{max.String(),charged.String(),new(big.Int).Sub(max,charged).String()},nil
}
