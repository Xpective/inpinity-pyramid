package app

// Disposable actual SDK BankKeeper rehearsal; never built into chaind.
// Uses the existing nativeFixtureLedger on synthetic denominations.
// No live monetary profile, transaction registration or new mint authority.
import (
 "context"
 "bytes"
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "sort"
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
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/liquidityproof"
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
 p monetary.LiquidityBudgetPolicy,op,input,minimum string,approved,fail bool)(monetary.LiquidityBuyReview,error){
 return executeReviewBuyCapped(ctx,k,owner,p,op,input,minimum,31410,approved,fail)
}

func executeReviewBuyCapped(ctx sdk.Context,k nativeFixtureLedger,owner sdk.AccAddress,
 p monetary.LiquidityBudgetPolicy,op,input,minimum string,maxRate uint32,approved,fail bool)(monetary.LiquidityBuyReview,error){
 var empty monetary.LiquidityBuyReview
 cache,write:=ctx.CacheContext()
 var s monetary.LiquidityBudgetState
 key:=[]byte("liquidity/budget")
 if op==""||len(op)>64{return empty,fmt.Errorf("invalid fixture order id")}
 receiptKey:=[]byte("liquidity/receipt/"+op)
 if cache.KVStore(k.Key).Has(receiptKey){return empty,fmt.Errorf("order replay")}
 if err:=nativeFixtureRead(cache,k.Key,key,&s);err!=nil{return empty,err}
 ledger,err:=k.state(cache);if err!=nil{return empty,err}
 if ledger.Ordinal!=s.Ordinal{return empty,fmt.Errorf("fixture reward cursor mismatch")}
 if err=k.invariant(cache,ledger);err!=nil{return empty,err}
 pool,vault,fees:=nativeFixtureAddress("liquidity-pool"),nativeFixtureAddress("hybrid-vault"),nativeFixtureAddress("liquidity-fees")
 x,y:=reviewBalance(cache,k,pool,nativeFixtureDenom),reviewBalance(cache,k,pool,reviewQuoteDenom)
 if reviewBalance(cache,k,vault,nativeFixtureDenom).String()!=s.Balance{return empty,fmt.Errorf("vault balance mismatch")}
 rate:=uint32(0)
 if approved{
  var risk monetary.LiquidityRiskReview
  var lp liquidityproof.Record
  if err:=nativeFixtureRead(cache,k.Key,[]byte("liquidity/risk"),&risk);err!=nil{return empty,err}
  if err:=nativeFixtureRead(cache,k.Key,[]byte(liquidityproof.LPKey),&lp);err!=nil{return empty,err}
  if risk.Cursor==nil||risk.Cursor.ChainID!=cache.ChainID()||
   risk.Cursor.GenesisHash!=lp.Identity.GenesisHash||risk.Cursor.PolicyHash!=lp.Identity.PolicyHash||
   risk.Cursor.PoolID!=liquidityproof.Pool||risk.Cursor.BaseDenom!=nativeFixtureDenom||
   risk.Cursor.QuoteDenom!=reviewQuoteDenom{return empty,fmt.Errorf("risk route mismatch")}
  rate=risk.Effective(s.Ordinal,monetary.LiquidityPoolSnapshot{
   BaseReserve:x.String(),QuoteReserve:y.String(),Shares:lp.Shares,LockedShares:lp.LockedShares},input)
 }
 if rate>maxRate{rate=maxRate}
 b,err:=monetary.ReviewLiquidityBuy(p,s,s.Ordinal,x.String(),y.String(),input,minimum,rate,approved)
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
 if err=nativeFixtureWrite(cache,k.Key,receiptKey,b);err!=nil{return empty,err}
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
 // SDK Coins.Add requires its variadic coin set to already be sorted.
 banktypes.Balance{Address:owner.GetAddress().String(),Coins:owner.Coins.Add(sdk.NewCoins(sdk.NewCoin(nativeFixtureDenom,initial),sdk.NewCoin(reviewQuoteDenom,quote))...)})
 require.NoError(t,err)
 state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,err:=json.Marshal(state);require.NoError(t,err)
 start:=time.Unix(1700000000,0).UTC();params:=*simtestutil.DefaultConsensusParams
 _,err=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,err)
 _,err=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:1,Time:start.Add(time.Second),NextValidatorsHash:vals.Hash()});require.NoError(t,err)
 _,err=a.Commit();require.NoError(t,err)
 ctx:=a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:1})
 // Test-only state writes on a disposable DB, no actual signed orders.
 // Existing nativeFixtureLedger tests commit via the next FinalizeBlock.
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
 // Synthetic historical windows: pool held unchanged throughout the
 // grouped reward scenario. Not actual historic block observations.
 genesisHash:=sha256.Sum256(raw)
 policyBytes,err:=json.Marshal(p);require.NoError(t,err)
 policyHash:=sha256.Sum256(policyBytes)
 ownerBook:=exerciseHybridOwnerBook(t,ctx,k,owner.GetAddress(),p,s,hex.EncodeToString(policyHash[:]))
 id:=liquidityproof.Identity{ChainID:restoreChain,GenesisHash:hex.EncodeToString(genesisHash[:]),PolicyHash:hex.EncodeToString(policyHash[:]),StateHeight:2,Ordinal:count}
 lp:=liquidityproof.Record{Identity:id,PoolID:liquidityproof.Pool,BaseDenom:nativeFixtureDenom,QuoteDenom:reviewQuoteDenom,Shares:"100000",LockedShares:"100000"}
 require.NoError(t,nativeFixtureWrite(ctx,k.Key,[]byte(liquidityproof.LPKey),lp))
 admitLiquidityFixtureRisk(t,ctx,k,id,lp)
 // Detached order test identity is pinned before the first commit.
 orderKey:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{9},32))
 registered:=hex.EncodeToString(orderKey.Public().(ed25519.PublicKey))
 require.NoError(t,nativeFixtureWrite(ctx,k.Key,[]byte("liquidity/order-key/"+hex.EncodeToString(owner.GetAddress())),registered))
 require.NoError(t,nativeFixtureWrite(ctx,k.Key,[]byte("liquidity/order-nonce/"+hex.EncodeToString(owner.GetAddress())),uint64(1)))
 // Independent branches compare normal and hybrid from identical state.
 normalCtx,_:=ctx.CacheContext()
 normal,err:=executeReviewBuy(normalCtx,k,owner.GetAddress(),p,"normal","1000000000","1",false,false);require.NoError(t,err)
 require.Zero(t,normal.Rate)
 ownerBase:=reviewBalance(ctx,k,owner.GetAddress(),nativeFixtureDenom)
 ownerQuote:=reviewBalance(ctx,k,owner.GetAddress(),reviewQuoteDenom)
 _,err=executeReviewBuy(ctx,k,owner.GetAddress(),p,"bad-min","1000000000",initial.String(),true,false);require.Error(t,err)
 _,err=executeReviewBuy(ctx,k,owner.GetAddress(),p,"bad-funds","3000000000","1",true,false);require.Error(t,err)
 _,err=executeReviewBuy(ctx,k,owner.GetAddress(),p,"trade-1","1000000000","1",true,true);require.Error(t,err)
 require.Equal(t,ownerBase,reviewBalance(ctx,k,owner.GetAddress(),nativeFixtureDenom))
 require.Equal(t,ownerQuote,reviewBalance(ctx,k,owner.GetAddress(),reviewQuoteDenom))
 require.Equal(t,s.Balance,k.balance(ctx,"hybrid-vault").String())
 require.True(t,reviewBalance(ctx,k,nativeFixtureAddress("liquidity-fees"),reviewQuoteDenom).IsZero())
 var unchanged monetary.LiquidityBudgetState
 require.NoError(t,nativeFixtureRead(ctx,k.Key,[]byte("liquidity/budget"),&unchanged))
 require.Equal(t,s,unchanged)
 require.Equal(t,initial,reviewBalance(ctx,k,pool,nativeFixtureDenom))
 require.Equal(t,sdkmath.NewInt(20000000000),reviewBalance(ctx,k,pool,reviewQuoteDenom))
 hybrid,err:=executeReviewBuy(ctx,k,owner.GetAddress(),p,"trade-1","1000000000","1",true,false);require.NoError(t,err)
 require.Equal(t,uint32(3141),hybrid.Rate)
 require.Equal(t,normal.Output,hybrid.Output)
 require.Equal(t,"500000",hybrid.ProtocolFee)
 require.NotEqual(t,"0",hybrid.VaultOutput)
 require.Equal(t,hybrid.Budget.Balance,k.balance(ctx,"hybrid-vault").String())
 ledger,err:=k.state(ctx);require.NoError(t,err);require.NoError(t,k.invariant(ctx,ledger))
 _,err=executeReviewBuy(ctx,k,owner.GetAddress(),p,"trade-1","1000000000","1",true,false);require.Error(t,err)
 // Commit the fixture records and actual bank balances; use the same
 // existing recovery image mechanism as nativeFixtureLedger tests.
 _,err=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:2,Time:start.Add(2*time.Second),NextValidatorsHash:vals.Hash()});require.NoError(t,err)
 _,err=a.Commit();require.NoError(t,err)
 root:=bytes.Clone(a.LastCommitID().Hash)
 snapshot:=verifyLiquidityFixtureProofs(t,a,root,id)
 require.Equal(t,hybrid.BaseAfter,snapshot.BaseReserve)
 require.Equal(t,hybrid.QuoteAfter,snapshot.QuoteReserve)
 image:=recoveryImage(t,db)
 restoredDB,err:=restoreImage(image,sha256.Sum256(image));require.NoError(t,err);defer restoredDB.Close()
 restoredKey:=storetypes.NewKVStoreKey(liquidityproof.Store)
 restored:=New(log.NewNopLogger(),restoredDB,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(restoredKey)})
 rk:=nativeFixtureLedger{restoredKey,restored.BankKeeper}
 require.Equal(t,root,restored.LastCommitID().Hash)
 rc:=restored.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:2})
 var receipt monetary.LiquidityBuyReview
 require.NoError(t,nativeFixtureRead(rc,rk.Key,[]byte("liquidity/receipt/trade-1"),&receipt))
 require.Equal(t,hybrid,receipt)
 var restoredOwnerBook monetary.HybridOwnerBook
 require.NoError(t,nativeFixtureRead(rc,rk.Key,[]byte(hybridOwnerFixtureKey),&restoredOwnerBook))
 require.Equal(t,ownerBook,restoredOwnerBook)
 claims,e:=monetary.ReviewHybridOwnerBook(restoredOwnerBook,hex.EncodeToString(policyHash[:]),hex.EncodeToString(nativeFixtureAddress("hybrid-vault")),p,hybrid.Budget,rk.balance(rc,"hybrid-vault").String());require.NoError(t,e);require.Empty(t,claims)
 stale:=monetary.NativeHybridEntitlementAction{Kind:"reserve",Claim:restoredOwnerBook.Rows[0].Original,Units:restoredOwnerBook.Rows[0].Original.Units,EvidencePin:fmt.Sprintf("%064x",99)}
 _,_,e=monetary.PlanHybridOwnerAction(restoredOwnerBook,hex.EncodeToString(policyHash[:]),hex.EncodeToString(nativeFixtureAddress("hybrid-vault")),p,hybrid.Budget,rk.balance(rc,"hybrid-vault").String(),stale);require.Error(t,e)
 require.Equal(t,snapshot,verifyLiquidityFixtureProofs(t,restored,root,id))
 // Exercise direct proof-bound admission in a discarded cache. The
 // AppHash comes from the independently retained fixture commit, not
 // a signed successor or a genuinely observed historical market.
 proofCtx,_:=rc.CacheContext()
 testLiquidityProofAdmission(t,proofCtx,rk,root,id,readLiquidityFixtureProofs(t,restored,id),snapshot)
 require.Equal(t,hybrid.Budget.Balance,rk.balance(rc,"hybrid-vault").String())
 _,err=executeReviewBuy(rc,rk,owner.GetAddress(),p,"trade-1","1000000000","1",true,false);require.Error(t,err)
 // A second independent order is allowed, but aggregate credit is small.
 order:=monetary.LiquidityOrder{
  Identity:monetary.LiquidityOrderIdentity{ChainID:id.ChainID,GenesisHash:id.GenesisHash,PolicyHash:id.PolicyHash,
   PoolID:liquidityproof.Pool,BaseDenom:liquidityproof.Base,QuoteDenom:liquidityproof.Quote,Owner:hex.EncodeToString(owner.GetAddress())},
  Nonce:1,ValidFrom:count,Deadline:count+10,Input:"100000000",MinimumOutput:"1",MaxRate:3141,AllowNormalFallback:true}
 orderBytes,err:=monetary.LiquidityOrderBytes(order);require.NoError(t,err)
 orderSig:=hex.EncodeToString(ed25519.Sign(orderKey,orderBytes))
 changed:=order;changed.Input="100000001"
 _,err=executeSignedFixtureBuy(rc,rk,owner.GetAddress(),p,changed,orderSig,true,false);require.Error(t,err)
 _,err=executeSignedFixtureBuy(rc,rk,owner.GetAddress(),p,order,orderSig,true,true);require.Error(t,err)
 var nonce uint64
 require.NoError(t,nativeFixtureRead(rc,rk.Key,[]byte("liquidity/order-nonce/"+order.Identity.Owner),&nonce))
 require.Equal(t,uint64(1),nonce)
 second,err:=executeSignedFixtureBuy(rc,rk,owner.GetAddress(),p,order,orderSig,true,false)
 require.NoError(t,err)
 require.NoError(t,nativeFixtureRead(rc,rk.Key,[]byte("liquidity/order-nonce/"+order.Identity.Owner),&nonce))
 require.Equal(t,uint64(2),nonce)
 _,err=executeSignedFixtureBuy(rc,rk,owner.GetAddress(),p,order,orderSig,true,false);require.Error(t,err)
 require.Equal(t,hybrid.Budget.Funded,second.Budget.Funded)
 // Independently computed Python integer vectors for the sequential
 // second trade, including the first trade's fee-adjusted reserves.
 require.Equal(t,uint32(3141),second.Rate)
 require.Equal(t,"180063913764074323418338",second.Output)
 require.Equal(t,"562916570631781816590",second.VaultOutput)
 require.Equal(t,"53747035358171116675",second.Budget.Balance)
 require.Equal(t,"37926863388874330423977156",second.BaseAfter)
 require.Equal(t,"21099450000",second.QuoteAfter)
 require.Equal(t,"50000",second.ProtocolFee)
 require.True(t,reviewAmount(second.Budget.Spent).LTE(reviewAmount(second.Budget.Funded)))
 // Commit detached signed order state in a real disposable SDK app.
 // This is NOT a Cosmos-signed transaction delivered by CometBFT.
 secondID:=sha256.Sum256(orderBytes)
 orderID:=hex.EncodeToString(secondID[:])
 id3:=id;id3.StateHeight=3
 lp.Identity=id3
 require.NoError(t,nativeFixtureWrite(rc,rk.Key,[]byte(liquidityproof.LPKey),lp))
 _,err=restored.FinalizeBlock(&abci.RequestFinalizeBlock{Height:3,Time:start.Add(3*time.Second),NextValidatorsHash:vals.Hash()});require.NoError(t,err)
 _,err=restored.Commit();require.NoError(t,err)
 root3:=bytes.Clone(restored.LastCommitID().Hash)
 require.NotEqual(t,root,root3)
 endImage:=recoveryImage(t,restoredDB)
 endDB,err:=restoreImage(endImage,sha256.Sum256(endImage));require.NoError(t,err);defer endDB.Close()
 endKey:=storetypes.NewKVStoreKey(liquidityproof.Store)
 endApp:=New(log.NewNopLogger(),endDB,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(endKey)})
 endLedger:=nativeFixtureLedger{endKey,endApp.BankKeeper}
 require.Equal(t,root3,endApp.LastCommitID().Hash)
 ec:=endApp.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:3})
 var finalNonce uint64
 require.NoError(t,nativeFixtureRead(ec,endKey,[]byte("liquidity/order-nonce/"+order.Identity.Owner),&finalNonce))
 require.Equal(t,uint64(2),finalNonce)
 var savedOrder monetary.LiquidityOrder
 require.NoError(t,nativeFixtureRead(ec,endKey,[]byte("liquidity/order/"+orderID),&savedOrder))
 require.Equal(t,order,savedOrder)
 var savedSignature string
 require.NoError(t,nativeFixtureRead(ec,endKey,[]byte("liquidity/order-signature/"+orderID),&savedSignature))
 require.Equal(t,orderSig,savedSignature)
 var finalReceipt monetary.LiquidityBuyReview
 require.NoError(t,nativeFixtureRead(ec,endKey,[]byte("liquidity/receipt/"+orderID),&finalReceipt))
 require.Equal(t,second,finalReceipt)
 require.Equal(t,second.Budget.Balance,endLedger.balance(ec,"hybrid-vault").String())
 finalSnapshot:=verifyLiquidityFixtureProofs(t,endApp,root3,id3)
 require.Equal(t,second.BaseAfter,finalSnapshot.BaseReserve)
 require.Equal(t,second.QuoteAfter,finalSnapshot.QuoteReserve)
 readOrder:=func(key string)liquidityproof.Value{
  r,e:=endApp.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+liquidityproof.Store+"/key",Data:[]byte(key),Height:3,Prove:true})
  require.NoError(t,e);require.Zero(t,r.Code,r.Log);require.Equal(t,int64(3),r.Height)
  return liquidityproof.Value{Key:r.Key,Value:r.Value,Proof:r.ProofOps}
 }
 evidence:=liquidityproof.OrderEvidence{
  Order:readOrder("liquidity/order/"+orderID),Signature:readOrder("liquidity/order-signature/"+orderID),
  Receipt:readOrder("liquidity/receipt/"+orderID),NextNonce:readOrder("liquidity/order-nonce/"+order.Identity.Owner)}
 verified,err:=liquidityproof.VerifyOrder(root3,order.Identity,registered,orderID,1,count,evidence)
 require.NoError(t,err);require.Equal(t,second,verified)
 _,err=liquidityproof.VerifyOrder(root,order.Identity,registered,orderID,1,count,evidence);require.Error(t,err)
 _,err=liquidityproof.VerifyOrder(root3,order.Identity,registered,orderID,2,count,evidence);require.Error(t,err)
 changedEvidence:=evidence;changedEvidence.NextNonce.Value=[]byte("1")
 _,err=liquidityproof.VerifyOrder(root3,order.Identity,registered,orderID,1,count,changedEvidence);require.Error(t,err)
 _,err=executeSignedFixtureBuy(ec,endLedger,owner.GetAddress(),p,order,orderSig,true,false);require.Error(t,err)
}

