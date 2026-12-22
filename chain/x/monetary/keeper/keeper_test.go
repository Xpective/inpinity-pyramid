package keeper

import (
 "context"
 "fmt"
 "strings"
 "testing"

 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/store/v2"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Fake bank is backed by the SAME SDK multistore cache. Real BankKeeper
// execution remains covered by chain/app/native_monetary_test.go.
// This fixture separately exercises the proposed new module names.
type fixtureBank struct{key *storetypes.KVStoreKey;failBurn bool}
func (b fixtureBank) read(ctx context.Context,key string)sdkmath.Int{
 v:=sdk.UnwrapSDKContext(ctx).KVStore(b.key).Get([]byte(key))
 if v==nil{return sdkmath.ZeroInt()}
 n,ok:=sdkmath.NewIntFromString(string(v));if !ok{panic("bad fixture")};return n
}
func (b fixtureBank) write(ctx context.Context,key string,n sdkmath.Int){
 sdk.UnwrapSDKContext(ctx).KVStore(b.key).Set([]byte(key),[]byte(n.String()))
}
func bankKey(name string)string{return "balance/"+authtypes.NewModuleAddress(name).String()}
func (b fixtureBank) GetBalance(ctx context.Context,addr sdk.AccAddress,denom string)sdk.Coin{
 return sdk.NewCoin(denom,b.read(ctx,"balance/"+addr.String()))
}
func (b fixtureBank) GetSupply(ctx context.Context,denom string)sdk.Coin{return sdk.NewCoin(denom,b.read(ctx,"supply"))}
func (b fixtureBank) MintCoins(ctx context.Context,module string,c sdk.Coins)error{
 if module!=ModuleName{return fmt.Errorf("wrong minter")}
 n:=c.AmountOf("uinpi")
 b.write(ctx,bankKey(module),b.read(ctx,bankKey(module)).Add(n));b.write(ctx,"supply",b.read(ctx,"supply").Add(n));return nil
}
func (b fixtureBank) BurnCoins(ctx context.Context,module string,c sdk.Coins)error{
 n:=c.AmountOf("uinpi");v:=b.read(ctx,bankKey(module))
 if b.failBurn||module!=ModuleName||v.LT(n){return fmt.Errorf("burn failure")}
 b.write(ctx,bankKey(module),v.Sub(n));b.write(ctx,"supply",b.read(ctx,"supply").Sub(n));return nil
}
func (b fixtureBank) SendCoinsFromModuleToModule(ctx context.Context,from,to string,c sdk.Coins)error{
 n:=c.AmountOf("uinpi");v:=b.read(ctx,bankKey(from))
 if _,ok:=PermissionPlan()[to];!ok||from!=ModuleName||v.LT(n){return fmt.Errorf("invalid transfer")}
 b.write(ctx,bankKey(from),v.Sub(n));b.write(ctx,bankKey(to),b.read(ctx,bankKey(to)).Add(n));return nil
}
func open(t *testing.T,db dbm.DB,fail bool)(Keeper,fixtureBank,sdk.Context,storetypes.CommitMultiStore){
 t.Helper()
 k,b:=storetypes.NewKVStoreKey("monetary_fixture"),storetypes.NewKVStoreKey("bank_fixture")
 ms:=store.NewCommitMultiStore(db,log.NewNopLogger())
 ms.MountStoreWithDB(k,storetypes.StoreTypeIAVL,nil);ms.MountStoreWithDB(b,storetypes.StoreTypeIAVL,nil)
 require.NoError(t,ms.LoadLatestVersion())
 bank:=fixtureBank{b,fail}
 cfg:=Config{"monetary-fixture-1","uinpi",GenesisRoot,2}
 keeper,err:=New(k,bank,cfg);require.NoError(t,err)
 ctx:=sdk.NewContext(ms,cmtproto.Header{ChainID:cfg.ChainID,Height:1},false,log.NewNopLogger())
 return keeper,bank,ctx,ms
}
func TestKeeperAtomicBlockAndReopen(t *testing.T){
 dir:=t.TempDir();db,err:=dbm.NewGoLevelDB("fixture",dir,nil);require.NoError(t,err)
 k,b,ctx,ms:=open(t,db,true)
 cap,_:=monetary.Parse("100000000000")
 genesis:=amount(cap).SubRaw(101)
 b.write(ctx,"supply",genesis)
 require.NoError(t,k.Init(ctx,genesis));require.Error(t,k.Init(ctx,genesis))
 require.Error(t,k.EmitBlock(ctx.WithBlockHeight(3)))
 require.Error(t,k.EmitBlock(ctx.WithBlockHeight(2)))
 require.Equal(t,genesis,b.read(ctx,"supply"))
 state,err:=k.State(ctx);require.NoError(t,err);require.Zero(t,state.Ordinal)
 for _,name:=range buckets{require.True(t,k.balance(ctx,ModuleName+"_"+name).IsZero())}
 k.bank=fixtureBank{b.key,false}
 require.NoError(t,k.EmitBlock(ctx.WithBlockHeight(2)))
 require.Error(t,k.EmitBlock(ctx.WithBlockHeight(2)))
 require.Error(t,k.EmitBlock(ctx.WithChainID("foreign").WithBlockHeight(3)))
 state,err=k.State(ctx);require.NoError(t,err)
 require.Equal(t,amount(cap),state.Gross)
 require.Equal(t,amount(cap).Sub(state.Burned),b.read(ctx,"supply"))
 id:=ms.Commit();require.NoError(t,db.Close())
 db,err=dbm.NewGoLevelDB("fixture",dir,nil);require.NoError(t,err);defer db.Close()
 k,b,ctx,ms=open(t,db,false);require.Equal(t,id,ms.LastCommitID())
 restored,err:=k.State(ctx);require.NoError(t,err);require.Equal(t,state,restored)
 require.NoError(t,k.EmitBlock(ctx.WithBlockHeight(3)))
 done,err:=k.State(ctx);require.NoError(t,err);require.Equal(t,uint64(2),done.Ordinal)
 require.Equal(t,state.Gross,done.Gross);require.Equal(t,state.Burned,done.Burned)
 require.Equal(t,amount(cap).Sub(done.Burned),b.read(ctx,"supply"))
}

func TestStakingBurnAtomicAndCap(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 genesis:=capAmount().SubRaw(101)
 b.write(ctx,"supply",genesis)
 require.NoError(t,k.Init(ctx,genesis));ctx=ctx.WithBlockHeight(2)
 require.NoError(t,k.EmitBlock(ctx))
 initial,err:=k.State(ctx);require.NoError(t,err)
 initialSupply:=b.read(ctx,"supply")
 id:=strings.Repeat("a",64)
 fake:=func(c sdk.Context)(sdkmath.Int,error){
  b.write(c,"supply",b.read(c,"supply").SubRaw(9))
  return sdkmath.NewInt(8),nil
 }
 _,err=k.ApplyStakingBurn(ctx,id,fake);require.ErrorContains(t,err,"delta mismatch")
 require.Equal(t,initialSupply,b.read(ctx,"supply"))
 after,err:=k.State(ctx);require.NoError(t,err);require.Equal(t,initial,after)
 execute:=func(c sdk.Context)(sdkmath.Int,error){
  b.write(c,"supply",b.read(c,"supply").SubRaw(9))
  return sdkmath.NewInt(9),nil
 }
 _,err=k.ApplyStakingBurn(ctx,id,execute);require.NoError(t,err)
 _,err=k.ApplyStakingBurn(ctx,id,execute);require.ErrorContains(t,err,"replay")
 require.NoError(t,k.EmitBlock(ctx.WithBlockHeight(3)))
 done,err:=k.State(ctx);require.NoError(t,err)
 require.Equal(t,capAmount(),done.Gross)
 require.Equal(t,initial.Burned.AddRaw(9),done.Burned)
 require.Equal(t,sdkmath.NewInt(9),done.ExternalBurned)
 require.Equal(t,initialSupply.SubRaw(9),b.read(ctx,"supply"))
}
