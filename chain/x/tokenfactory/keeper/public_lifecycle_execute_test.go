package keeper

import (
 "encoding/hex"
 "testing"

 sdkmath "cosmossdk.io/math"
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
