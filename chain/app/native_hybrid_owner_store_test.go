package app

import(
 "encoding/hex"
 "fmt"
 "testing"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

const hybridOwnerFixtureKey="liquidity/hybrid-owner-book/review/v1"

// Real SDK BankKeeper on the existing SYNTHETIC denomination and fixed
// vault account. All payments and book/budget updates share one cache.
// Only used by the private test. No public admission, signer, LP lock,
// native uinpi authority or production owning-reader is installed.
func exerciseHybridOwnerBook(t *testing.T,ctx sdk.Context,k nativeFixtureLedger,owner sdk.AccAddress,p monetary.LiquidityBudgetPolicy,budget monetary.LiquidityBudgetState,policyPin string)monetary.HybridOwnerBook{
 t.Helper()
 vault:=nativeFixtureAddress("hybrid-vault")
 custody:=hex.EncodeToString(vault)
 require.NoError(t,nativeFixtureWrite(ctx,k.Key,[]byte(hybridOwnerFixtureKey),monetary.NewHybridOwnerBook(policyPin,custody)))
 claim:=monetary.NativeCustodyClaim{ID:"liquidity/private-owner-claim",Module:"liquidity",Custody:custody,Owner:hex.EncodeToString(owner),Units:"7"}
 action:=func(kind string,c monetary.NativeCustodyClaim,n string,op int)monetary.NativeHybridEntitlementAction{return monetary.NativeHybridEntitlementAction{Kind:kind,Claim:c,Units:n,EvidencePin:fmt.Sprintf("%064x",op)}}
 apply:=func(parent sdk.Context,act monetary.NativeHybridEntitlementAction,fail bool)error{
  cache,write:=parent.CacheContext()
  var book monetary.HybridOwnerBook
  var s monetary.LiquidityBudgetState
  if e:=nativeFixtureRead(cache,k.Key,[]byte(hybridOwnerFixtureKey),&book);e!=nil{return e}
  if e:=nativeFixtureRead(cache,k.Key,[]byte("liquidity/budget"),&s);e!=nil{return e}
  before:=reviewBalance(cache,k,vault,nativeFixtureDenom)
  ownerBefore:=reviewBalance(cache,k,owner,nativeFixtureDenom)
  supply:=k.Bank.GetSupply(cache,nativeFixtureDenom).Amount
  next,updated,e:=monetary.PlanHybridOwnerAction(book,policyPin,custody,p,s,before.String(),act);if e!=nil{return e}
  if act.Claim.Owner!=hex.EncodeToString(owner){return fmt.Errorf("fixture owner mismatch")}
  if act.Kind=="settle"{
   n:=reviewAmount(act.Units)
   if e=k.Bank.SendCoins(cache,vault,owner,reviewCoin(nativeFixtureDenom,n));e!=nil{return e}
   ownerBefore=ownerBefore.Add(n)
  }
  if fail{return fmt.Errorf("injected late owner settlement failure")}
  if !reviewBalance(cache,k,owner,nativeFixtureDenom).Equal(ownerBefore)||!k.Bank.GetSupply(cache,nativeFixtureDenom).Amount.Equal(supply){return fmt.Errorf("owner bank delta")}
  if _,e=monetary.ReviewHybridOwnerBook(next,policyPin,custody,p,updated,reviewBalance(cache,k,vault,nativeFixtureDenom).String());e!=nil{return e}
  if e=nativeFixtureWrite(cache,k.Key,[]byte(hybridOwnerFixtureKey),next);e!=nil{return e}
  if e=nativeFixtureWrite(cache,k.Key,[]byte("liquidity/budget"),updated);e!=nil{return e}
  write();return nil
 }
 read:=func(parent sdk.Context)monetary.HybridOwnerBook{var b monetary.HybridOwnerBook;require.NoError(t,nativeFixtureRead(parent,k.Key,[]byte(hybridOwnerFixtureKey),&b));return b}
 require.NoError(t,apply(ctx,action("reserve",claim,"7",1),false))
 opened:=read(ctx)
 require.Len(t,opened.Rows,1);require.Equal(t,"open",opened.Rows[0].Status)
 require.Error(t,apply(ctx,action("reserve",claim,"7",2),false));require.Equal(t,opened,read(ctx))
 // Test actual partial/full payouts on a discarded branch so the
 // pre-existing liquidity trade and funding test remains unchanged.
 branch,_:=ctx.CacheContext()
 ownerBefore:=reviewBalance(branch,k,owner,nativeFixtureDenom)
 vaultBefore:=reviewBalance(branch,k,vault,nativeFixtureDenom)
 require.Error(t,apply(branch,action("settle",claim,"4",2),true))
 require.Equal(t,opened,read(branch));require.Equal(t,ownerBefore,reviewBalance(branch,k,owner,nativeFixtureDenom));require.Equal(t,vaultBefore,reviewBalance(branch,k,vault,nativeFixtureDenom))
 require.NoError(t,apply(branch,action("settle",claim,"4",2),false))
 remaining:=claim;remaining.Units="3"
 require.Error(t,apply(branch,action("settle",remaining,"3",2),false))
 require.NoError(t,apply(branch,action("settle",remaining,"3",3),false))
 paid:=read(branch);require.Equal(t,"paid",paid.Rows[0].Status)
 require.Equal(t,ownerBefore.AddRaw(7),reviewBalance(branch,k,owner,nativeFixtureDenom))
 require.Equal(t,vaultBefore.SubRaw(7),reviewBalance(branch,k,vault,nativeFixtureDenom))
 require.Equal(t,opened,read(ctx));require.Equal(t,vaultBefore,reviewBalance(ctx,k,vault,nativeFixtureDenom))
 // Commit the release tombstone (no bank movement) in the existing
 // actual SDK recovery fixture. Replay must remain rejected after restore.
 require.NoError(t,apply(ctx,action("release",claim,"7",4),false))
 closed:=read(ctx);require.Equal(t,"released",closed.Rows[0].Status)
 require.Error(t,apply(ctx,action("reserve",claim,"7",5),false))
 var unchanged monetary.LiquidityBudgetState
 require.NoError(t,nativeFixtureRead(ctx,k.Key,[]byte("liquidity/budget"),&unchanged));require.Equal(t,budget,unchanged)
 return closed
}
