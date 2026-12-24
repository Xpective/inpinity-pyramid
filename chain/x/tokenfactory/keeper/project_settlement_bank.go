package keeper

import (
 "context"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// A per-operation mutation port, deliberately not a full Bank interface.
// It is created only after the actual registered record and policy plan
// have been checked. The underlying bank must still enforce its own
// module-account permissions; this does not install any permissions.
type projectSettlementBank struct{
 bank Bank
 denom string
 actor sdk.AccAddress
 action string
}

func(b projectSettlementBank) guard(module string,coins sdk.Coins,action string)error{
 if b.bank==nil||module!=ModuleName||b.action!=action||len(b.actor)!=20||
  b.actor.Equals(authtypes.NewModuleAddress(ModuleName))||b.denom==lock.NativeDenom||
  len(coins)!=1||coins[0].Denom!=b.denom||!coins[0].IsValid()||!coins[0].IsPositive(){
  return fmt.Errorf("project settlement bank scope")
 }
 return nil
}
func(b projectSettlementBank) MintCoins(ctx context.Context,module string,coins sdk.Coins)error{
 if e:=b.guard(module,coins,"mint");e!=nil{return e}
 return b.bank.MintCoins(ctx,module,coins)
}
func(b projectSettlementBank) BurnCoins(ctx context.Context,module string,coins sdk.Coins)error{
 if e:=b.guard(module,coins,"burn");e!=nil{return e}
 return b.bank.BurnCoins(ctx,module,coins)
}
func(b projectSettlementBank) SendCoinsFromModuleToAccount(ctx context.Context,module string,to sdk.AccAddress,coins sdk.Coins)error{
 if e:=b.guard(module,coins,"mint");e!=nil{return e}
 if !b.actor.Equals(to){return fmt.Errorf("project settlement recipient mismatch")}
 return b.bank.SendCoinsFromModuleToAccount(ctx,module,to,coins)
}
func(b projectSettlementBank) SendCoinsFromAccountToModule(ctx context.Context,from sdk.AccAddress,module string,coins sdk.Coins)error{
 if e:=b.guard(module,coins,"burn");e!=nil{return e}
 if !b.actor.Equals(from){return fmt.Errorf("project settlement holder mismatch")}
 return b.bank.SendCoinsFromAccountToModule(ctx,from,module,coins)
}
