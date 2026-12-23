package app

// Disposable actual SDK BankKeeper rehearsal; never built into chaind.
// Uses the existing nativeFixtureLedger on synthetic denominations.
// No live monetary profile, transaction registration or new mint authority.
import (
 "encoding/json"
 "fmt"
 "math/big"
 "testing"
 "time"

 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

const reviewQuoteDenom = "liquidityquote"

func reviewAmount(s string) sdkmath.Int {
 n,ok:=sdkmath.NewIntFromString(s);if !ok{panic("bad review amount")};return n
}
func reviewCoin(d string,n sdkmath.Int)sdk.Coins{return sdk.NewCoins(sdk.NewCoin(d,n))}
func reviewBalance(ctx sdk.Context,k nativeFixtureLedger,a sdk.AccAddress,d string)sdkmath.Int{
 return k.Bank.GetBalance(ctx,a,d).Amount
}

// Real bank transfers with a common SDK cache and exact before/after checks.
// Addresses are fixed fixture addresses, not user-selectable sources.
func executeReviewBuy(ctx sdk.Context,k nativeFixtureLedger,owner sdk.AccAddress,
 p monetary.LiquidityBudgetPolicy,input,minimum string,approved,fail bool)(monetary.LiquidityBuyReview,error){
 var empty monetary.LiquidityBuyReview
 cache,write:=ctx.CacheContext()
 var s monetary.LiquidityBudgetState
 key:=[]byte("liquidity/budget")
 if err:=nativeFixtureRead(cache,k.Key,key,&s);err!=nil{return empty,err}
 ledger,err:=k.state(cache);if err!=nil{return empty,err}
 if ledger.Ordinal!=s.Ordinal{return empty,fmt.Errorf("fixture reward cursor mismatch")}
 if err=k.invariant(cache,ledger);err!=nil{return empty,err}
 pool,vault,fees:=nativeFixtureAddress("liquidity-pool"),nativeFixtureAddress("hybrid-vault"),nativeFixtureAddress("liquidity-fees")
 x,y:=reviewBalance(cache,k,pool,nativeFixtureDenom),reviewBalance(cache,k,pool,reviewQuoteDenom)
 if reviewBalance(cache,k,vault,nativeFixtureDenom).String()!=s.Balance{return empty,fmt.Errorf("vault balance mismatch")}
 b,err:=monetary.ReviewLiquidityBuy(p,s,s.Ordinal,x.String(),y.String(),input,minimum,3141,approved)
 if err!=nil{return empty,err}
 n,f:=reviewAmount(input),reviewAmount(b.ProtocolFee)
 a,v:=reviewAmount(b.PoolOutput),reviewAmount(b.VaultOutput)
 baseSupply:=k.Bank.GetSupply(cache,nativeFixtureDenom).Amount
 quoteSupply:=k.Bank.GetSupply(cache,reviewQuoteDenom).Amount
 ownerBase:=reviewBalance(cache,k,owner,nativeFixtureDenom)
 ownerQuote:=reviewBalance(cache,k,owner,reviewQuoteDenom)
 feeBefore:=reviewBalance(cache,k,fees,reviewQuoteDenom)
 transfer:=func(from,to sdk.AccAddress,d string,n sdkmath.Int)error{
  if n.IsZero(){return nil};return k.Bank.SendCoins(cache,from,to,reviewCoin(d,n))
 }
 if err=transfer(owner,pool,reviewQuoteDenom,n.Sub(f));err!=nil{return empty,err}
 if err=transfer(owner,fees,reviewQuoteDenom,f);err!=nil{return empty,err}
 if err=transfer(pool,owner,nativeFixtureDenom,a);err!=nil{return empty,err}
 if fail{return empty,fmt.Errorf("injected late transfer failure")}
 if err=transfer(vault,owner,nativeFixtureDenom,v);err!=nil{return empty,err}
 if reviewBalance(cache,k,pool,nativeFixtureDenom).String()!=b.BaseAfter||
    reviewBalance(cache,k,pool,reviewQuoteDenom).String()!=b.QuoteAfter||
    reviewBalance(cache,k,vault,nativeFixtureDenom).String()!=b.Budget.Balance||
    !reviewBalance(cache,k,owner,nativeFixtureDenom).Equal(ownerBase.Add(a).Add(v))||
    !reviewBalance(cache,k,owner,reviewQuoteDenom).Equal(ownerQuote.Sub(n))||
    !reviewBalance(cache,k,fees,reviewQuoteDenom).Equal(feeBefore.Add(f))||
    !k.Bank.GetSupply(cache,nativeFixtureDenom).Amount.Equal(baseSupply)||
    !k.Bank.GetSupply(cache,reviewQuoteDenom).Amount.Equal(quoteSupply){
    return empty,fmt.Errorf("actual bank deltas mismatch")
 }
 if err=nativeFixtureWrite(cache,k.Key,key,b.Budget);err!=nil{return empty,err}
 write();return b,nil
}

func TestNativeLiquidityRealBankReview(t *testing.T){
 genesis,_:=loadProductionGenesis(t)
 config:=simtestutil.DefaultStartUpConfig();defer config.DB.Close()
 vals,err:=config.ValidatorSet();require.NoError(t,err)
 owner:=config.GenesisAccounts[0]
 db:=dbm.NewMemDB();defer db.Close()
 key:=storetypes.NewKVStoreKey("native_liquidity_review")
 a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key)})
 k:=nativeFixtureLedger{key,a.BankKeeper}
 initial:=reviewAmount("40000000000000000000000000")
 quote:=sdkmath.NewInt(22000000000)
 state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
 []authtypes.GenesisAccount{owner.GenesisAccount},
 banktypes.Balance{Address:owner.GetAddress().String(),Coins:owner.Coins.Add(sdk.NewCoin(nativeFixtureDenom,initial),sdk.NewCoin(reviewQuoteDenom,quote))})
 require.NoError(t,err)
 state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,err:=json.Marshal(state);require.NoError(t,err)
 start:=time.Unix(1700000000,0).UTC();params:=*simtestutil.DefaultConsensusParams
 _,err=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,err)
 _,err=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:1,Time:start.Add(time.Second),NextValidatorsHash:vals.Hash()});require.NoError(t,err)
 _,err=a.Commit();require.NoError(t,err)
 ctx:=a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:1})
 // All changes after initialization are disposable, no actual signed orders.
 ctx,_=ctx.CacheContext()
 require.NoError(t,k.init(ctx,initial))
 pool:=nativeFixtureAddress("liquidity-pool")
 require.NoError(t,k.Bank.SendCoins(ctx,owner.GetAddress(),pool,reviewCoin(nativeFixtureDenom,initial)))
 require.NoError(t,k.Bank.SendCoins(ctx,owner.GetAddress(),pool,reviewCoin(reviewQuoteDenom,sdkmath.NewInt(20000000000))))
 // Grouped synthetic reward ordinals, NOT real finalized SDK blocks.
 const count uint64=14000
 require.NoError(t,k.emit(ctx,1,count))
 require.Equal(t,monetary.Epoch(1),monetary.Epoch(count))
 v:=monetary.Split(monetary.Reward(1))["validators"]
 liquidity:=new(big.Int).Quo(new(big.Int).Mul(v,big.NewInt(5)),big.NewInt(100))
 h:=new(big.Int).Quo(new(big.Int).Mul(liquidity,big.NewInt(20)),big.NewInt(100))
 m:=new(big.Int).Quo(new(big.Int).Mul(liquidity,big.NewInt(10)),big.NewInt(100))
 l:=new(big.Int).Sub(new(big.Int).Sub(liquidity,h),m)
 p:=monetary.LiquidityBudgetPolicy{Burst:"6480000000000000000000",PerTx:"6480000000000000000000"}
 s:=monetary.NewLiquidityBudget()
 for i:=uint64(1);i<=count;i++{s,err=s.Fund(p,i,h.String());require.NoError(t,err)}
 before:=k.balance(ctx,"validators")
 projected:=monetary.Project(count,initial.BigInt())
 require.Equal(t,nativeFixtureAmount(projected.Buckets["validators"]),before)
 require.Equal(t,nativeFixtureAmount(new(big.Int).Mul(v,new(big.Int).SetUint64(count))),before)
 for _,bucket:=range []struct{name string;value *big.Int}{{"long-vault",l},{"hybrid-vault",h},{"matching-vault",m}}{
  n:=nativeFixtureAmount(new(big.Int).Mul(bucket.value,new(big.Int).SetUint64(count)))
  require.NoError(t,k.Bank.SendCoins(ctx,nativeFixtureAddress("validators"),nativeFixtureAddress(bucket.name),reviewCoin(nativeFixtureDenom,n)))
 }
 require.Equal(t,before.Sub(nativeFixtureAmount(new(big.Int).Mul(liquidity,new(big.Int).SetUint64(count)))),k.balance(ctx,"validators"))
 require.Equal(t,s.Balance,k.balance(ctx,"hybrid-vault").String())
 require.NoError(t,nativeFixtureWrite(ctx,k.Key,[]byte("liquidity/budget"),s))
 // Independent branches compare normal and hybrid from identical state.
 normalCtx,_:=ctx.CacheContext()
 normal,err:=executeReviewBuy(normalCtx,k,owner.GetAddress(),p,"1000000000","1",false,false);require.NoError(t,err)
 require.Zero(t,normal.Rate)
 ownerBase:=reviewBalance(ctx,k,owner.GetAddress(),nativeFixtureDenom)
 ownerQuote:=reviewBalance(ctx,k,owner.GetAddress(),reviewQuoteDenom)
 _,err=executeReviewBuy(ctx,k,owner.GetAddress(),p,"1000000000",initial.String(),true,false);require.Error(t,err)
 _,err=executeReviewBuy(ctx,k,owner.GetAddress(),p,"3000000000","1",true,false);require.Error(t,err)
 _,err=executeReviewBuy(ctx,k,owner.GetAddress(),p,"1000000000","1",true,true);require.Error(t,err)
 require.Equal(t,ownerBase,reviewBalance(ctx,k,owner.GetAddress(),nativeFixtureDenom))
 require.Equal(t,ownerQuote,reviewBalance(ctx,k,owner.GetAddress(),reviewQuoteDenom))
 require.Equal(t,s.Balance,k.balance(ctx,"hybrid-vault").String())
 require.True(t,reviewBalance(ctx,k,nativeFixtureAddress("liquidity-fees"),reviewQuoteDenom).IsZero())
 var unchanged monetary.LiquidityBudgetState
 require.NoError(t,nativeFixtureRead(ctx,k.Key,[]byte("liquidity/budget"),&unchanged))
 require.Equal(t,s,unchanged)
 require.Equal(t,initial,reviewBalance(ctx,k,pool,nativeFixtureDenom))
 require.Equal(t,sdkmath.NewInt(20000000000),reviewBalance(ctx,k,pool,reviewQuoteDenom))
 hybrid,err:=executeReviewBuy(ctx,k,owner.GetAddress(),p,"1000000000","1",true,false);require.NoError(t,err)
 require.Equal(t,uint32(3141),hybrid.Rate)
 require.Equal(t,normal.Output,hybrid.Output)
 require.Equal(t,"500000",hybrid.ProtocolFee)
 require.NotEqual(t,"0",hybrid.VaultOutput)
 require.Equal(t,hybrid.Budget.Balance,k.balance(ctx,"hybrid-vault").String())
 ledger,err:=k.state(ctx);require.NoError(t,err);require.NoError(t,k.invariant(ctx,ledger))
}
