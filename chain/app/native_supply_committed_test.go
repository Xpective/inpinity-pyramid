package app

import(
 "context"
 "encoding/hex"
 "fmt"
 "testing"

 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type committedSupplyFixture struct {
 Point monetary.NativeCheckpointReview
 Pin string
 Proof money.MonetaryStateProof
 ValidatorAllocation money.MonetaryStateValue
 Ordinal uint64
}

func captureCommittedSupply(t *testing.T,a *App,ctx sdk.Context,genesis string)committedSupplyFixture{
 t.Helper()
 id,bank,_:=provenFixtureInventory(t,a,ctx,genesis)
 k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
 _,modulePin,err:=k.ExportStore(ctx);require.NoError(t,err)
 claims,err:=k.ReviewRarityLiabilities(ctx);require.NoError(t,err);require.Empty(t,claims)
 p:=monetary.NativeCheckpointReview{BankIdentity:id,ClaimsIdentity:id,State:monetary.NativePrecompileSnapshot{Bank:bank,Claims:claims,ModuleStateHash:modulePin}}
 pin,err:=monetary.NativeCheckpointPin(p);require.NoError(t,err)
 read:=func(store string,key []byte)money.MonetaryStateValue{
  t.Helper()
  res,err:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+store+"/key",Height:id.StateHeight,Data:key,Prove:true})
  require.NoError(t,err);require.Zero(t,res.Code,res.Log);require.Equal(t,id.StateHeight,res.Height)
  return money.MonetaryStateValue{Key:res.Key,Value:res.Value,Proof:res.ProofOps}
 }
 lk,sk,rk,err:=money.NativeMonetaryProofKeysVersion(1);require.NoError(t,err)
 proof:=money.MonetaryStateProof{Ledger:read(money.ModuleName,lk),Supply:read(banktypes.StoreKey,sk),Rarity:read(banktypes.StoreKey,rk)}
 root,err:=hex.DecodeString(id.AppHash);require.NoError(t,err)
 settlement,err:=money.VerifyNativeMonetaryMemberships(root,a.nativeRelease.monetaryConfig(),id.StateHeight,proof);require.NoError(t,err)
 require.Equal(t,bank.Supply,settlement.ActualSupply.String())
 // The owning keeper persists an allocation marker at every settled
 // ordinal. Authenticate its exact store key and amount independently
 // of the bank inventory and emitted transfer events.
 allocationKey:=[]byte(fmt.Sprintf("validator-reward/v1/%020d",settlement.Ordinal))
 allocation:=read(money.ModuleName,allocationKey)
 require.NoError(t,money.VerifyReviewMembership(root,money.ModuleName,allocationKey,allocation))
 allocated,err:=k.ValidatorRewardAllocated(ctx,settlement.Ordinal);require.NoError(t,err)
 require.Equal(t,allocated.String(),string(allocation.Value))
 return committedSupplyFixture{Point:p,Pin:pin,Proof:proof,ValidatorAllocation:allocation,Ordinal:settlement.Ordinal}
}

