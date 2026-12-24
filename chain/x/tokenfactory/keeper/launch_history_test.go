package keeper

import (
 "encoding/hex"
 "encoding/json"
 "fmt"
 "testing"

 dbm "github.com/cosmos/cosmos-db"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

// Only the synthetic authority admits both distinct charters here.
// Production multi-project authority is not inferred from this fixture.
type multiLaunchAuthority struct{}
func(multiLaunchAuthority) ReviewTokenAuthority(ctx sdk.Context,_ escrow.Keeper,actor sdk.AccAddress,project,d string)(creator.TokenAuthorityReview,error){
 id:=hex.EncodeToString(actor)
 slot:=uint64(2)
 if project=="nova"{slot=3}else if project!="pitrone"{return creator.TokenAuthorityReview{},fmt.Errorf("unknown test project")}
 if !actor.Equals(alice)||d!="factory/"+id+"/"+project{return creator.TokenAuthorityReview{},fmt.Errorf("wrong test charter")}
 return creator.TokenAuthorityReview{ChainID:ctx.ChainID(),Root:creator.AssetRoot,Project:project,Owner:id,Denom:d,Cap:"1000000000000",Slot:slot,Decimals:6,Height:ctx.BlockHeight()},nil
}

func TestFactoryLaunchHistoryAndAccess(t *testing.T){
 dir:=t.TempDir();db,e:=dbm.NewGoLevelDB("launch",dir,nil);require.NoError(t,e)
 k,_,_,ctx,ms:=open(t,db)
 k.authority=multiLaunchAuthority{}
 h,e:=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Empty(t,h.Registrations)
 require.NoError(t,k.ReviewNextLaunch(ctx,alice,true,true))
 require.Error(t,k.ReviewNextLaunch(ctx,alice,false,true))
 require.Error(t,k.ReviewNextLaunch(ctx,alice,true,false))
 first,e:=k.Register(ctx,alice,operation(1),"pitrone","pitrone");require.NoError(t,e)
 require.Error(t,k.ReviewNextLaunch(ctx,alice,true,true))
 // The old Register path still delegates to its host-supplied authority.
 // This second synthetic registration exercises a multi-record database;
 // it does NOT prove the new admission review is wired to Register.
 second,e:=k.Register(ctx,alice,operation(2),"nova","nova");require.NoError(t,e)
 _,e=k.Execute(ctx,alice,operation(3),denom,"close","");require.NoError(t,e)
 h,e=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Len(t,h.Registrations,2)
 require.Equal(t,second.Record.Denom,h.Registrations[0].State.Record.Denom)
 require.Equal(t,first.Record.Denom,h.Registrations[1].State.Record.Denom)
 require.True(t,h.Registrations[1].State.Record.MintClosed)
 require.Equal(t,operation(1),h.Registrations[1].Registration.Operation)
 other,e:=k.ReviewLaunchHistory(ctx,bob);require.NoError(t,e);require.Empty(t,other.Registrations)
 require.NoError(t,k.ReviewNextLaunch(ctx,bob,true,true))
 require.Error(t,k.ReviewNextLaunch(ctx,alice,true,true))
 for _,fault:=range []string{"missing receipt","missing record","duplicate receipt","bad actor","unknown key"}{
  child,_:=ctx.CacheContext();kv:=child.KVStore(k.key)
  switch fault{
  case "missing receipt":kv.Delete(receiptKey(operation(1)))
  case "missing record":kv.Delete(recordKey(denom))
  case "duplicate receipt":
   duplicate:=h.Registrations[1].Registration;duplicate.Operation=operation(4)
   raw,e:=json.Marshal(duplicate);require.NoError(t,e);kv.Set(receiptKey(operation(4)),raw)
  case "bad actor":
   bad:=h.Registrations[1].Registration;bad.Actor=hex.EncodeToString(bob)
   raw,e:=json.Marshal(bad);require.NoError(t,e);kv.Set(receiptKey(operation(1)),raw)
  case "unknown key":kv.Set([]byte("unexpected"),[]byte("1"))
  }
  _,e=k.ReviewLaunchHistory(child,bob);require.Error(t,e,fault)
  require.Error(t,k.ReviewNextLaunch(child,bob,true,true))
 }
 same,e:=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Equal(t,h,same)
 commit:=ms.Commit();require.NoError(t,db.Close())
 db,e=dbm.NewGoLevelDB("launch",dir,nil);require.NoError(t,e);defer db.Close()
 k,_,_,ctx,ms=open(t,db);require.Equal(t,commit,ms.LastCommitID())
 ctx=ctx.WithBlockHeight(2)
 got,e:=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Equal(t,h,got)
 require.Error(t,k.ReviewNextLaunch(ctx,alice,true,true))
 _,e=k.ReviewLaunchHistory(ctx.WithChainID("wrong"),alice);require.Error(t,e)
}


// A factory registration nested in a caller-owned transaction cache is
// visible only to that cache until publication. Discarding the outer cache
// must discard both the record and its lifetime registration receipt.
// This is the existing claim-linked fixture, not public launch admission
// or a bank-backed funding allocation consumption test.
func TestFactoryOuterLaunchCacheAndRecovery(t *testing.T) {
 dir:=t.TempDir()
 db,e:=dbm.NewGoLevelDB("atomic-launch",dir,nil);require.NoError(t,e)
 k,b,_,ctx,ms:=open(t,db)
 before,e:=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Empty(t,before.Registrations)
 id:=operation(41)
 abandoned,_:=ctx.CacheContext()
 staged,e:=k.Register(abandoned,alice,id,"pitrone","pitrone");require.NoError(t,e)
 got,e:=k.ReviewLaunchHistory(abandoned,alice);require.NoError(t,e);require.Len(t,got.Registrations,1)
 require.Equal(t,staged,got.Registrations[0].State)
 _,e=k.Operation(abandoned,id);require.NoError(t,e)
 // Simulate a later stage failing: do not publish the outer cache.
 _,e=k.State(ctx,denom);require.Error(t,e)
 _,e=k.Operation(ctx,id);require.Error(t,e)
 got,e=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Equal(t,before,got)
 require.True(t,b.GetSupply(ctx,denom).IsZero())

 outer,publish:=ctx.CacheContext()
 registered,e:=k.Register(outer,alice,id,"pitrone","pitrone");require.NoError(t,e)
 require.Equal(t,staged,registered)
 _,e=k.Register(outer,alice,id,"pitrone","pitrone");require.Error(t,e)
 _,e=k.Operation(ctx,id);require.Error(t,e)
 publish()
 after,e:=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Len(t,after.Registrations,1)
 require.Equal(t,id,after.Registrations[0].Registration.Operation)
 require.True(t,b.GetSupply(ctx,denom).IsZero())
 commit:=ms.Commit();require.NoError(t,db.Close())

 db,e=dbm.NewGoLevelDB("atomic-launch",dir,nil);require.NoError(t,e);defer db.Close()
 k,b,_,ctx,ms=open(t,db);require.Equal(t,commit,ms.LastCommitID())
 ctx=ctx.WithBlockHeight(2)
 recovered,e:=k.ReviewLaunchHistory(ctx,alice);require.NoError(t,e);require.Equal(t,after,recovered)
 _,e=k.Register(ctx,alice,id,"pitrone","pitrone");require.Error(t,e)
 _,e=k.Register(ctx,alice,operation(42),"pitrone","pitrone");require.Error(t,e)
 require.Error(t,k.ReviewNextLaunch(ctx,alice,true,true))
 require.True(t,b.GetSupply(ctx,denom).IsZero())
}