func admitLiquidityFixtureRisk(t *testing.T,ctx sdk.Context,k nativeFixtureLedger,id liquidityproof.Identity,lp liquidityproof.Record){
 t.Helper()
 pool:=liquidityproof.PoolAddress()
 snapshot:=monetary.LiquidityPoolSnapshot{
  BaseReserve:reviewBalance(ctx,k,pool,nativeFixtureDenom).String(),
  QuoteReserve:reviewBalance(ctx,k,pool,reviewQuoteDenom).String(),Shares:lp.Shares,LockedShares:lp.LockedShares}
 snapshotPin,err:=monetary.LiquiditySnapshotPin(snapshot);require.NoError(t,err)
 keys:=map[string]ed25519.PrivateKey{}
 roster:=monetary.LiquidityObservationRoster{Threshold:2}
 for i:=byte(1);i<=3;i++{
  priv:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{i},32))
  pub:=hex.EncodeToString(priv.Public().(ed25519.PublicKey))
  keys[pub]=priv;roster.Keys=append(roster.Keys,pub)
 }
 sort.Strings(roster.Keys)
 pin,err:=monetary.LiquidityRosterPin(roster);require.NoError(t,err)
 risk:=monetary.LiquidityRiskReview{}
 for end:=uint64(100);end<id.Ordinal;end+=100{
  c:=monetary.LiquidityObservationContext{ChainID:id.ChainID,GenesisHash:id.GenesisHash,PolicyHash:id.PolicyHash,
   PoolID:lp.PoolID,BaseDenom:lp.BaseDenom,QuoteDenom:lp.QuoteDenom,SnapshotHash:snapshotPin,RosterHash:pin,EndOrdinal:end}
  o:=monetary.LiquidityObservation{Context:c,EvidenceHash:snapshotPin,QuoteReserve:snapshot.QuoteReserve,
   TradeNotional:"1000000000",ActivityOK:true,OwnershipOK:true}
  raw,e:=json.Marshal(o);require.NoError(t,e)
  raw=append([]byte("inpinity.liquidity.observation.review.v1\x00"),raw...)
  var sigs []monetary.LiquidityObservationSignature
  for _,pub:=range roster.Keys[:2]{sigs=append(sigs,monetary.LiquidityObservationSignature{
   PublicKey:pub,Signature:hex.EncodeToString(ed25519.Sign(keys[pub],raw))})}
  risk,err=risk.Admit(o,sigs,roster,pin,c,snapshot);require.NoError(t,err)
 }
 require.Equal(t,uint32(3141),risk.Effective(id.Ordinal,snapshot,"1000000000"))
 require.NoError(t,nativeFixtureWrite(ctx,k.Key,[]byte("liquidity/risk"),risk))
}

