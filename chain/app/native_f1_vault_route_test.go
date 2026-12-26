package app

import(
 "encoding/hex"
 "encoding/json"
 "fmt"
 "testing"

 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type nativeF1RouteReceipt struct{
 Ordinal uint64
 Plan monetary.LiquiditySeedReview
 Funding monetary.LiquidityFundingState
 Validator string
 OutstandingBefore,OutstandingAfter string
}

// Rehearse the proposed route with the actual private native BankKeeper,
// staking lookup, existing decided-commit splitter and F1 Distribution
// keeper. Everything is discarded. The vote is a synthetic fixture
// observation of the existing single bonded validator. The three
// recipients are protected module accounts installed only in this test.
// No production hook, real payout, or allocation schema is installed.
func reviewNativeF1VaultRoute(t *testing.T,a *App,ctx sdk.Context,cons sdk.ConsAddress){
 t.Helper()
 k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
 committed,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
 trial,_:=ctx.WithBlockHeight(ctx.BlockHeight()+1).WithExecMode(sdk.ExecModeFinalize).CacheContext()
 require.NoError(t,k.EmitBlock(trial))
 settlement,err:=k.VerifyBlockSettlement(trial);require.NoError(t,err)
 gross:=settlement.Gross.Sub(committed.Gross)
 scheduled:=sdkmath.NewIntFromBigInt(monetary.Split(gross.BigInt())["validators"])
 source:=money.ModuleName+"_validators"
 sourceAddr:=authtypes.NewModuleAddress(source)
 distribution:=authtypes.NewModuleAddress(distrtypes.ModuleName)
 long,hybrid,matching:=authtypes.NewModuleAddress(money.ProtectedVaultLongTerm),authtypes.NewModuleAddress(money.ProtectedVaultHybrid),authtypes.NewModuleAddress(money.ProtectedVaultMatching)
 for _,name:=range money.ProtectedVaultModuleNames(){
  addr:=authtypes.NewModuleAddress(name)
  acc:=a.AuthKeeper.GetModuleAccount(trial,name)
  require.NoError(t,money.VerifyProtectedVaultAccount(name,acc,a.BankKeeper.BlockedAddr(addr)))
  require.Error(t,money.VerifyProtectedVaultAccount(name,acc,false))
  require.Error(t,money.VerifyProtectedVaultAccount(name,authtypes.NewEmptyModuleAccount(name,"minter"),true))
  require.Error(t,money.VerifyProtectedVaultAccount(name,authtypes.NewEmptyModuleAccount("foreign"),true))
  denied,_:=trial.CacheContext()
  // Ordinary module-to-user transfer must reject a blocked recipient.
  require.Error(t,a.BankKeeper.SendCoinsFromModuleToAccount(denied,source,addr,sdk.NewCoins(sdk.NewInt64Coin("uinpi",1))))
 }
 balance:=func(c sdk.Context,addr sdk.AccAddress)sdkmath.Int{return a.BankKeeper.GetBalance(c,addr,"uinpi").Amount}
 observe:=func(c sdk.Context)monetary.ValidatorVaultRouteBalances{
  return monetary.ValidatorVaultRouteBalances{Funding:monetary.LiquidityFundingBalances{Validators:balance(c,sourceAddr).String(),LongTerm:balance(c,long).String(),Hybrid:balance(c,hybrid).String(),Matching:balance(c,matching).String(),Supply:a.BankKeeper.GetSupply(c,"uinpi").Amount.String()},Distribution:balance(c,distribution).String()}
 }
 validator,err:=a.StakingKeeper.GetValidatorByConsAddr(trial,cons);require.NoError(t,err)
 operator,err:=sdk.ValAddressFromBech32(validator.GetOperator());require.NoError(t,err)
 outstanding:=func(c sdk.Context)(sdkmath.LegacyDec,error){
  r,e:=a.DistrKeeper.GetValidatorOutstandingRewards(c,operator);if e!=nil{return sdkmath.LegacyZeroDec(),e};return r.Rewards.AmountOf("uinpi"),nil
 }
 // This is a new, empty private budget starting at the trial ordinal.
 // Advance its cursor with zero funding for earlier ordinals; those
 // rewards were already distributed by the unmodified native profile.
 capacity:="100000000000000000000"
 p:=monetary.LiquidityBudgetPolicy{Burst:"1000000000000000000",PerTx:"1000000000000000000"}
 prior,err:=monetary.NewLiquidityFundingState(capacity);require.NoError(t,err)
 for i:=uint64(1);i<settlement.Ordinal;i++{prior.Budget,err=prior.Budget.Fund(p,i,"0");require.NoError(t,err)}
 plan,err:=monetary.ReviewLiquiditySeed(gross.String(),scheduled.String(),prior.RemainingCapacity,false);require.NoError(t,err)
 before:=observe(trial);owedBefore,err:=outstanding(trial);require.NoError(t,err)
 commissionBefore,err:=a.DistrKeeper.GetValidatorAccumulatedCommission(trial,operator);require.NoError(t,err)
 currentBefore,err:=a.DistrKeeper.GetValidatorCurrentRewards(trial,operator);require.NoError(t,err)
 inventory:=func(c sdk.Context)map[string]string{
  m:=map[string]string{}
  a.BankKeeper.IterateAllBalances(c,func(addr sdk.AccAddress,coin sdk.Coin)bool{
   if coin.Denom=="uinpi"&&coin.Amount.IsPositive(){m[hex.EncodeToString(addr)]=coin.Amount.String()}
   return false
  });return m
 }
 bankBefore:=inventory(trial)
 // Attach only inside this serial private test app. Exercise the raw
 // SDK sends that normally bypass the configured recipient blocklist.
 a.BankKeeper.AppendSendRestriction(reviewVaultSendRestriction)
 one:=sdk.NewCoins(sdk.NewInt64Coin("uinpi",1))
 for _,name:=range money.ProtectedVaultModuleNames(){
  target:=authtypes.NewModuleAddress(name)
  denied,_:=trial.CacheContext()
  require.ErrorContains(t,a.BankKeeper.SendCoinsFromModuleToModule(denied,source,name,one),"private vault transfer")
  require.ErrorContains(t,a.BankKeeper.SendCoins(denied,sourceAddr,target,one),"private vault transfer")
  require.ErrorContains(t,a.BankKeeper.SendCoinsFromAccountToModule(denied,sourceAddr,name,one),"private vault transfer")
  require.ErrorContains(t,a.BankKeeper.InputOutputCoins(denied,banktypes.Input{Address:sourceAddr.String(),Coins:one},[]banktypes.Output{{Address:target.String(),Coins:one}}),"private vault transfer")
  // Invoke the actual registered IBC keeper's escrow helper, not a
  // second mock port. This is not a relayed packet or channel proof.
  require.ErrorContains(t,a.TransferKeeper.EscrowCoin(denied,sourceAddr,target,one[0]),"private vault transfer")
  require.ErrorContains(t,a.TransferKeeper.UnescrowCoin(denied,target,distribution,one[0]),"private vault transfer")
  require.ErrorContains(t,a.BankKeeper.SendCoins(denied,target,distribution,one),"private vault transfer")
  permit:=newReviewVaultPermit(denied,target,one)
  approved:=denied.WithValue(vaultFundingPermitKey{},permit)
  require.ErrorContains(t,a.BankKeeper.SendCoins(approved.WithBlockHeight(denied.BlockHeight()+1),sourceAddr,target,one),"private vault transfer")
  require.ErrorContains(t,a.BankKeeper.SendCoins(approved,sourceAddr,target,sdk.NewCoins(sdk.NewInt64Coin("uinpi",2))),"private vault transfer")
  require.ErrorContains(t,a.BankKeeper.SendCoins(approved,sourceAddr,distribution,one),"private vault transfer")
  require.NoError(t,a.BankKeeper.SendCoinsFromModuleToModule(approved,source,name,one))
  require.True(t,permit.used.Load())
  require.ErrorContains(t,a.BankKeeper.SendCoinsFromModuleToModule(approved,source,name,one),"private vault transfer")
  require.ErrorContains(t,a.BankKeeper.SendCoinsFromModuleToModule(denied,name,distrtypes.ModuleName,one),"private vault transfer")
 }
 require.Equal(t,bankBefore,inventory(trial))
 marker:=[]byte(fmt.Sprintf("validator-reward/v1/%020d",settlement.Ordinal))
 receiptKey:=[]byte(fmt.Sprintf("fixture/native-f1-route/v1/%020d",settlement.Ordinal))
 apply:=func(late bool)(nativeF1RouteReceipt,error){
  var empty nativeF1RouteReceipt
  cache,write:=trial.CacheContext();store:=cache.KVStore(a.nativeRelease.key)
  if store.Has(marker)||store.Has(receiptKey){return empty,fmt.Errorf("private F1 route replay")}
  // Fixed source, fixed recipients and exact amounts from the approved
  // review calculation. This narrow adapter has no withdrawal method.
  for _,item:=range []struct{name,units string}{{money.ProtectedVaultLongTerm,plan.LongTerm},{money.ProtectedVaultHybrid,plan.Hybrid},{money.ProtectedVaultMatching,plan.Matching}}{
   addr:=authtypes.NewModuleAddress(item.name)
   if e:=money.VerifyProtectedVaultAccount(item.name,a.AuthKeeper.GetModuleAccount(cache,item.name),a.BankKeeper.BlockedAddr(addr));e!=nil{return empty,e}
   n,ok:=sdkmath.NewIntFromString(item.units);if !ok{return empty,fmt.Errorf("invalid route units")}
   if n.IsPositive(){
    coins:=sdk.NewCoins(sdk.NewCoin("uinpi",n))
    permit:=newReviewVaultPermit(cache,addr,coins)
    if e:=a.BankKeeper.SendCoinsFromModuleToModule(cache.WithValue(vaultFundingPermitKey{},permit),source,item.name,coins);e!=nil{return empty,e}
    if !permit.used.Load(){return empty,fmt.Errorf("vault permit not consumed")}
   }
  }
  net,ok:=sdkmath.NewIntFromString(plan.ValidatorNet);if !ok{return empty,fmt.Errorf("invalid net")}
  coins:=sdk.NewCoins(sdk.NewCoin("uinpi",net))
  if net.IsPositive(){if e:=a.BankKeeper.SendCoinsFromModuleToModule(cache,source,distrtypes.ModuleName,coins);e!=nil{return empty,e}}
  votes:=[]abci.VoteInfo{{Validator:abci.Validator{Address:cons,Power:1},BlockIdFlag:cmtproto.BlockIDFlagCommit}}
  rewards,e:=money.SplitCommitRewards(net,votes);if e!=nil{return empty,e}
  if len(rewards)!=1||!rewards[0].Amount.Equal(net){return empty,fmt.Errorf("F1 reward mismatch")}
  if net.IsPositive(){if e=a.DistrKeeper.AllocateTokensToValidator(cache,validator,sdk.NewDecCoinsFromCoins(coins...));e!=nil{return empty,e}}
  after:=observe(cache)
  funded,verified,e:=monetary.ReconcileValidatorVaultRouting(p,prior,settlement.Ordinal,gross.String(),scheduled.String(),before,after);if e!=nil{return empty,e}
  if verified!=plan{return empty,fmt.Errorf("F1 plan mismatch")}
  owed,e:=outstanding(cache);if e!=nil{return empty,e}
  if !owed.Sub(owedBefore).Equal(sdkmath.LegacyNewDecFromInt(net)){return empty,fmt.Errorf("F1 outstanding reward mismatch")}
  final,e:=k.VerifyBlockSettlement(cache);if e!=nil{return empty,e}
  if !final.ActualSupply.Equal(settlement.ActualSupply)||!final.Gross.Equal(settlement.Gross){return empty,fmt.Errorf("F1 supply changed")}
  r:=nativeF1RouteReceipt{Ordinal:settlement.Ordinal,Plan:plan,Funding:funded,Validator:hex.EncodeToString(cons),OutstandingBefore:owedBefore.String(),OutstandingAfter:owed.String()}
  raw,e:=json.Marshal(r);if e!=nil{return empty,e};store.Set(receiptKey,raw)
  // Fixture only; do not turn a split into a V1 full allocation proof.
  store.Set(marker,[]byte("private-f1-routed"))
  if late{return empty,fmt.Errorf("injected late F1 failure")}
  write();return r,nil
 }
 _,err=apply(true);require.ErrorContains(t,err,"injected late F1 failure")
 require.Equal(t,before,observe(trial));unchanged,err:=outstanding(trial);require.NoError(t,err);require.Equal(t,owedBefore,unchanged)
 require.False(t,trial.KVStore(a.nativeRelease.key).Has(receiptKey))
 require.False(t,trial.KVStore(a.nativeRelease.key).Has(marker))
 require.Equal(t,bankBefore,inventory(trial))
 com,err:=a.DistrKeeper.GetValidatorAccumulatedCommission(trial,operator);require.NoError(t,err);require.Equal(t,commissionBefore,com)
 current,err:=a.DistrKeeper.GetValidatorCurrentRewards(trial,operator);require.NoError(t,err);require.Equal(t,currentBefore,current)
 result,err:=apply(false);require.NoError(t,err);require.Equal(t,plan,result.Plan)
 // Independently plan the complete native bank inventory from the
 // pre-route snapshot. No unrelated address may change.
 wanted:=map[string]string{};for addr,n:=range bankBefore{wanted[addr]=n}
 get:=func(addr sdk.AccAddress)sdkmath.Int{
  raw:=wanted[hex.EncodeToString(addr)];if raw==""{return sdkmath.ZeroInt()}
  n,ok:=sdkmath.NewIntFromString(raw);require.True(t,ok);return n
 }
 put:=func(addr sdk.AccAddress,n sdkmath.Int){
  key:=hex.EncodeToString(addr);if n.IsZero(){delete(wanted,key)}else{wanted[key]=n.String()}
 }
 put(sourceAddr,get(sourceAddr).Sub(scheduled))
 for _,r:=range []struct{addr sdk.AccAddress;units string}{{long,plan.LongTerm},{hybrid,plan.Hybrid},{matching,plan.Matching},{distribution,plan.ValidatorNet}}{
  n,ok:=sdkmath.NewIntFromString(r.units);require.True(t,ok);put(r.addr,get(r.addr).Add(n))
 }
 require.Equal(t,wanted,inventory(trial))
 net,ok:=sdkmath.NewIntFromString(plan.ValidatorNet);require.True(t,ok)
 reward:=sdk.NewDecCoinsFromCoins(sdk.NewCoins(sdk.NewCoin("uinpi",net))...)
 expectedCommission:=reward.MulDec(validator.GetCommission())
 com,err=a.DistrKeeper.GetValidatorAccumulatedCommission(trial,operator);require.NoError(t,err)
 current,err=a.DistrKeeper.GetValidatorCurrentRewards(trial,operator);require.NoError(t,err)
 require.Equal(t,commissionBefore.Commission.Add(expectedCommission...),com.Commission)
 require.Equal(t,currentBefore.Rewards.Add(reward.Sub(expectedCommission)...),current.Rewards)
 require.Equal(t,currentBefore.Period,current.Period)
 require.Equal(t,"0",observe(trial).Funding.Validators)
 require.Equal(t,settlement.ActualSupply.String(),observe(trial).Funding.Supply)
 _,err=apply(false);require.ErrorContains(t,err,"replay")
 require.ErrorContains(t,k.AllocateValidatorReward(trial,func(sdk.Context,sdk.Coins)error{return nil}),"replay")
 _,err=k.ValidatorRewardAllocated(trial,settlement.Ordinal);require.Error(t,err)
 var recovered nativeF1RouteReceipt;require.NoError(t,json.Unmarshal(trial.KVStore(a.nativeRelease.key).Get(receiptKey),&recovered));require.Equal(t,result,recovered)
 final,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err);require.Equal(t,committed,final)
 require.False(t,ctx.KVStore(a.nativeRelease.key).Has(receiptKey))
 t.Logf("Discarded native F1 route: gross=%s validator=%s net=%s vault=%s",gross,scheduled,plan.ValidatorNet,plan.Vault)
}
