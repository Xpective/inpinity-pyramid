package keeper

import(
 "context"
 "fmt"
 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

// HistoricalStaking is the actual SDK staking Slash method. Its return
// value covers only the validator's residual burn, not earlier burns
// from unbonding delegations or redelegations.
type HistoricalStaking interface{
 Slash(context.Context,sdk.ConsAddress,int64,int64,sdkmath.LegacyDec)(sdkmath.Int,error)
}
type SlashAccounting struct{
 Total,ValidatorResidual,OtherStake sdkmath.Int
}

// ApplyHistoricalSlash is a privileged adapter, never a public slash
// request. Caller must authenticate the evidence and operation ID and
// resolve the current consensus address. Only this fixed SDK operation
// may execute inside the cache; no arbitrary supply reconciliation.
func(k Keeper) ApplyHistoricalSlash(ctx sdk.Context,id string,staking HistoricalStaking,
 addr sdk.ConsAddress,infraction,power int64,factor sdkmath.LegacyDec)(SlashAccounting,error){
 result:=SlashAccounting{sdkmath.ZeroInt(),sdkmath.ZeroInt(),sdkmath.ZeroInt()}
 if staking==nil||len(addr)!=20||infraction<1||infraction>=ctx.BlockHeight()||power<=0||
 factor.IsNil()||!factor.IsPositive()||factor.GT(sdkmath.LegacyOneDec()){
  return result,fmt.Errorf("invalid historical slash inputs")
 }
 residual:=sdkmath.ZeroInt()
 total,err:=k.applyBurn(ctx,"staking-historical",id,func(c sdk.Context)(sdkmath.Int,error){
  supply:=k.bank.GetSupply(c,k.config.Denom).Amount
  pools:=k.balance(c,stakingtypes.BondedPoolName).Add(k.balance(c,stakingtypes.NotBondedPoolName))
  component,err:=staking.Slash(c,addr,infraction,power,factor)
  if err!=nil{return sdkmath.ZeroInt(),err}
  delta:=supply.Sub(k.bank.GetSupply(c,k.config.Denom).Amount)
  poolDelta:=pools.Sub(k.balance(c,stakingtypes.BondedPoolName).Add(k.balance(c,stakingtypes.NotBondedPoolName)))
  if component.IsNil()||component.IsNegative()||delta.IsNegative()||!delta.Equal(poolDelta)||component.GT(delta){
   return sdkmath.ZeroInt(),fmt.Errorf("historical slash pool and supply mismatch")
  }
  residual=component
  return delta,nil
 })
 if err!=nil{return result,err}
 return SlashAccounting{total,residual,total.Sub(residual)},nil
}
