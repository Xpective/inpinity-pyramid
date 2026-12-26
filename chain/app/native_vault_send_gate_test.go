package app

import(
 "context"
 "crypto/sha256"
 "fmt"
 "sync/atomic"

 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Private test-only send restriction. No public permit constructor, no
// withdrawal permit and no production hook. Raw balance mutations that
// bypass SDK send restrictions remain separately prohibited/reviewed.
type vaultFundingPermitKey struct{}
type vaultFundingPermit struct{
 chain,from,to,units string
 height,time int64
 tx [32]byte
 index int
 mode sdk.ExecMode
 used atomic.Bool
}

func isReviewVault(a sdk.AccAddress)bool{
 for _,name:=range money.ProtectedVaultModuleNames(){
  if a.Equals(authtypes.NewModuleAddress(name)){return true}
 }
 return false
}

func newReviewVaultPermit(ctx sdk.Context,to sdk.AccAddress,coins sdk.Coins)*vaultFundingPermit{
 return &vaultFundingPermit{chain:ctx.ChainID(),from:string(authtypes.NewModuleAddress(money.ModuleName+"_validators")),to:string(to),units:coins.String(),
 height:ctx.BlockHeight(),time:ctx.BlockTime().UnixNano(),tx:sha256.Sum256(ctx.TxBytes()),index:ctx.TxIndex(),mode:ctx.ExecMode()}
}

func reviewVaultSendRestriction(c context.Context,from,to sdk.AccAddress,coins sdk.Coins)(sdk.AccAddress,error){
 ctx:=sdk.UnwrapSDKContext(c)
 p,has:=ctx.Value(vaultFundingPermitKey{}).(*vaultFundingPermit)
 if !isReviewVault(from)&&!isReviewVault(to)&&!has{return to,nil}
 if isReviewVault(from)||!isReviewVault(to)||!has||p==nil||
  !from.Equals(authtypes.NewModuleAddress(money.ModuleName+"_validators"))||
  len(coins)!=1||coins[0].Denom!="uinpi"||coins[0].Amount.IsNil()||!coins[0].Amount.IsPositive()||
  p.chain!=ctx.ChainID()||p.height!=ctx.BlockHeight()||p.time!=ctx.BlockTime().UnixNano()||
  p.tx!=sha256.Sum256(ctx.TxBytes())||p.index!=ctx.TxIndex()||p.mode!=sdk.ExecModeFinalize||p.mode!=ctx.ExecMode()||
  p.from!=string(from)||p.to!=string(to)||p.units!=coins.String()||!p.used.CompareAndSwap(false,true){
  return nil,fmt.Errorf("private vault transfer not authorized")
 }
 return to,nil
}
