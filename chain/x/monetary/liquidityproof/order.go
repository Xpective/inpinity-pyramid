package liquidityproof

import (
 "bytes"
 "encoding/json"
 "fmt"
 "math/big"
 "regexp"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

var ownerPattern=regexp.MustCompile("^[0-9a-f]{40}$")

type OrderEvidence struct {
 Order, Signature, Receipt, NextNonce Value
}

// VerifyOrder checks a latest-order fixture receipt and nonce against a
// separately authenticated committed root. It does NOT prove transaction
// inclusion, prior bank debits, consensus wallet authorization or causality.
func VerifyOrder(root []byte,expected monetary.LiquidityOrderIdentity,registeredKey,orderID string,
 expectedNonce,ordinal uint64,e OrderEvidence)(monetary.LiquidityBuyReview,error){
 var empty monetary.LiquidityBuyReview
 if !ownerPattern.MatchString(expected.Owner)||!hashPattern.MatchString(orderID)||
 expected.PoolID!=Pool||expected.BaseDenom!=Base||expected.QuoteDenom!=Quote{return empty,fmt.Errorf("order evidence identity")}
 for _,row:=range []struct{key string;v Value;limit int}{
  {"liquidity/order/"+orderID,e.Order,4096},
  {"liquidity/order-signature/"+orderID,e.Signature,256},
  {"liquidity/receipt/"+orderID,e.Receipt,8192},
  {"liquidity/order-nonce/"+expected.Owner,e.NextNonce,32},
 }{if err:=membership(root,Store,[]byte(row.key),row.v,row.limit);err!=nil{return empty,err}}
 var o monetary.LiquidityOrder
 var sig string
 var r monetary.LiquidityBuyReview
 var nonce uint64
 for _,row:=range []struct{raw []byte;v any}{
  {e.Order.Value,&o},{e.Signature.Value,&sig},{e.Receipt.Value,&r},{e.NextNonce.Value,&nonce},
 }{
  if err:=json.Unmarshal(row.raw,row.v);err!=nil{return empty,err}
  raw,err:=json.Marshal(row.v);if err!=nil||!bytes.Equal(raw,row.raw){return empty,fmt.Errorf("noncanonical order record")}
 }
 id,next,err:=monetary.VerifyLiquidityOrder(o,sig,registeredKey,expected,expectedNonce,ordinal)
 if err!=nil{return empty,err}
 if id!=orderID||next!=nonce||r.Budget.Ordinal!=ordinal||r.Rate>o.MaxRate||
 (o.MaxRate!=0&&r.Rate==0&&!o.AllowNormalFallback){return empty,fmt.Errorf("receipt authorization mismatch")}
 vals:=[]*big.Int{}
 for _,v:=range []string{r.Output,r.PoolOutput,r.VaultOutput,r.ProtocolFee,o.MinimumOutput,o.Input}{
  n,ok:=new(big.Int).SetString(v,10)
  if !ok||n.Sign()<0||n.BitLen()>256||n.String()!=v{return empty,fmt.Errorf("invalid receipt amount")}
  vals=append(vals,n)
 }
 fee:=new(big.Int).Quo(new(big.Int).Mul(vals[5],big.NewInt(5)),big.NewInt(10000))
 if vals[0].Cmp(vals[4])<0||new(big.Int).Add(vals[1],vals[2]).Cmp(vals[0])!=0||fee.Cmp(vals[3])!=0||
 (r.Rate==0&&vals[2].Sign()!=0)||(r.Rate!=0&&vals[2].Sign()==0){return empty,fmt.Errorf("receipt amount mismatch")}
 switch r.Rate{case 0,3141,10000,16180,31410:default:return empty,fmt.Errorf("invalid receipt tier")}
 return r,nil
}