func readLiquidityFixtureProofs(t *testing.T,a *App,id liquidityproof.Identity)liquidityproof.Evidence{
 t.Helper()
 read:=func(store string,key []byte)liquidityproof.Value{
  r,err:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+store+"/key",Data:key,Height:id.StateHeight,Prove:true})
  require.NoError(t,err);require.Zero(t,r.Code,r.Log);require.Equal(t,id.StateHeight,r.Height)
  return liquidityproof.Value{Key:r.Key,Value:r.Value,Proof:r.ProofOps}
 }
 bk,err:=liquidityproof.BankKey(liquidityproof.Base);require.NoError(t,err)
 qk,err:=liquidityproof.BankKey(liquidityproof.Quote);require.NoError(t,err)
 return liquidityproof.Evidence{Base:read(banktypes.StoreKey,bk),Quote:read(banktypes.StoreKey,qk),
  LP:read(liquidityproof.Store,[]byte(liquidityproof.LPKey))}
}

func verifyLiquidityFixtureProofs(t *testing.T,a *App,root []byte,id liquidityproof.Identity)monetary.LiquidityPoolSnapshot{
 t.Helper()
 p:=readLiquidityFixtureProofs(t,a,id)
 snapshot,err:=liquidityproof.Verify(root,id,p);require.NoError(t,err)
 for _,changed:=range []liquidityproof.Evidence{
  {Base:p.Quote,Quote:p.Quote,LP:p.LP},
  {Base:p.Base,Quote:p.Quote,LP:liquidityproof.Value{Key:p.LP.Key,Value:[]byte("{}"),Proof:p.LP.Proof}},
 }{_,err=liquidityproof.Verify(root,id,changed);require.Error(t,err)}
 bad:=bytes.Clone(root);bad[0]^=1
 _,err=liquidityproof.Verify(bad,id,p);require.Error(t,err)
 wrong:=id;wrong.Ordinal++
 _,err=liquidityproof.Verify(root,wrong,p);require.Error(t,err)
 return snapshot
}

