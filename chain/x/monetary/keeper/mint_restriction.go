package keeper

import (
 "context"
 "fmt"
 "sync/atomic"

 sdk "github.com/cosmos/cosmos-sdk/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

type mintTicketKey struct{}
type mintPurpose uint8

const (
 mintNativeEmission mintPurpose = iota+1
 mintIBCVoucher
)

// Snapshot the exact denomination and integer amount, not the caller's
// mutable Coins slice or sdkmath.Int backing pointer. Tickets are private,
// transient and single-use; no ticket is persisted or granted by a Msg.
type mintTicket struct{
 chain string
 height int64
 purpose mintPurpose
 denom,units string
 used atomic.Bool
}

func validMintRequest(purpose mintPurpose,coins sdk.Coins)bool{
 if len(coins)!=1||coins[0].Amount.IsNil()||!coins.IsValid()||
  !coins[0].Amount.IsPositive()||coins[0].Amount.BigInt().BitLen()>256{return false}
 switch purpose{
 case mintNativeEmission:return coins[0].Denom=="uinpi"
 case mintIBCVoucher:return voucherDenom(coins[0].Denom)
 default:return false
 }
}

func newMintContext(ctx sdk.Context,purpose mintPurpose,coins sdk.Coins)(sdk.Context,error){
 if ctx.Context()==nil||ctx.ChainID()==""||ctx.BlockHeight()<1||!validMintRequest(purpose,coins){
  return ctx,fmt.Errorf("native mint firewall: invalid issuance request")
 }
 t:=&mintTicket{chain:ctx.ChainID(),height:ctx.BlockHeight(),purpose:purpose,
  denom:coins[0].Denom,units:coins[0].Amount.String()}
 return ctx.WithValue(mintTicketKey{},t),nil
}

// NativeMintRestriction protects the app bank copy, not prior DI copies.
// The SDK callback does NOT receive the module name. Module scoping is
// enforced separately by the monetary and IBC callers and SDK account
// permissions; this ticket is defense in depth, not a Go sandbox or a
// proof that every mint uses the restricted bank.
func NativeMintRestriction(chain string)banktypes.MintingRestrictionFn{
 return func(c context.Context,coins sdk.Coins)error{
  deny:=func()error{return fmt.Errorf("native mint firewall: scoped issuance ticket required")}
  if c==nil{return deny()}
  ctx,ok:=c.(sdk.Context)
  if !ok{ctx,ok=c.Value(sdk.SdkContextKey).(sdk.Context)}
  if !ok||ctx.Context()==nil||chain==""||ctx.ChainID()!=chain||ctx.BlockHeight()<1{return deny()}
  t,ok:=ctx.Value(mintTicketKey{}).(*mintTicket)
  if !ok||t==nil||t.chain!=chain||t.height!=ctx.BlockHeight()||!validMintRequest(t.purpose,coins)||
   t.denom!=coins[0].Denom||t.units!=coins[0].Amount.String(){return deny()}
  if !t.used.CompareAndSwap(false,true){return deny()}
  return nil
 }
}
