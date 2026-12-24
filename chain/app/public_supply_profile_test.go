package app

import (
 "context"
 "fmt"

 authmodulev1 "cosmossdk.io/api/cosmos/auth/module/v1"
 "cosmossdk.io/depinject"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/keeper"
 policy "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

// Compiled only by go test. Copy the ordinary DI permission lists rather
// than mutate globals or expose a CLI/app.toml switch. The extra module
// account is available only in the independently constructed test app.
func publicSupplyFixtureConfig()depinject.Config{
 permissions:=append([]*authmodulev1.ModuleAccountPermission{},moduleAccPerms...)
 permissions=append(permissions,&authmodulev1.ModuleAccountPermission{Account:factory.ModuleName,Permissions:[]string{authtypes.Minter,authtypes.Burner}})
 blocked:=append(append([]string{},blockAccAddrs...),factory.ModuleName)
 return withModuleBasics(composeAppConfig(permissions,blocked,false))
}

// SDK module permissions alone are not denom-scoped. This independent
// test-only wrapper restricts the factory's actual BankKeeper port to one
// canonical PITRONE denomination and fixture network. The keeper also
// applies its per-operation actor/direction scope. Other SDK modules'
// existing bank copies are not covered by this adapter.
type publicSupplyFixtureBank struct{
 factory.Bank
 denom,chain string
}
func(b publicSupplyFixtureBank) guard(ctx context.Context,module string,coins sdk.Coins)error{
 sc:=sdk.UnwrapSDKContext(ctx)
 if sc.ChainID()!=b.chain||sc.BlockHeight()<=0||module!=factory.ModuleName||
  len(coins)!=1||coins[0].Denom!=b.denom||!coins[0].IsValid()||!coins[0].IsPositive(){
  return fmt.Errorf("private public supply bank scope")
 }
 return nil
}
func(b publicSupplyFixtureBank) MintCoins(ctx context.Context,m string,c sdk.Coins)error{
 if e:=b.guard(ctx,m,c);e!=nil{return e};return b.Bank.MintCoins(ctx,m,c)
}
func(b publicSupplyFixtureBank) BurnCoins(ctx context.Context,m string,c sdk.Coins)error{
 if e:=b.guard(ctx,m,c);e!=nil{return e};return b.Bank.BurnCoins(ctx,m,c)
}
func(b publicSupplyFixtureBank) SendCoinsFromModuleToAccount(ctx context.Context,m string,to sdk.AccAddress,c sdk.Coins)error{
 if e:=b.guard(ctx,m,c);e!=nil{return e};return b.Bank.SendCoinsFromModuleToAccount(ctx,m,to,c)
}
func(b publicSupplyFixtureBank) SendCoinsFromAccountToModule(ctx context.Context,from sdk.AccAddress,m string,c sdk.Coins)error{
 if e:=b.guard(ctx,m,c);e!=nil{return e};return b.Bank.SendCoinsFromAccountToModule(ctx,from,m,c)
}
func newPublicSupplyFixtureBank(a *App,owner string)publicSupplyFixtureBank{
 denom,e:=policy.Denom(owner,"pitrone");if e!=nil{panic(e)}
 scoped:=publicSupplyFixtureBank{denom:denom,chain:restoreChain}
 scoped.Bank=a.BankKeeper.WithMintCoinsRestriction(func(ctx context.Context,coins sdk.Coins)error{
  return scoped.guard(ctx,factory.ModuleName,coins)
 })
 return scoped
}