// Test-only detached authorization; a fixed account/key mapping is
// established in the disposable fixture, not a Cosmos account signature.
func executeSignedFixtureBuy(ctx sdk.Context,k nativeFixtureLedger,owner sdk.AccAddress,
 p monetary.LiquidityBudgetPolicy,o monetary.LiquidityOrder,sig string,approved,fail bool)(monetary.LiquidityBuyReview,error){
 var empty monetary.LiquidityBuyReview
 cache,write:=ctx.CacheContext()
 var lp liquidityproof.Record
 var s monetary.LiquidityBudgetState
 var risk monetary.LiquidityRiskReview
 var key string
 var nonce uint64
 ownerID:=hex.EncodeToString(owner)
 nonceKey:=[]byte("liquidity/order-nonce/"+ownerID)
 for _,read:=range []struct{key []byte;value any}{
  {[]byte(liquidityproof.LPKey),&lp},{[]byte("liquidity/budget"),&s},
  {[]byte("liquidity/risk"),&risk},{[]byte("liquidity/order-key/"+ownerID),&key},{nonceKey,&nonce},
 }{if err:=nativeFixtureRead(cache,k.Key,read.key,read.value);err!=nil{return empty,err}}
 pb,err:=json.Marshal(p);if err!=nil{return empty,err}
 hash:=sha256.Sum256(pb)
 if hex.EncodeToString(hash[:])!=lp.Identity.PolicyHash{return empty,fmt.Errorf("fixture policy mismatch")}
 expected:=monetary.LiquidityOrderIdentity{ChainID:cache.ChainID(),GenesisHash:lp.Identity.GenesisHash,
  PolicyHash:lp.Identity.PolicyHash,PoolID:liquidityproof.Pool,BaseDenom:liquidityproof.Base,QuoteDenom:liquidityproof.Quote,Owner:ownerID}
 pool:=liquidityproof.PoolAddress()
 snapshot:=monetary.LiquidityPoolSnapshot{
  BaseReserve:reviewBalance(cache,k,pool,nativeFixtureDenom).String(),
  QuoteReserve:reviewBalance(cache,k,pool,reviewQuoteDenom).String(),Shares:lp.Shares,LockedShares:lp.LockedShares}
 want,id,next,err:=monetary.ReviewAuthorizedLiquidityBuy(o,sig,key,expected,nonce,s.Ordinal,p,s,snapshot,risk,approved)
 if err!=nil{return empty,err}
 got,err:=executeReviewBuyCapped(cache,k,owner,p,id,o.Input,o.MinimumOutput,o.MaxRate,approved,fail)
 if err!=nil{return empty,err}
 if got!=want{return empty,fmt.Errorf("authorized settlement mismatch")}
 if err=nativeFixtureWrite(cache,k.Key,nonceKey,next);err!=nil{return empty,err}
 if err=nativeFixtureWrite(cache,k.Key,[]byte("liquidity/order/"+id),o);err!=nil{return empty,err}
 if err=nativeFixtureWrite(cache,k.Key,[]byte("liquidity/order-signature/"+id),sig);err!=nil{return empty,err}
 write();return got,nil
}

