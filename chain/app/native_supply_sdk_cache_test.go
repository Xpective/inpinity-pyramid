package app

import(
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "os"
 "path/filepath"
 "testing"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Rehearse the existing emission, six allocations, regular burn, fee
// payment and voluntary burn with the actual SDK bank and monetary store.
// All writes are discarded. Intermediate observations are expected deltas
// from the approved fixture plan; the keeper independently checks each
// emission/burn operation and the full final bank inventory is observed.
// This is not a signed EVM call, a consensus write gateway or a proof of
// committed intermediate state.
func reviewNativeSupplySDKCache(t *testing.T,a *App,ctx sdk.Context,owner sdk.AccAddress,genesis string){
 t.Helper()
 readBank:=func(c sdk.Context)monetary.EVMNativeSnapshot{
  bank:=monetary.EVMNativeSnapshot{Supply:a.BankKeeper.GetSupply(c,"uinpi").Amount.String(),Balances:map[string]string{}}
  a.BankKeeper.IterateAllBalances(c,func(addr sdk.AccAddress,coin sdk.Coin)bool{
   if coin.Denom=="uinpi"&&coin.Amount.IsPositive(){bank.Balances[hex.EncodeToString(addr)]=coin.Amount.String()}
   return false
  })
  return bank
 }
 k,err:=money.New(a.nativeRelease.key,a.BankKeeper,a.nativeRelease.monetaryConfig());require.NoError(t,err)
 before,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
 _,modulePin,err:=k.ExportStore(ctx);require.NoError(t,err)
 id,bank,_:=provenFixtureInventory(t,a,ctx,genesis)
 claims,err:=k.ReviewRarityLiabilities(ctx);require.NoError(t,err)
 require.Empty(t,claims)
 initial:=monetary.NativeCheckpointReview{BankIdentity:id,ClaimsIdentity:id,State:monetary.NativePrecompileSnapshot{Bank:bank,Claims:claims,ModuleStateHash:modulePin}}
 pin,err:=monetary.NativeCheckpointPin(initial);require.NoError(t,err)
 j:=monetary.NativeInvariantJournal{Initial:initial}
 head:=pin
 // Independently plan the expected operations from the schedule and
 // explicit fixture amounts, never derive a transfer from an end delta.
 amounts:=map[string]sdkmath.Int{}
 for addr,value:=range bank.Balances{n,ok:=sdkmath.NewIntFromString(value);require.True(t,ok);amounts[addr]=n}
 get:=func(addr string)sdkmath.Int{if n,ok:=amounts[addr];ok{return n};return sdkmath.ZeroInt()}
 supply,ok:=sdkmath.NewIntFromString(bank.Supply);require.True(t,ok)
 appendEntry:=func(e monetary.NativeInvariantEntry){
  t.Helper();e.Sequence=uint64(len(j.Entries)+1);e.Previous=head;e.Supply=supply.String()
  var err error;head,err=monetary.NativeInvariantEntryPin(e);require.NoError(t,err);j.Entries=append(j.Entries,e)
 }
 stage:=hex.EncodeToString(authtypes.NewModuleAddress(money.ModuleName))
 digest:=func(v string)string{s:=sha256.Sum256([]byte(v));return hex.EncodeToString(s[:])}
 delta:=func(kind,addr string,n sdkmath.Int,source string){
  t.Helper();signed:=n;if kind=="burn"{signed=n.Neg()}
  amounts[addr]=get(addr).Add(signed);supply=supply.Add(signed)
  appendEntry(monetary.NativeInvariantEntry{SupplyChange:&monetary.NativeSupplyChange{Kind:kind,Account:addr,Units:n.String(),SourcePin:source},Observed:map[string]string{addr:get(addr).String()}})
 }
 transfer:=func(from,to string,n sdkmath.Int){
  t.Helper();amounts[from]=get(from).Sub(n);amounts[to]=get(to).Add(n)
  appendEntry(monetary.NativeInvariantEntry{Transfers:[]monetary.EVMNativeTransfer{{From:from,To:to,Amount:n.String()}},Observed:map[string]string{from:get(from).String(),to:get(to).String()}})
 }
 check:=func(c sdk.Context){
  t.Helper();actual:=readBank(c);require.Equal(t,supply.String(),actual.Supply)
  wanted:=map[string]string{}
  for addr,n:=range amounts{if n.IsPositive(){wanted[addr]=n.String()}}
  require.Equal(t,wanted,actual.Balances)
 }
 trial,_:=ctx.WithBlockHeight(ctx.BlockHeight()+1).WithExecMode(sdk.ExecModeFinalize).CacheContext()
 gross:=monetary.Reward(before.Ordinal+1)
 parts:=monetary.Split(gross)
 require.NoError(t,k.EmitBlock(trial))
 delta("mint",stage,sdkmath.NewIntFromBigInt(gross),digest(pin+"/scheduled-mint"))
 for _,bucket:=range []string{"chain_creator","community","humanity","rarity","token_creator","validators"}{
  n:=sdkmath.NewIntFromBigInt(parts[bucket]);if n.IsPositive(){transfer(stage,hex.EncodeToString(authtypes.NewModuleAddress(money.ModuleName+"_"+bucket)),n)}
 }
 regular:=sdkmath.NewIntFromBigInt(parts["burn"])
 if regular.IsPositive(){delta("burn",stage,regular,digest(pin+"/scheduled-burn"))}
 check(trial)
 who:=hex.EncodeToString(owner)
 fee:=sdkmath.NewInt(1000000)
 collector:=hex.EncodeToString(authtypes.NewModuleAddress(authtypes.FeeCollectorName))
 require.NoError(t,a.BankKeeper.SendCoinsFromAccountToModule(trial,owner,authtypes.FeeCollectorName,sdk.NewCoins(sdk.NewCoin("uinpi",fee))))
 transfer(who,collector,fee);check(trial)
 operation:=digest(pin+"/voluntary-burn")
 burn:=sdkmath.NewInt(2000000)
 require.NoError(t,k.BurnOwn(trial,operation,owner,burn))
 raw:=trial.KVStore(a.nativeRelease.key).Get([]byte("external-burn/v1/"+operation))
 var passport money.BurnPassport
 require.NoError(t,json.Unmarshal(raw,&passport));require.Equal(t,operation,passport.OperationID)
 require.Equal(t,burn,passport.Amount);require.Equal(t,supply.String(),passport.SupplyBefore.String())
 transfer(who,stage,burn)
 sum:=sha256.Sum256(raw)
 delta("burn",stage,burn,hex.EncodeToString(sum[:]));check(trial)
 require.Equal(t,supply.String(),passport.SupplyAfter.String())
 require.Error(t,k.BurnOwn(trial,operation,owner,burn));check(trial)
 audit,err:=k.AuditBurns(trial,100);require.NoError(t,err);require.Equal(t,burn,audit.ExternalBurned)
 finish,err:=k.VerifyBlockSettlement(trial);require.NoError(t,err)
 counters:=func(s money.BlockSettlement)monetary.NativeSupplyCounters{return monetary.NativeSupplyCounters{Gross:s.Gross.String(),RegularBurned:s.RegularBurned.String(),ExternalBurned:s.ExternalBurned.String()}}
 end:=readBank(trial)
 require.NoError(t,monetary.ReviewNativeSupplyJournalTotals(j,counters(before),counters(finish),end.Supply))
 dir:=t.TempDir();require.NoError(t,os.Chmod(dir,0700));path:=filepath.Join(dir,"sdk-supply.json")
 require.NoError(t,monetary.SaveNativeInvariantJournal(path,j,id,pin,head,end,claims))
 index,err:=monetary.OpenNativeInvariantJournal(path,id,pin,head);require.NoError(t,err)
 require.NoError(t,index.Reconcile(end,claims))
 require.Equal(t,bank,readBank(ctx),"discarded SDK cache changed committed bank")
 actual,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err);require.Equal(t,before,actual)
 t.Log("actual SDK emission, allocation, fee, regular and passport burn replayed in discarded cache")
}
