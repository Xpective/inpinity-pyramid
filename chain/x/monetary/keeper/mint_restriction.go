package keeper
import("context";"fmt";sdk "github.com/cosmos/cosmos-sdk/types";banktypes "github.com/cosmos/cosmos-sdk/x/bank/types")
type mintTicketKey struct{}
type mintTicket struct{chain string;height int64;coins sdk.Coins;used bool}
func mintContext(ctx sdk.Context,coins sdk.Coins)sdk.Context{return ctx.WithValue(mintTicketKey{},&mintTicket{ctx.ChainID(),ctx.BlockHeight(),coins,false})}
// NativeMintRestriction protects the app bank copy, not prior DI copies.
// Private synchronous ticket is defense in depth, not a Go sandbox.
func NativeMintRestriction(chain string)banktypes.MintingRestrictionFn{
 return func(c context.Context,coins sdk.Coins)error{
  ctx:=sdk.UnwrapSDKContext(c);t,ok:=ctx.Value(mintTicketKey{}).(*mintTicket)
  if !ok||t==nil||t.used||chain==""||ctx.ChainID()!=chain||t.chain!=chain||t.height!=ctx.BlockHeight()||len(coins)!=1||!coins.IsValid()||!coins.Equal(t.coins)||(coins[0].Denom!="uinpi"&&!voucherDenom(coins[0].Denom)){return fmt.Errorf("native mint firewall: scoped issuance ticket required")}
  t.used=true;return nil
 }
}
