package escrow

import (
 "context"
 "strings"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "sync/atomic"

 sdkmath "cosmossdk.io/math"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/cosmos/cosmos-sdk/types/address"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Native profile is isolated, not registered by chaind. The legacy fixture
// remains a separate store/denom. Caller MUST authenticate owner; K3.1B
// will exercise the actual signed Msg path. No new mint permissions.
const NativeFixtureStore = "citizen_native_fixture"
const nativeProfileKey = "native-profile/v1"

type NativeBank interface {
 Bank
 GetSupply(context.Context,string) sdk.Coin
}
func NativeVault(owner sdk.AccAddress)sdk.AccAddress{return address.Module(NativeFixtureStore,owner)}
func NativeDeposit()sdk.Coin{
 n,ok:=sdkmath.NewIntFromString(lock.NativeDepositUnits)
 if !ok{panic("invalid fixed native amount")}
 return sdk.NewCoin(lock.NativeDenom,n)
}
func NewNativeFixture(key *storetypes.KVStoreKey,bank NativeBank,chain string)(Keeper,error){
 if key==nil||key.Name()!=NativeFixtureStore||bank==nil||len(chain)==0||len(chain)>128{return Keeper{},fmt.Errorf("invalid native citizen fixture")}
 return Keeper{Key:key,Bank:bank,nativeChain:chain},nil
}
func(k Keeper) nativeIdentity(ctx sdk.Context)error{
 if k.nativeChain==""||k.Key==nil||k.Key.Name()!=NativeFixtureStore||ctx.ChainID()!=k.nativeChain||ctx.BlockHeight()<1||ctx.BlockTime().Unix()<=0{return fmt.Errorf("native citizen context mismatch")}
 if _,ok:=k.Bank.(NativeBank);!ok{return fmt.Errorf("native bank port required")};return nil
}
func(k Keeper) InitNativeFixture(ctx sdk.Context)error{
 if e:=k.nativeIdentity(ctx);e!=nil{return e}
 c,write:=ctx.CacheContext();kv:=c.KVStore(k.Key)
 it:=kv.Iterator(nil,nil);nonempty:=it.Valid();it.Close()
 if nonempty{return fmt.Errorf("native citizen store already initialized")}
 kv.Set([]byte(nativeProfileKey),[]byte(k.nativeChain));write();return nil
}
func(k Keeper) nativeCheck(ctx sdk.Context)error{
 if e:=k.nativeIdentity(ctx);e!=nil{return e}
 if string(ctx.KVStore(k.Key).Get([]byte(nativeProfileKey)))!=k.nativeChain{return fmt.Errorf("native citizen profile not initialized")};return nil
}

type nativePermitKey struct{}
type nativePermit struct{
 From,To,Chain,Denom,Units,Purpose string
 Height,Time int64
 TxHash [32]byte
 TxIndex int
 Mode sdk.ExecMode
 used atomic.Bool
}
func(p *nativePermit) matches(ctx sdk.Context,from,to sdk.AccAddress,coins sdk.Coins)bool{
 if p==nil||p.Chain!=ctx.ChainID()||p.Height!=ctx.BlockHeight()||p.Time!=ctx.BlockTime().UnixNano()||
  p.TxHash!=sha256.Sum256(ctx.TxBytes())||p.TxIndex!=ctx.TxIndex()||p.Mode!=ctx.ExecMode()||
  p.From!=string(from)||p.To!=string(to)||len(coins)!=1||coins[0].Amount.IsNil()||
  coins[0].Denom!=p.Denom||coins[0].Amount.String()!=p.Units{return false}
 switch p.Purpose{
 case "deposit":return len(from)==20&&to.Equals(NativeVault(from))
 case "refund":return len(to)==20&&from.Equals(NativeVault(to))
 default:return false
 }
}

// Only explicit nativeMove calls can deposit or debit the vault. The
// conservative test-only restriction denies unrelated 32-byte senders too;
// not a complete production bank-path policy. No history is written by hook.
func(k Keeper) nativeObserve(c context.Context,from,to sdk.AccAddress,coins sdk.Coins)(sdk.AccAddress,error){
 ctx:=sdk.UnwrapSDKContext(c)
 if e:=k.nativeCheck(ctx);e!=nil{return nil,e}
 if p,ok:=ctx.Value(nativePermitKey{}).(*nativePermit);ok{
  if p.matches(ctx,from,to,coins)&&p.used.CompareAndSwap(false,true){return to,nil}
  return nil,fmt.Errorf("native citizen transfer permit mismatch")
 }
 if len(from)==32||ctx.KVStore(k.Key).Has(from)||(len(from)==20&&to.Equals(NativeVault(from))){
  // Owner history is NOT itself a prohibition on ordinary owner sends.
  if len(from)==32||(len(from)==20&&to.Equals(NativeVault(from))){return nil,fmt.Errorf("native citizen direct transfer not authorized")}
 }
 return to,nil
}
func(k Keeper) nativeHistory(ctx sdk.Context,owner sdk.AccAddress)(lock.History,lock.Balance,[]byte,error){
 if e:=k.nativeCheck(ctx);e!=nil{return lock.History{},lock.Balance{},nil,e}
 if len(owner)!=20{return lock.History{},lock.Balance{},nil,fmt.Errorf("invalid native citizen owner")}
 kv:=ctx.KVStore(k.Key);raw:=kv.Get(owner);binding:=kv.Get(NativeVault(owner))
 if (len(raw)==0&&binding!=nil)||(len(raw)>0&&!owner.Equals(sdk.AccAddress(binding))){return lock.History{},lock.Balance{},nil,fmt.Errorf("native vault binding mismatch")}
 h,b,e:=lock.NativeHistory(hex.EncodeToString(owner),raw,ctx.BlockTime().Unix())
 return h,b,raw,e
}
// ReviewNativeVaultOwner resolves an existing fixture vault from its
// canonical reverse binding and owner journal. No new state or authority.
// Unregistered addresses are not evidence of absence of other custody roles.
func(k Keeper) ReviewNativeVaultOwner(ctx sdk.Context,vault sdk.AccAddress)(sdk.AccAddress,bool,error){
 if e:=k.nativeCheck(ctx);e!=nil{return nil,false,e}
 if len(vault)!=32{return nil,false,fmt.Errorf("invalid native vault address")}
 raw:=ctx.KVStore(k.Key).Get(vault)
 if raw==nil{return nil,false,nil}
 owner:=sdk.AccAddress(append([]byte(nil),raw...))
 if len(owner)!=20||!vault.Equals(NativeVault(owner)){return nil,false,fmt.Errorf("native vault reverse binding mismatch")}
 if _,_,_,e:=k.nativeHistory(ctx,owner);e!=nil{return nil,false,e}
 return owner,true,nil
}

// ReviewNativeHistory returns the validated existing append-only journal,
// without requiring current maturity or a currently funded vault. Used
// only to reconcile historical admission receipts; no authority granted.
func(k Keeper) ReviewNativeHistory(ctx sdk.Context,owner sdk.AccAddress)(lock.History,error){
 h,_,_,e:=k.nativeHistory(ctx,owner)
 return h,e
}

func(k Keeper) nativeSnapshot(ctx sdk.Context,owner sdk.AccAddress)(lock.NativeBalances,error){
 bank,ok:=k.Bank.(NativeBank);if !ok{return lock.NativeBalances{},fmt.Errorf("native bank port")}
 coins:=[]sdk.Coin{bank.GetBalance(ctx,owner,lock.NativeDenom),bank.GetBalance(ctx,NativeVault(owner),lock.NativeDenom),bank.GetSupply(ctx,lock.NativeDenom)}
 for _,c:=range coins{if c.Denom!=lock.NativeDenom||c.Amount.IsNil()||c.Amount.IsNegative(){return lock.NativeBalances{},fmt.Errorf("invalid native bank observation")}}
 sum,e:=coins[0].Amount.SafeAdd(coins[1].Amount);if e!=nil||sum.GT(coins[2].Amount){return lock.NativeBalances{},fmt.Errorf("native bank coverage")}
 return lock.NativeBalances{Owner:coins[0].Amount.String(),Vault:coins[1].Amount.String(),Supply:coins[2].Amount.String()},nil
}
func(k Keeper) nativeEligible(ctx sdk.Context,owner sdk.AccAddress)(lock.History,error){
 h,b,_,e:=k.nativeHistory(ctx,owner);if e!=nil{return lock.History{},e}
 snapshot,e:=k.nativeSnapshot(ctx,owner);if e!=nil{return lock.History{},e}
 held,ok:=sdkmath.NewIntFromString(snapshot.Vault)
 if !ok||held.LT(NativeDeposit().Amount)||!b.Eligible{return lock.History{},fmt.Errorf("native citizen not mature or underfunded")}
 return h,nil
}
// LockNative is an explicit test-only keeper operation, not a registered Msg.
func(k Keeper) LockNative(ctx sdk.Context,owner sdk.AccAddress)error{return k.nativeMove(ctx,owner,false)}
func(k Keeper) nativeMove(ctx sdk.Context,owner sdk.AccAddress,refund bool)error{
 c,write:=ctx.CacheContext()
 _,b,raw,e:=k.nativeHistory(c,owner);if e!=nil{return e}
 if len(raw)/8>=lock.NativeHistoryLimit{return fmt.Errorf("native citizen history capacity")}
 if refund{if _,e=k.nativeEligible(c,owner);e!=nil{return e}}else if b.Citizen!=0{return fmt.Errorf("duplicate native citizen deposit")}
 before,e:=k.nativeSnapshot(c,owner);if e!=nil{return e}
 vault:=NativeVault(owner);from,to:=owner,vault
 if refund{from,to=vault,owner}
 purpose:="deposit";if refund{purpose="refund"}
 coin:=NativeDeposit()
 p:=&nativePermit{From:string(from),To:string(to),Chain:c.ChainID(),Denom:coin.Denom,Units:coin.Amount.String(),Purpose:purpose,
 Height:c.BlockHeight(),Time:c.BlockTime().UnixNano(),TxHash:sha256.Sum256(c.TxBytes()),TxIndex:c.TxIndex(),Mode:c.ExecMode()}
 if e=k.Bank.SendCoins(c.WithValue(nativePermitKey{},p),from,to,sdk.NewCoins(coin));e!=nil{return e}
 if !p.used.Load(){return fmt.Errorf("native citizen transfer permit not consumed")}
 after,e:=k.nativeSnapshot(c,owner);if e!=nil{return e}
 if e=lock.CheckNativeDelta(before,after,refund);e!=nil{return e}
 kv:=c.KVStore(k.Key);kv.Set(vault,owner);kv.Set(owner,binary.BigEndian.AppendUint64(append([]byte(nil),raw...),uint64(c.BlockTime().Unix())))
 if _,_,_,e=k.nativeHistory(c,owner);e!=nil{return e}
 write();return nil
}

// ReviewNativeLifecycle exposes the existing journal-derived retention
// status. No extension transaction, new journal event or new lock term.
// Fail closed for an active but underfunded fixture vault.
func(k Keeper) ReviewNativeLifecycle(ctx sdk.Context,owner sdk.AccAddress)(lock.NativeLifecycle,error){
 _,_,raw,e:=k.nativeHistory(ctx,owner);if e!=nil{return lock.NativeLifecycle{},e}
 view,e:=lock.ReviewNativeLifecycle(hex.EncodeToString(owner),raw,ctx.BlockTime().Unix());if e!=nil{return lock.NativeLifecycle{},e}
 if view.Status!="unlocked"{
  snapshot,e:=k.nativeSnapshot(ctx,owner);if e!=nil{return lock.NativeLifecycle{},e}
  held,ok:=sdkmath.NewIntFromString(snapshot.Vault)
  if !ok||held.LT(NativeDeposit().Amount){return lock.NativeLifecycle{},fmt.Errorf("native citizen retention underfunded")}
 }
 return view,nil
}

// ReviewNativeLiabilities derives ALL active principal obligations in the
// bounded fixture store, including immature deposits. Registered vaults
// remain excluded from other module claims even after a refund. This is a
// read-only review, not a consensus scan, loan/reward gate or new ledger.
func(k Keeper) ReviewNativeLiabilities(ctx sdk.Context,other []monetary.NativeCustodyClaim)(result []monetary.NativeCustodyClaim,err error){
 if e:=k.nativeCheck(ctx);e!=nil{return nil,e}
 if len(other)>100000{return nil,fmt.Errorf("native liability claim bound")}
 const maxOwners=4096
 owners:=[]sdk.AccAddress{}
 vaults:=map[string]bool{}
 it:=ctx.KVStore(k.Key).Iterator(nil,nil)
 defer func(){if e:=it.Close();err==nil&&e!=nil{result=nil;err=e}}()
 rows:=0
 for ;it.Valid();it.Next(){
  if e:=it.Error();e!=nil{return nil,e}
  rows++;if rows>2*maxOwners+1{return nil,fmt.Errorf("native liability scan bound")}
  key:=it.Key()
  if string(key)==nativeProfileKey{continue}
  switch len(key){
  case 20:owners=append(owners,sdk.AccAddress(append([]byte(nil),key...)))
  case 32:
   addr:=sdk.AccAddress(append([]byte(nil),key...))
   _,found,e:=k.ReviewNativeVaultOwner(ctx,addr);if e!=nil{return nil,e};if !found{return nil,fmt.Errorf("native liability missing binding")}
   vaults[hex.EncodeToString(addr)]=true
  default:return nil,fmt.Errorf("unexpected native liability key")
  }
 }
 // SDK cacheMergeIterator.Error reports invalid on ordinary exhaustion.
 // The iterator's contract is to traverse while Valid, not call Error
 // after Next has exhausted it. Binding checks and Close still fail closed.
 if len(owners)>maxOwners||len(owners)!=len(vaults){return nil,fmt.Errorf("native liability binding count")}
 claims:=make([]monetary.NativeCustodyClaim,0,len(owners))
 for _,owner:=range owners{
  who:=hex.EncodeToString(owner);vault:=hex.EncodeToString(NativeVault(owner))
  if !vaults[vault]{return nil,fmt.Errorf("native liability owner binding missing")}
  view,e:=k.ReviewNativeLifecycle(ctx,owner);if e!=nil{return nil,e}
  if view.Status!="unlocked"{
   claims=append(claims,monetary.NativeCustodyClaim{ID:"citizen/"+who,Module:"citizen",Owner:who,Custody:vault,Units:NativeDeposit().Amount.String()})
  }
 }
 for _,c:=range other{
  if vaults[c.Custody]||c.Module=="citizen"||strings.HasPrefix(c.ID,"citizen/"){return nil,fmt.Errorf("Citizen custody reserved for principal")}
 }
 return claims,nil
}
