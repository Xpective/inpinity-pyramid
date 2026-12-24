// Package keeper is a non-wired Monetary Keeper candidate. No Msg service,
// EndBlock registration, module permission installation or live migration.
// Its Bank port MUST execute in the supplied SDK cache context.
package keeper

import (
 "context"
 "encoding/json"
 "fmt"
 "math/big"

 sdkmath "cosmossdk.io/math"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

const ModuleName="inpinity_monetary"
const GenesisRoot="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
var buckets=[]string{"chain_creator","community","humanity","rarity","token_creator","validators"}

// PermissionPlan is a new allocation proposal, not app configuration.
func PermissionPlan()map[string][]string{
 out:=map[string][]string{ModuleName:{authtypes.Minter,authtypes.Burner}}
 for _,b:=range buckets{out[ModuleName+"_"+b]=nil}
 return out
}
type Bank interface{
 MintCoins(context.Context,string,sdk.Coins)error
 BurnCoins(context.Context,string,sdk.Coins)error
 SendCoinsFromModuleToModule(context.Context,string,string,sdk.Coins)error
 GetBalance(context.Context,sdk.AccAddress,string)sdk.Coin
 GetSupply(context.Context,string)sdk.Coin
}
type Config struct{
 ChainID,Denom,Root string
 StartHeight int64
}
type State struct{
 Config Config
 Ordinal uint64
 Genesis,Gross,Burned,ExternalBurned sdkmath.Int
}
type Keeper struct{key *storetypes.KVStoreKey;bank Bank;config Config}

func New(key *storetypes.KVStoreKey,bank Bank,c Config)(Keeper,error){
 if key==nil||bank==nil||c.ChainID==""||len(c.ChainID)>128||c.StartHeight<1||c.Root!=GenesisRoot||
 sdk.ValidateDenom(c.Denom)!=nil{return Keeper{},fmt.Errorf("invalid monetary configuration")}
 return Keeper{key,bank,c},nil
}
func (k Keeper) checkContext(ctx sdk.Context)error{
 if ctx.ChainID()!=k.config.ChainID{return fmt.Errorf("chain mismatch")}
 return nil
}
func (k Keeper) State(ctx sdk.Context)(State,error){
 var s State
 if err:=k.checkContext(ctx);err!=nil{return s,err}
 store:=ctx.KVStore(k.key)
 raw,updated:=store.Get([]byte("state/v1")),store.Get([]byte("state/v2"))
 if raw!=nil&&updated!=nil{return s,fmt.Errorf("ambiguous monetary state version")}
 if updated!=nil{
  var env stateEnvelope
  if err:=json.Unmarshal(updated,&env);err!=nil{return s,err}
  if env.Schema!=StateSchemaV2{return s,fmt.Errorf("unknown monetary state schema")}
  s=env.State
 }else{
  if raw==nil{return s,fmt.Errorf("uninitialized monetary state")}
  if err:=json.Unmarshal(raw,&s);err!=nil{return s,err}
 }
 if s.Config!=k.config||s.Genesis.IsNil()||s.Gross.IsNil()||s.Burned.IsNil()||s.ExternalBurned.IsNil(){return State{},fmt.Errorf("stored configuration or amount mismatch")}
 return s,nil
}
func (k Keeper) save(ctx sdk.Context,s State)error{
 store:=ctx.KVStore(k.key)
 var value any=s
 key:=[]byte("state/v1")
 if store.Has([]byte("state/v2")){
  if store.Has(key){return fmt.Errorf("ambiguous monetary state version")}
  key=[]byte("state/v2");value=stateEnvelope{StateSchemaV2,s}
 }
 raw,err:=json.Marshal(value);if err!=nil{return err}
 store.Set(key,raw);return nil
}
func amount(n *big.Int)sdkmath.Int{return sdkmath.NewIntFromBigInt(n)}
func capAmount()sdkmath.Int{v,_:=monetary.Parse("100000000000");return amount(v)}
func (k Keeper) balance(ctx sdk.Context,name string)sdkmath.Int{
 return k.bank.GetBalance(ctx,authtypes.NewModuleAddress(name),k.config.Denom).Amount
}
func (k Keeper) invariant(ctx sdk.Context,s State)error{
 if s.Genesis.IsNil()||s.Gross.IsNil()||s.Burned.IsNil()||s.Genesis.IsNegative()||
 s.Gross.LT(s.Genesis)||s.Gross.GT(capAmount())||s.Burned.IsNegative()||s.Burned.GT(s.Gross)||s.ExternalBurned.IsNil()||s.ExternalBurned.IsNegative()||s.ExternalBurned.GT(s.Burned)||
 !k.bank.GetSupply(ctx,k.config.Denom).Amount.Equal(s.Gross.Sub(s.Burned))||
 !k.balance(ctx,ModuleName).IsZero(){return fmt.Errorf("monetary invariant")}
 held,err:=k.rarityHeld(ctx)
 if err!=nil||held.GT(k.balance(ctx,ModuleName+"_rarity")){return fmt.Errorf("rarity reserve invariant")}
 return nil
}
func (k Keeper) coins(v sdkmath.Int)sdk.Coins{return sdk.NewCoins(sdk.NewCoin(k.config.Denom,v))}
func (k Keeper) Init(ctx sdk.Context,genesis sdkmath.Int)error{
 if err:=k.checkContext(ctx);err!=nil{return err}
 if ctx.BlockHeight()<0||ctx.BlockHeight()>=k.config.StartHeight||genesis.IsNil(){return fmt.Errorf("initialization height or amount")}
 cache,write:=ctx.CacheContext()
 if cache.KVStore(k.key).Has([]byte("state/v1"))||cache.KVStore(k.key).Has([]byte("state/v2")){return fmt.Errorf("already initialized")}
 s:=State{k.config,0,genesis,genesis,sdkmath.ZeroInt(),sdkmath.ZeroInt()}
 if err:=k.invariant(cache,s);err!=nil{return err}
 for _,b:=range buckets{if !k.balance(cache,ModuleName+"_"+b).IsZero(){return fmt.Errorf("unexpected initial reserve")}}
 if err:=k.save(cache,s);err!=nil{return err}
 cache.KVStore(k.key).Set([]byte(expiryVersion),[]byte("1"))
 write();return nil
}
// EmitBlock is a privileged keeper method, not a transaction endpoint.
// Candidate mapping: first eligible committed block = ordinal 1; each
// subsequent block (including empty/failed transaction blocks) advances one.
// No arbitrary range issuance. The final ADR still requires owner approval.
func (k Keeper) EmitBlock(ctx sdk.Context)error{
 cache,write:=ctx.CacheContext()
 s,err:=k.State(cache);if err!=nil{return err}
 h:=cache.BlockHeight()
 if h<k.config.StartHeight{return fmt.Errorf("before start")}
 ordinal:=uint64(h-k.config.StartHeight)+1
 if ordinal!=s.Ordinal+1{return fmt.Errorf("ordinal gap or replay")}
 if err=k.invariant(cache,s);err!=nil{return err}
 previous:=monetary.Project(s.Ordinal,s.Genesis.BigInt())
 if !amount(previous.Gross).Equal(s.Gross)||!amount(previous.Burned).Equal(s.Burned.Sub(s.ExternalBurned)){return fmt.Errorf("issuance counter drift")}
 remaining:=capAmount().Sub(s.Gross)
 gross:=amount(monetary.Reward(ordinal))
 if gross.GT(remaining){gross=remaining}
 if gross.IsPositive(){
  parts:=monetary.Split(gross.BigInt())
  supplyBefore:=k.bank.GetSupply(cache,k.config.Denom).Amount
  // Pin every destination before minting. A later bank operation must
  // not silently change a previously checked allocation.
  beforeBuckets:=make(map[string]sdkmath.Int,len(buckets))
  for _,b:=range buckets{
   before:=k.balance(cache,ModuleName+"_"+b)
   if before.IsNil()||before.IsNegative()||before.GT(supplyBefore){return fmt.Errorf("invalid initial bucket balance")}
   beforeBuckets[b]=amount(before.BigInt())
  }
  issuance:=k.coins(gross)
  ticket,e:=newMintContext(cache,mintNativeEmission,issuance);if e!=nil{return e}
  if err=k.bank.MintCoins(ticket,ModuleName,issuance);err!=nil{return err}
  if !k.bank.GetSupply(cache,k.config.Denom).Amount.Equal(supplyBefore.Add(gross))||
   !k.balance(cache,ModuleName).Equal(gross){return fmt.Errorf("mint delta mismatch")}
  remainingModule:=gross
  for _,b:=range buckets{
   v:=amount(parts[b]);name:=ModuleName+"_"+b
   before:=beforeBuckets[b]
   if !k.balance(cache,name).Equal(before){return fmt.Errorf("bucket changed before allocation")}
   if v.IsPositive(){if err=k.bank.SendCoinsFromModuleToModule(cache,ModuleName,name,k.coins(v));err!=nil{return err}}
   remainingModule=remainingModule.Sub(v)
   if !k.balance(cache,name).Equal(before.Add(v)){return fmt.Errorf("bucket delta mismatch")}
   if !k.balance(cache,ModuleName).Equal(remainingModule){return fmt.Errorf("allocation source delta mismatch")}
   if !k.bank.GetSupply(cache,k.config.Denom).Amount.Equal(supplyBefore.Add(gross)){return fmt.Errorf("bucket supply delta mismatch")}
  }
  burn:=amount(parts["burn"])
  if !k.balance(cache,ModuleName).Equal(burn){return fmt.Errorf("pre-burn module balance mismatch")}
  if burn.IsPositive(){if err=k.bank.BurnCoins(cache,ModuleName,k.coins(burn));err!=nil{return err}}
  if !k.bank.GetSupply(cache,k.config.Denom).Amount.Equal(supplyBefore.Add(gross).Sub(burn))||
   !k.balance(cache,ModuleName).IsZero(){return fmt.Errorf("regular burn delta mismatch")}
  // Check all six allocations again after the regular burn. Per-call
  // checks alone cannot detect later redistribution between buckets.
  for _,b:=range buckets{
   if !k.balance(cache,ModuleName+"_"+b).Equal(beforeBuckets[b].Add(amount(parts[b]))){
    return fmt.Errorf("final allocation delta mismatch: %s",b)
   }
  }
  s.Gross=s.Gross.Add(gross);s.Burned=s.Burned.Add(burn)
 }
 s.Ordinal=ordinal
 // Reconcile the new ordinal before publication, not at the next block.
 // Direct per-block settlement and cumulative row projection must agree.
 projected:=monetary.Project(ordinal,s.Genesis.BigInt())
 if !amount(projected.Gross).Equal(s.Gross)||!amount(projected.Burned).Equal(s.Burned.Sub(s.ExternalBurned)){
  return fmt.Errorf("final issuance projection mismatch")
 }
 if err=k.invariant(cache,s);err!=nil{return err}
 if err=k.save(cache,s);err!=nil{return err};write();return nil
}

// ApplyStakingBurn executes one privileged burn operation in the SAME cache
// as its accounting. The trusted adapter must invoke the SDK staking keeper,
// not supply an already-observed bank delta. Current-height Slash can report
// its exact burn. Historical slashes involving redelegations or unbondings
// require a dedicated adapter that reports ALL actual burns; mismatch aborts.
// This is not a public Msg, arbitrary supply reconciliation or mint authority.
func (k Keeper) ApplyStakingBurn(ctx sdk.Context, operationID string, execute func(sdk.Context)(sdkmath.Int,error))(sdkmath.Int,error){
 return k.applyBurn(ctx,"staking",operationID,execute)
}

// applyBurn is private: no caller-supplied generic supply reconciliation API.
func (k Keeper) applyBurn(ctx sdk.Context,kind,operationID string,execute func(sdk.Context)(sdkmath.Int,error))(sdkmath.Int,error){
 zero:=sdkmath.ZeroInt()
 if execute==nil||!validBurnID(operationID)||!validBurnKind(kind){return zero,fmt.Errorf("invalid burn operation")}
 cache,write:=ctx.CacheContext()
 s,err:=k.State(cache);if err!=nil{return zero,err}
 if err=k.invariant(cache,s);err!=nil{return zero,err}
 if ctx.BlockHeight()<k.config.StartHeight{return zero,fmt.Errorf("before start")}
 if !k.currentOrdinal(cache,s){return zero,fmt.Errorf("burn ordinal mismatch")}
 projected:=monetary.Project(s.Ordinal,s.Genesis.BigInt())
 if !amount(projected.Gross).Equal(s.Gross)||!amount(projected.Burned).Add(s.ExternalBurned).Equal(s.Burned){
  return zero,fmt.Errorf("burn issuance counter drift")
 }
 key:=[]byte(burnPrefix+operationID)
 store:=cache.KVStore(k.key)
 if store.Has(key){return zero,fmt.Errorf("staking burn replay")}
 before:=k.bank.GetSupply(cache,k.config.Denom).Amount
 burned,err:=execute(cache);if err!=nil{return zero,err}
 // A privileged adapter may execute bank operations, but cannot also
 // update the Monetary counters or book the same operation recursively.
 after,err:=k.State(cache);if err!=nil{return zero,err}
 if after.Config!=s.Config||after.Ordinal!=s.Ordinal||!after.Genesis.Equal(s.Genesis)||
  !after.Gross.Equal(s.Gross)||!after.Burned.Equal(s.Burned)||!after.ExternalBurned.Equal(s.ExternalBurned)||
  store.Has(key){return zero,fmt.Errorf("burn adapter altered monetary accounting")}
 if burned.IsNil()||burned.IsNegative()||burned.GT(before)||
 !k.bank.GetSupply(cache,k.config.Denom).Amount.Equal(before.Sub(burned)){return zero,fmt.Errorf("staking burn supply delta mismatch")}
 s.Burned=s.Burned.Add(burned);s.ExternalBurned=s.ExternalBurned.Add(burned)
 if err=k.invariant(cache,s);err!=nil{return zero,err}
 if err=k.save(cache,s);err!=nil{return zero,err}
 record,err:=json.Marshal(BurnPassport{Schema:BurnPassportSchema,OperationID:operationID,
  Chain:k.config.ChainID,Root:k.config.Root,Denom:k.config.Denom,Kind:kind,Height:ctx.BlockHeight(),
  Ordinal:s.Ordinal,Amount:burned,SupplyBefore:before,SupplyAfter:before.Sub(burned),Gross:s.Gross,
  ExternalBefore:s.ExternalBurned.Sub(burned),ExternalAfter:s.ExternalBurned});if err!=nil{return zero,err}
 store.Set(key,record)
 write();return burned,nil
}