// A committed block with no user transactions still executes every SDK
// BeginBlocker. Plan scheduled Monetary operations, the current ordinal
// validator reserve allocation to SDK distribution, and the previous
// fee collector sweep. Amounts come from the schedule and proven START
// balance, never from end-state differences.
// Local block events are additional observations, not remote finality.
func reviewCommittedNativeEmission(t *testing.T,c money.Config,start,end committedSupplyFixture,events []abci.Event){
 t.Helper()
 j:=monetary.NativeInvariantJournal{Initial:start.Point}
 head:=start.Pin
 amounts:=map[string]sdkmath.Int{}
 for addr,value:=range start.Point.State.Bank.Balances{n,ok:=sdkmath.NewIntFromString(value);require.True(t,ok);amounts[addr]=n}
 get:=func(addr string)sdkmath.Int{if n,ok:=amounts[addr];ok{return n};return sdkmath.ZeroInt()}
 supply,ok:=sdkmath.NewIntFromString(start.Point.State.Bank.Supply);require.True(t,ok)
 appendEntry:=func(e monetary.NativeInvariantEntry){
  t.Helper();e.Sequence=uint64(len(j.Entries)+1);e.Previous=head;e.Supply=supply.String()
  var err error;head,err=monetary.NativeInvariantEntryPin(e);require.NoError(t,err);j.Entries=append(j.Entries,e)
 }
 var planned []monetary.EVMNativeTransfer
 transfer:=func(from,to string,n sdkmath.Int){
  t.Helper()
  require.True(t,n.IsPositive());require.True(t,get(from).GTE(n))
  amounts[from]=get(from).Sub(n);amounts[to]=get(to).Add(n)
  move:=monetary.EVMNativeTransfer{From:from,To:to,Amount:n.String()}
  planned=append(planned,move)
  appendEntry(monetary.NativeInvariantEntry{Transfers:[]monetary.EVMNativeTransfer{move},Observed:map[string]string{from:get(from).String(),to:get(to).String()}})
 }
 stage:=hex.EncodeToString(authtypes.NewModuleAddress(money.ModuleName))
 // These digests identify the scheduled fixture operations; the separate
 // committed Monetary proof establishes gross issuance and burn totals.
 gross:=monetary.Reward(start.Ordinal+1)
 parts:=monetary.Split(gross)
 n:=sdkmath.NewIntFromBigInt(gross)
 amounts[stage]=get(stage).Add(n);supply=supply.Add(n)
 appendEntry(monetary.NativeInvariantEntry{SupplyChange:&monetary.NativeSupplyChange{Kind:"mint",Account:stage,Units:n.String(),SourcePin:reviewSHA([]byte(start.Pin+"/mint"))},Observed:map[string]string{stage:get(stage).String()}})
 for _,bucket:=range []string{"chain_creator","community","humanity","rarity","token_creator","validators"}{
  n:=sdkmath.NewIntFromBigInt(parts[bucket]);if n.IsZero(){continue}
  addr:=hex.EncodeToString(authtypes.NewModuleAddress(money.ModuleName+"_"+bucket))
  transfer(stage,addr,n)
 }
 n=sdkmath.NewIntFromBigInt(parts["burn"])
 amounts[stage]=get(stage).Sub(n);supply=supply.Sub(n)
 appendEntry(monetary.NativeInvariantEntry{SupplyChange:&monetary.NativeSupplyChange{Kind:"burn",Account:stage,Units:n.String(),SourcePin:reviewSHA([]byte(start.Pin+"/burn"))},Observed:map[string]string{stage:get(stage).String()}})
 // Distribution runs after Monetary in the native profile. The SDK
 // may emit an empty transfer event for a zero-balance fee sweep.
 collector:=hex.EncodeToString(authtypes.NewModuleAddress(authtypes.FeeCollectorName))
 distribution:=hex.EncodeToString(authtypes.NewModuleAddress(distrtypes.ModuleName))
 // SettleNativeBlock calls AllocateDecidedCommit after emission and
 // before the ordinary distribution BeginBlocker. The validator bucket
 // is a staging reserve, NOT a retained balance of distributed rewards.
 // CI 160349371889 observed exactly 45 INPI missing from that bucket
 // and credited to distribution; verify the independent keeper marker.
 validator:=hex.EncodeToString(authtypes.NewModuleAddress(money.ModuleName+"_validators"))
 reward:=sdkmath.NewIntFromBigInt(parts["validators"])
 require.Equal(t,start.Ordinal+1,end.Ordinal)
 allocationKey:=[]byte(fmt.Sprintf("validator-reward/v1/%020d",end.Ordinal))
 root,err:=hex.DecodeString(end.Point.BankIdentity.AppHash);require.NoError(t,err)
 require.NoError(t,money.VerifyReviewMembership(root,money.ModuleName,allocationKey,end.ValidatorAllocation))
 require.Equal(t,reward.String(),string(end.ValidatorAllocation.Value),"allocated current ordinal validator share")
 // The owning allocation marker records the completed SDK distribution,
 // not a retained reserve. Reuse its authenticated amount for a
 // hypothetical 5% / 70-20-10 ceiling, without crediting a vault.
 review,e:=money.VerifyNativeValidatorVaultAllocation(c,start.Point.BankIdentity,end.Point.BankIdentity,1,1,start.Proof,end.Proof,end.ValidatorAllocation,"100000000000000000000")
 require.NoError(t,e);require.False(t,review.FundingAuthorized);require.Equal(t,reward.String(),review.Distributed);require.Equal(t,end.Ordinal,review.Ordinal)
 require.Equal(t,reward.MulRaw(5).QuoRaw(100).String(),review.Plan.Vault)
 require.Equal(t,reward.MulRaw(5).QuoRaw(100).MulRaw(20).QuoRaw(100).String(),review.Plan.Hybrid)
 require.Equal(t,"0",review.Plan.SeedIntent)
 _,e=money.VerifyNativeValidatorVaultAllocation(c,start.Point.BankIdentity,end.Point.BankIdentity,1,1,start.Proof,end.Proof,start.ValidatorAllocation,"100000000000000000000");require.Error(t,e)
 _,e=money.VerifyNativeValidatorVaultAllocation(c,start.Point.BankIdentity,end.Point.BankIdentity,1,1,start.Proof,start.Proof,end.ValidatorAllocation,"100000000000000000000");require.Error(t,e)
 limited,e:=money.VerifyNativeValidatorVaultAllocation(c,start.Point.BankIdentity,end.Point.BankIdentity,1,1,start.Proof,end.Proof,end.ValidatorAllocation,"0");require.NoError(t,e);require.Equal(t,"0",limited.Plan.Vault);require.Equal(t,review.SourceID,limited.SourceID);require.False(t,limited.FundingAuthorized)
 // A prior ordinal or altered allocation cannot substitute for this proof.
 require.Error(t,money.VerifyReviewMembership(root,money.ModuleName,allocationKey,start.ValidatorAllocation))
 wrong:=end.ValidatorAllocation;wrong.Value=[]byte(reward.AddRaw(1).String())
 require.Error(t,money.VerifyReviewMembership(root,money.ModuleName,allocationKey,wrong))
 if reward.IsPositive(){transfer(validator,distribution,reward)}
 fees:=get(collector)
 if fees.IsPositive(){transfer(collector,distribution,fees)}
 positive:=make([]abci.Event,0,len(events))
 for _,event:=range events{
  if event.Type!="transfer"{continue}
  fields:=map[string]string{}
  for _,attr:=range event.Attributes{
   switch attr.Key{case "sender","recipient","amount":
    _,exists:=fields[attr.Key];require.False(t,exists,"duplicate transfer attribute")
    fields[attr.Key]=attr.Value
   }
  }
  if amount,ok:=fields["amount"];ok&&amount==""{
   require.True(t,fees.IsZero(),"empty sweep with positive prior fees")
   require.Equal(t,authtypes.NewModuleAddress(authtypes.FeeCollectorName).String(),fields["sender"])
   require.Equal(t,authtypes.NewModuleAddress(distrtypes.ModuleName).String(),fields["recipient"])
   continue
  }
  positive=append(positive,event)
 }
 // Print exact mismatches before the diagnostic index's generic inventory
 // error. The independently planned bank map is never repaired from end.
 wanted:=map[string]string{}
 for addr,n:=range amounts{if n.IsPositive(){wanted[addr]=n.String()}}
 require.Equal(t,supply.String(),end.Point.State.Bank.Supply,"scheduled supply at H%d",end.Point.BankIdentity.StateHeight)
 require.Equal(t,wanted,end.Point.State.Bank.Balances,"complete planned bank inventory at H%d; actual transfer events=%v",end.Point.BankIdentity.StateHeight,positive)
 require.NoError(t,money.ReviewNativeSendEvents(&abci.ExecTxResult{Events:positive},planned),"exact block transfer events at H%d",end.Point.BankIdentity.StateHeight)
 require.NoError(t,money.VerifyNativeSupplyJournalSettlement(c,j,end.Point,start.Pin,head,end.Pin,1,1,start.Proof,end.Proof,nil))
 require.Error(t,money.VerifyNativeSupplyJournalSettlement(c,j,end.Point,start.Pin,head,end.Pin,1,1,start.Proof,start.Proof,nil))
 require.Error(t,money.VerifyNativeSupplyJournalSettlement(c,j,end.Point,start.Pin,head,end.Pin,1,2,start.Proof,end.Proof,nil))
 omitted:=j;omitted.Entries=nil
 require.Error(t,money.VerifyNativeSupplyJournalSettlement(c,omitted,end.Point,start.Pin,start.Pin,end.Pin,1,1,start.Proof,end.Proof,nil))
 // The fixture expects exactly six issuance transfers, one validator
 // allocation and (when positive) the previous-block fee sweep.
 require.Len(t,planned,7+func()int{if fees.IsPositive(){return 1};return 0}())
 missingValidator:=append([]monetary.EVMNativeTransfer{},planned[:6]...)
 missingValidator=append(missingValidator,planned[7:]...)
 require.Error(t,money.ReviewNativeSendEvents(&abci.ExecTxResult{Events:positive},missingValidator),"missing validator transfer must fail")
 t.Log("Committed adjacent SDK roots, full bank inventory, validator allocation proof, fees and mint/burn totals reconciled")
}
