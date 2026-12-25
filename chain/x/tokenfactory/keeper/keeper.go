// Package keeper is a non-registered SDK TokenFactory candidate.
// It must only be used in isolated fixtures until the signer, fee, module
// permissions, supply-path audit and genesis/upgrade contracts are approved.
package keeper

import (
 "bytes"
 "context"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "regexp"

 sdkmath "cosmossdk.io/math"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
 "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

const ModuleName="tokenfactory_fixture"
const Schema="inpinity.tokenfactory.fixture.v1"
const PublicSchema="inpinity.tokenfactory.public.fixture.v1"
var operationPattern=regexp.MustCompile("^[0-9a-f]{64}$")
var projectPattern=regexp.MustCompile("^[a-z][a-z0-9]{2,23}$")

// Bank is a trusted host port. Every mutation MUST respect the supplied
// SDK CacheContext. No raw bank access is exposed by this keeper.
type Bank interface {
 GetSupply(context.Context,string)sdk.Coin
 GetBalance(context.Context,sdk.AccAddress,string)sdk.Coin
 SpendableCoins(context.Context,sdk.AccAddress)sdk.Coins
 GetDenomMetaData(context.Context,string)(banktypes.Metadata,bool)
 MintCoins(context.Context,string,sdk.Coins)error
 BurnCoins(context.Context,string,sdk.Coins)error
 SendCoinsFromModuleToAccount(context.Context,string,sdk.AccAddress,sdk.Coins)error
 SendCoinsFromAccountToModule(context.Context,sdk.AccAddress,string,sdk.Coins)error
}

// Authority is supplied by the host; creator.Keeper is the existing
// implementation. Callers must never provide an arbitrary authority.
type Authority interface {
 ReviewTokenAuthority(sdk.Context,escrow.Keeper,sdk.AccAddress,string,string)(creator.TokenAuthorityReview,error)
}

type State struct {
 Schema, ChainID, Root, Project string
 Slot uint64
 Record policy.Record
 Lifecycle *PublicLifecycleHead `json:",omitempty"`
}
type Receipt struct {
 ChainID, Operation, Action, Denom, Actor, Units, SupplyBefore, SupplyAfter string
 Height int64
 Funding *LaunchFundingReceipt `json:",omitempty"`
 Lifecycle *PublicLifecycleReceipt `json:",omitempty"`
}
type Keeper struct {
 key *storetypes.KVStoreKey
 bank Bank
 authority Authority
 deposits escrow.Keeper
 chainID string
}
func New(key *storetypes.KVStoreKey,bank Bank,authority Authority,deposits escrow.Keeper,chainID string)(Keeper,error){
 if key==nil||key.Name()!=ModuleName||bank==nil||authority==nil||chainID==""||len(chainID)>128{
  return Keeper{},fmt.Errorf("invalid factory fixture configuration")
 }
 return Keeper{key,bank,authority,deposits,chainID},nil
}
func recordKey(denom string)[]byte{return []byte("record/"+denom)}
func receiptKey(id string)[]byte{return []byte("receipt/"+id)}
func (k Keeper) checkContext(ctx sdk.Context)error{
 if ctx.ChainID()!=k.chainID||ctx.BlockHeight()<=0{return fmt.Errorf("factory context mismatch")}
 return nil
}
func canonical(raw []byte,out any)error{
 if err:=json.Unmarshal(raw,out);err!=nil{return err}
 encoded,err:=json.Marshal(out)
 if err!=nil||!bytes.Equal(raw,encoded){return fmt.Errorf("noncanonical factory state")}
 return nil
}
func (k Keeper) moduleBalance(ctx sdk.Context,denom string)sdkmath.Int{
 return k.bank.GetBalance(ctx,authtypes.NewModuleAddress(ModuleName),denom).Amount
}
func (k Keeper) supply(ctx sdk.Context,denom string)sdkmath.Int{return k.bank.GetSupply(ctx,denom).Amount}
func (k Keeper) State(ctx sdk.Context,denom string)(State,error){
 var s State
 if err:=k.checkContext(ctx);err!=nil{return s,err}
 if err:=sdk.ValidateDenom(denom);err!=nil{return s,err}
 raw:=ctx.KVStore(k.key).Get(recordKey(denom))
 if err:=canonical(raw,&s);err!=nil{return State{},err}
 if s.ChainID!=k.chainID||!projectPattern.MatchString(s.Project)||s.Record.Denom!=denom{return State{},fmt.Errorf("invalid factory record identity")}
 switch s.Schema{
 case Schema:
  if s.Root!=creator.AssetRoot||s.Slot==0||s.Slot>1000000{return State{},fmt.Errorf("invalid claim factory identity")}
 case PublicSchema:
  // Legacy slot/root fields must be empty; the explicit public schema
  // and original funded receipt, not a sentinel slot, identify this path.
  if s.Root!=""||s.Slot!=0{return State{},fmt.Errorf("invalid public factory identity")}
  if s.Lifecycle==nil{
   if s.Record.GrossMinted!="0"||s.Record.Burned!="0"||s.Record.MintClosed{return State{},fmt.Errorf("public factory lifecycle disabled")}
  }else if e:=validatePublicHead(ctx,s);e!=nil{return State{},e}
 default:return State{},fmt.Errorf("unknown factory record schema")
 }
 if s.Schema!=PublicSchema&&s.Lifecycle!=nil{return State{},fmt.Errorf("public lifecycle on claim factory")}
 if err:=policy.ValidateRecord(s.Record,k.supply(ctx,denom).String());err!=nil{return State{},err}
 if !k.moduleBalance(ctx,denom).IsZero(){return State{},fmt.Errorf("unsettled factory module balance")}
 return s,nil
}
// validateReceipt checks canonical receipt fields and exact local supply
// deltas, not an inclusion proof or a complete authenticated journal.
// The current bank supply can differ from a historical receipt.
func(k Keeper) validateReceipt(ctx sdk.Context,id string,out Receipt)error{
 if !operationPattern.MatchString(id)||out.Operation!=id||out.ChainID!=k.chainID||out.Height<=0||out.Height>ctx.BlockHeight(){
  return fmt.Errorf("receipt identity mismatch")
 }
 s,err:=k.State(ctx,out.Denom);if err!=nil{return err}
 actor,err:=hex.DecodeString(out.Actor)
 if err!=nil||len(actor)!=20||hex.EncodeToString(actor)!=out.Actor{return fmt.Errorf("receipt actor")}
 // Use the existing SDK integer bound and require canonical decimals.
 // NewIntFromString alone accepts representations we do not persist.
 values:=[]string{out.Units,out.SupplyBefore,out.SupplyAfter,s.Record.Cap}
 n:=make([]sdkmath.Int,len(values))
 for i,value:=range values{
  if len(value)==0||len(value)>78{return fmt.Errorf("receipt amount")}
  v,ok:=sdkmath.NewIntFromString(value)
  if !ok||v.IsNegative()||v.String()!=value{return fmt.Errorf("receipt amount")}
  n[i]=v
 }
 units,before,after,cap:=n[0],n[1],n[2],n[3]
 if before.GT(cap)||after.GT(cap){return fmt.Errorf("receipt supply exceeds cap")}
 if s.Schema==PublicSchema{
  if out.Action=="register"{
   if out.Funding==nil||out.Lifecycle!=nil{return fmt.Errorf("public factory requires funded registration receipt")}
  }else if e:=validatePublicLifecycleReceipt(ctx,s,out);e!=nil{return e}
 }else if out.Lifecycle!=nil{return fmt.Errorf("public lifecycle on claim receipt")}
 if out.Funding!=nil{
  if out.Action!="register"{return fmt.Errorf("funding evidence on non-registration")}
  if err:=validateFundingReceipt(s,out);err!=nil{return err}
 }
 switch out.Action{
 case "register":
  if out.Actor!=s.Record.Creator||!units.IsZero()||!before.IsZero()||!after.IsZero(){return fmt.Errorf("registration receipt delta")}
 case "mint":
  // Compare subtraction after ordering so malicious receipts cannot
  // trigger an SDK integer overflow during validation.
  if out.Actor!=s.Record.Creator||!units.IsPositive()||after.LT(before)||!after.Sub(before).Equal(units){return fmt.Errorf("mint receipt delta")}
 case "burn":
  if !units.IsPositive()||before.LT(after)||!before.Sub(after).Equal(units){return fmt.Errorf("burn receipt delta")}
 case "close":
  if out.Actor!=s.Record.Creator||!units.IsZero()||!before.Equal(after)||!s.Record.MintClosed{return fmt.Errorf("closure receipt delta")}
 case "pause","resume","archive":
  if s.Schema!=PublicSchema||out.Actor!=s.Record.Creator||!units.IsZero()||!before.Equal(after){return fmt.Errorf("public status receipt delta")}
 default:return fmt.Errorf("unknown receipt action")
 }
 return nil
}
func(k Keeper) Operation(ctx sdk.Context,id string)(Receipt,error){
 var out Receipt
 if err:=k.checkContext(ctx);err!=nil{return out,err}
 if !operationPattern.MatchString(id){return out,fmt.Errorf("invalid operation id")}
 if err:=canonical(ctx.KVStore(k.key).Get(receiptKey(id)),&out);err!=nil{return Receipt{},err}
 if err:=k.validateReceipt(ctx,id,out);err!=nil{return Receipt{},err}
 return out,nil
}
func(k Keeper) begin(ctx sdk.Context,actor sdk.AccAddress,id string)error{
 if err:=k.checkContext(ctx);err!=nil{return err}
 if len(actor)!=20||!operationPattern.MatchString(id){return fmt.Errorf("invalid actor or operation")}
 if ctx.KVStore(k.key).Has(receiptKey(id)){return fmt.Errorf("factory operation replay")}
 return nil
}
func(k Keeper) save(ctx sdk.Context,s State,r Receipt)error{
 kv:=ctx.KVStore(k.key)
 if kv.Has(receiptKey(r.Operation)){return fmt.Errorf("factory operation replay")}
 a,e:=json.Marshal(s);if e!=nil{return e}
 b,e:=json.Marshal(r);if e!=nil{return e}
 var indexBytes []byte
 if r.Action=="register"{
  indexBytes,e=k.nextLaunchIndex(ctx,s,r);if e!=nil{return e}
  if e=k.stageLaunchPoints(ctx,s,r);e!=nil{return e}
 }
 if e=k.stageExecutionPoints(ctx,r);e!=nil{return e}
 kv.Set(recordKey(s.Record.Denom),a)
 kv.Set(receiptKey(r.Operation),b)
 if indexBytes!=nil{kv.Set([]byte(launchIndexKey),indexBytes)}
 return nil
}
func(k Keeper) authorize(ctx sdk.Context,actor sdk.AccAddress,s State)error{
 a,e:=k.authority.ReviewTokenAuthority(ctx,k.deposits,actor,s.Project,s.Record.Denom);if e!=nil{return e}
 if a.ChainID!=s.ChainID||a.Root!=s.Root||a.Project!=s.Project||a.Owner!=s.Record.Creator||
  a.Owner!=hex.EncodeToString(actor)||a.Denom!=s.Record.Denom||a.Cap!=s.Record.Cap||
  a.Decimals!=s.Record.Decimals||a.Slot!=s.Slot||a.Height!=ctx.BlockHeight(){
  return fmt.Errorf("factory charter authority mismatch")
 }
 return nil
}

// Register consumes the existing charter, not another registry reservation.
// It creates no supply. Bank metadata is checked for collisions but not set
// in this fixture. The host must authenticate actor and derive operation ID.
func(k Keeper) Register(ctx sdk.Context,actor sdk.AccAddress,id,project,subdenom string)(State,error){
 return k.register(ctx,actor,id,project,subdenom,nil)
}

// register is shared by the legacy claim fixture and the isolated funded
// fixture. No new public charter authority or production message route.
func(k Keeper) register(ctx sdk.Context,actor sdk.AccAddress,id,project,subdenom string,funding *LaunchFundingReceipt)(State,error){
 cache,publish:=ctx.CacheContext()
 if err:=k.begin(cache,actor,id);err!=nil{return State{},err}
 owner:=hex.EncodeToString(actor)
 denom,err:=policy.Denom(owner,subdenom);if err!=nil{return State{},err}
 if err=sdk.ValidateDenom(denom);err!=nil{return State{},err}
 if !projectPattern.MatchString(project)||cache.KVStore(k.key).Has(recordKey(denom))||
  !k.supply(cache,denom).IsZero()||!k.moduleBalance(cache,denom).IsZero(){return State{},fmt.Errorf("occupied factory denom")}
 if _,found:=k.bank.GetDenomMetaData(cache,denom);found{return State{},fmt.Errorf("occupied bank metadata")}
 a,err:=k.authority.ReviewTokenAuthority(cache,k.deposits,actor,project,denom);if err!=nil{return State{},err}
 record,err:=policy.Create(owner,subdenom,a.Cap,a.Decimals,policy.CreatorView{ClaimOwner:owner});if err!=nil{return State{},err}
 s:=State{Schema:Schema,ChainID:k.chainID,Root:creator.AssetRoot,Project:project,Slot:a.Slot,Record:record}
 if a.Slot==0||a.Slot>1000000||a.ChainID!=s.ChainID||a.Root!=s.Root||a.Project!=project||
  a.Owner!=owner||a.Denom!=denom||a.Height!=cache.BlockHeight(){return State{},fmt.Errorf("factory charter authority mismatch")}
 receipt:=Receipt{k.chainID,id,"register",denom,owner,"0","0","0",cache.BlockHeight(),funding,nil}
 if err=k.save(cache,s,receipt);err!=nil{return State{},err}
 if _,err=k.Operation(cache,id);err!=nil{return State{},err}
 publish();return s,nil
}

// Execute uses existing policy plans; no independent mint/cap arithmetic.
// Mint rechecks the funded charter every time. Holder burn and irreversible
// mint closure remain available even if a project is paused or de-funded.
// Admin rotation, metadata updates, IBC and fees are intentionally absent.
func(k Keeper) Execute(ctx sdk.Context,actor sdk.AccAddress,id,denom,action,units string)(Receipt,error){
 var empty Receipt
 cache,publish:=ctx.CacheContext()
 if err:=k.begin(cache,actor,id);err!=nil{return empty,err}
 s,err:=k.State(cache,denom);if err!=nil{return empty,err}
 if s.Schema==PublicSchema{return empty,fmt.Errorf("public factory lifecycle disabled")}
 owner:=hex.EncodeToString(actor)
 before:=k.supply(cache,denom)
 balance:=k.bank.GetBalance(cache,actor,denom).Amount
 var next policy.Record
 after:=before
 switch action{
 case "mint","burn":
  var p policy.Plan
  if action=="mint"{
   if err=k.authorize(cache,actor,s);err!=nil{return empty,err}
   p,err=policy.Mint(s.Record,owner,units,before.String())
  }else{
   p,err=policy.Burn(s.Record,owner,units,before.String(),k.bank.SpendableCoins(cache,actor).AmountOf(denom).String())
  }
  if err!=nil{return empty,err}
  n,ok:=sdkmath.NewIntFromString(p.Amount);if !ok{return empty,fmt.Errorf("invalid policy amount")}
  after,ok=sdkmath.NewIntFromString(p.ExpectedSupplyAfter);if !ok{return empty,fmt.Errorf("invalid policy supply")}
  coins:=sdk.NewCoins(sdk.NewCoin(denom,n))
  if action=="mint"{
   if err=k.bank.MintCoins(cache,ModuleName,coins);err!=nil{return empty,err}
   if !k.supply(cache,denom).Equal(after)||!k.moduleBalance(cache,denom).Equal(n){return empty,fmt.Errorf("mint delta mismatch")}
   if err=k.bank.SendCoinsFromModuleToAccount(cache,ModuleName,actor,coins);err!=nil{return empty,err}
   if !k.bank.GetBalance(cache,actor,denom).Amount.Equal(balance.Add(n)){return empty,fmt.Errorf("recipient delta mismatch")}
  }else{
   if err=k.bank.SendCoinsFromAccountToModule(cache,actor,ModuleName,coins);err!=nil{return empty,err}
   if !k.supply(cache,denom).Equal(before)||!k.moduleBalance(cache,denom).Equal(n)||
    !k.bank.GetBalance(cache,actor,denom).Amount.Equal(balance.Sub(n)){return empty,fmt.Errorf("burn transfer delta mismatch")}
   if err=k.bank.BurnCoins(cache,ModuleName,coins);err!=nil{return empty,err}
   if !k.bank.GetBalance(cache,actor,denom).Amount.Equal(balance.Sub(n)){return empty,fmt.Errorf("burn holder delta mismatch")}
  }
  next=p.Next
 case "close":
  if units!=""{return empty,fmt.Errorf("unexpected close amount")}
  next,err=policy.CloseMint(s.Record,owner,before.String());if err!=nil{return empty,err}
  units="0"
 default:return empty,fmt.Errorf("unknown factory action")
 }
 if !k.supply(cache,denom).Equal(after)||!k.moduleBalance(cache,denom).IsZero(){return empty,fmt.Errorf("factory settlement delta mismatch")}
 s.Record=next
 receipt:=Receipt{k.chainID,id,action,denom,owner,units,before.String(),after.String(),cache.BlockHeight(),nil,nil}
 if err=k.save(cache,s,receipt);err!=nil{return empty,err}
 if _,err=k.Operation(cache,id);err!=nil{return empty,err}
 publish();return receipt,nil
}