func testLiquidityProofAdmission(t *testing.T,ctx sdk.Context,k nativeFixtureLedger,root []byte,id liquidityproof.Identity,p liquidityproof.Evidence,snapshot monetary.LiquidityPoolSnapshot){
 t.Helper()
 var previous monetary.LiquidityRiskReview
 require.NoError(t,nativeFixtureRead(ctx,k.Key,[]byte("liquidity/risk"),&previous))
 keys:=map[string]ed25519.PrivateKey{}
 roster:=monetary.LiquidityObservationRoster{Threshold:2}
 for i:=byte(1);i<=3;i++{
  priv:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{i},32))
  pub:=hex.EncodeToString(priv.Public().(ed25519.PublicKey))
  keys[pub]=priv;roster.Keys=append(roster.Keys,pub)
 }
 sort.Strings(roster.Keys)
 rosterPin,err:=monetary.LiquidityRosterPin(roster);require.NoError(t,err)
 pin,err:=monetary.LiquiditySnapshotPin(snapshot);require.NoError(t,err)
 c:=monetary.LiquidityObservationContext{ChainID:id.ChainID,GenesisHash:id.GenesisHash,PolicyHash:id.PolicyHash,
  PoolID:liquidityproof.Pool,BaseDenom:liquidityproof.Base,QuoteDenom:liquidityproof.Quote,SnapshotHash:pin,RosterHash:rosterPin,EndOrdinal:id.Ordinal}
 o:=monetary.LiquidityObservation{Context:c,EvidenceHash:pin,QuoteReserve:snapshot.QuoteReserve,TradeNotional:"1000000000",ActivityOK:true,OwnershipOK:true}
 sign:=func(o monetary.LiquidityObservation)[]monetary.LiquidityObservationSignature{
  raw,e:=json.Marshal(o);require.NoError(t,e)
  raw=append([]byte("inpinity.liquidity.observation.review.v1\x00"),raw...)
  var sigs []monetary.LiquidityObservationSignature
  for _,pub:=range roster.Keys[:2]{sigs=append(sigs,monetary.LiquidityObservationSignature{
   PublicKey:pub,Signature:hex.EncodeToString(ed25519.Sign(keys[pub],raw))})}
  return sigs
 }
 // Check the direct bridge before persisting in this discarded test cache.
 bad:=bytes.Clone(root);bad[0]^=1
 got,err:=liquidityproof.Admit(bad,id,p,previous,o,sign(o),roster,rosterPin)
 require.Error(t,err);require.Equal(t,previous,got)
 changed:=o;changed.Context.SnapshotHash=hex.EncodeToString(make([]byte,32))
 got,err=liquidityproof.Admit(root,id,p,previous,changed,sign(changed),roster,rosterPin)
 require.Error(t,err);require.Equal(t,previous,got)
 wrong:=id;wrong.Ordinal++
 got,err=liquidityproof.Admit(root,wrong,p,previous,o,sign(o),roster,rosterPin)
 require.Error(t,err);require.Equal(t,previous,got)
 got,err=liquidityproof.Admit(root,id,p,previous,o,sign(o),roster,rosterPin)
 require.NoError(t,err);require.Equal(t,id.Ordinal,got.Cursor.EndOrdinal)
 require.Equal(t,uint32(3141),got.Rate)
 require.NoError(t,nativeFixtureWrite(ctx,k.Key,[]byte("liquidity/risk"),got))
 var saved monetary.LiquidityRiskReview
 require.NoError(t,nativeFixtureRead(ctx,k.Key,[]byte("liquidity/risk"),&saved))
 _,err=liquidityproof.Admit(root,id,p,saved,o,sign(o),roster,rosterPin);require.Error(t,err)
}
