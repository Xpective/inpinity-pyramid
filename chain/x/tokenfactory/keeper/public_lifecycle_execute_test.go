package keeper

import (
 "encoding/hex"
 "testing"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

// Exercise actual SDK cache settlement using the existing simulated bank,
// not the real BankKeeper module-account permissions.
func TestPublicProjectSettlementFirewall(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,_,ctx,_:=open(t,db)
 b.put(ctx,"supply/uinpi",sdkmath.NewInt(99))
 r,e:=policy.Create(hex.EncodeToString(alice),"pitrone","1000",6,policy.CreatorView{ClaimOwner:hex.EncodeToString(alice)});require.NoError(t,e)
 plan,e:=policy.PreviewPublicLifecycle(r,r.Creator,"active",r.Creator,"mint","1000","0","0");require.NoError(t,e)
 child,_:=ctx.CacheContext()
 require.NoError(t,k.settlePublicPlan(child,alice,plan))
 require.Equal(t,"1000",b.GetSupply(child,denom).Amount.String())
 require.True(t,b.GetSupply(ctx,denom).IsZero())
 bad:=plan;bad.Next.Denom="uinpi"
 require.Error(t,k.settlePublicPlan(ctx,alice,bad))
 b.fail=true
 failed,_:=ctx.CacheContext()
 require.Error(t,k.settlePublicPlan(failed,alice,plan))
 require.True(t,b.GetSupply(ctx,denom).IsZero())
 b.fail=false
 cache,publish:=ctx.CacheContext()
 require.NoError(t,k.settlePublicPlan(cache,alice,plan));publish()
 burn,e:=policy.PreviewPublicLifecycle(plan.Next,r.Creator,"active",r.Creator,"burn","100","1000","1000");require.NoError(t,e)
 cache,publish=ctx.CacheContext()
 require.NoError(t,k.settlePublicPlan(cache,alice,burn));publish()
 require.Equal(t,"900",b.GetSupply(ctx,denom).Amount.String())
 require.Equal(t,"99",b.GetSupply(ctx,"uinpi").Amount.String())
 require.True(t,k.moduleBalance(ctx,denom).IsZero())
}


func TestPublicProjectScopedMutationPort(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 _,b,_,ctx,_:=open(t,db)
 b.put(ctx,"supply/uinpi",sdkmath.NewInt(99))
 mint:=projectSettlementBank{bank:b,denom:denom,actor:alice,action:"mint"}
 burn:=projectSettlementBank{bank:b,denom:denom,actor:alice,action:"burn"}
 coin:=sdk.NewCoins(sdk.NewInt64Coin(denom,100))
 native:=sdk.NewCoins(sdk.NewInt64Coin("uinpi",1))
 foreign:=sdk.NewCoins(sdk.NewInt64Coin("factory/"+hex.EncodeToString(bob)+"/nova",1))
 require.Error(t,mint.MintCoins(ctx,ModuleName,native))
 require.Error(t,mint.MintCoins(ctx,ModuleName,foreign))
 require.Error(t,mint.MintCoins(ctx,"mint",coin))
 require.Error(t,mint.MintCoins(ctx,ModuleName,coin.Add(native...)))
 require.Error(t,mint.BurnCoins(ctx,ModuleName,coin))
 require.Error(t,burn.MintCoins(ctx,ModuleName,coin))
 require.Error(t,mint.SendCoinsFromModuleToAccount(ctx,ModuleName,bob,coin))
 require.Error(t,burn.SendCoinsFromAccountToModule(ctx,bob,ModuleName,coin))
 require.True(t,b.GetSupply(ctx,denom).IsZero())
 require.Equal(t,"99",b.GetSupply(ctx,"uinpi").Amount.String())
 child,publish:=ctx.CacheContext()
 require.NoError(t,mint.MintCoins(child,ModuleName,coin))
 require.NoError(t,mint.SendCoinsFromModuleToAccount(child,ModuleName,alice,coin))
 require.NoError(t,burn.SendCoinsFromAccountToModule(child,alice,ModuleName,coin))
 require.NoError(t,burn.BurnCoins(child,ModuleName,coin))
 publish()
 require.True(t,b.GetSupply(ctx,denom).IsZero())
 require.Equal(t,"99",b.GetSupply(ctx,"uinpi").Amount.String())
}
