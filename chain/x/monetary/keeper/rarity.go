package keeper

import(
 "encoding/hex"
 "encoding/json"
 "fmt"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)

const maxRarityAge uint64=10000
type RarityClaim struct{Owner string;Amount sdkmath.Int;Claimed bool}
type RarityFund struct{
 Fund eligibility.Fund
 Expiry uint64
 Remaining sdkmath.Int
 Claims []RarityClaim
 Closed bool
}
func(k Keeper) rarityHeld(ctx sdk.Context)(sdkmath.Int,error){
 raw:=ctx.KVStore(k.key).Get([]byte("rarity-held/v1"))
 if raw==nil{return sdkmath.ZeroInt(),nil}
 n,ok:=sdkmath.NewIntFromString(string(raw))
 if !ok||n.IsNegative(){return sdkmath.ZeroInt(),fmt.Errorf("invalid held amount")}
 return n,nil
}
func rarityKey(slot uint64)[]byte{return []byte(fmt.Sprintf("rarity-fund/v1/%020d",slot))}
func(k Keeper) RarityFund(ctx sdk.Context,slot uint64)(RarityFund,error){
 var f RarityFund
 if err:=k.checkContext(ctx);err!=nil{return f,err}
 raw:=ctx.KVStore(k.key).Get(rarityKey(slot))
 if raw==nil||len(raw)>200000{return f,fmt.Errorf("unknown or oversized fund")}
 if err:=json.Unmarshal(raw,&f);err!=nil{return f,err}
 if f.Fund.Slot!=slot||f.Fund.Chain!=k.config.ChainID||f.Fund.Root!=k.config.Root||
  f.Fund.Policy!=rarity.PolicyV1||!validBurnID(f.Fund.BlockHash)||
  f.Fund.Height<uint64(k.config.StartHeight)||ctx.BlockHeight()<k.config.StartHeight||
  f.Fund.Height>=uint64(ctx.BlockHeight())||f.Fund.Ordinal!=f.Fund.Height-uint64(k.config.StartHeight)+1{
  return f,fmt.Errorf("invalid fund identity")
 }
 if _,err:=ValidateRarityEntitlements(f,uint64(ctx.BlockHeight()-k.config.StartHeight)+1);err!=nil{return f,err}
 return f,nil
}
func(k Keeper) saveFund(ctx sdk.Context,f RarityFund,held sdkmath.Int)error{
 raw,err:=json.Marshal(f);if err!=nil{return err}
 if len(raw)>200000||held.IsNegative(){return fmt.Errorf("invalid fund size or reserve")}
 store:=ctx.KVStore(k.key)
 store.Set(rarityKey(f.Fund.Slot),raw)
 store.Set([]byte("rarity-held/v1"),[]byte(held.String()))
 // Legacy stores are not implicitly marked complete by a single write.
 // Fresh stores and explicitly rebuilt stores maintain the full index.
 if string(store.Get([]byte(expiryVersion)))=="1"{
  key:=expiryKey(f.Expiry,f.Fund.Slot)
  if f.Closed{store.Delete(key)}else{store.Set(key,[]byte("1"))}
 }
 return nil
}
func(k Keeper) currentOrdinal(ctx sdk.Context,s State)bool{
 return ctx.BlockHeight()>=k.config.StartHeight&&uint64(ctx.BlockHeight()-k.config.StartHeight)+1==s.Ordinal
}
// ReserveRarity combines signed admission and reservation atomically. Budget,
// minimum fee, resolver and expiry are privileged policy inputs, not user
// supplied economic authority. One immutable fund per global slot.
// Candidate rule: reserve once after the fund block has committed.
func(k Keeper) ReserveRarity(ctx sdk.Context,resolver eligibility.Resolver,f eligibility.Fund,minimum,budget sdkmath.Int,expiry uint64,claims []eligibility.Signed)error{
 cache,write:=ctx.CacheContext()
 s,err:=k.State(cache);if err!=nil{return err}
 if err=k.invariant(cache,s);err!=nil{return err}
 if !k.currentOrdinal(cache,s)||f.Chain!=k.config.ChainID||f.Root!=k.config.Root||
 f.Height<uint64(k.config.StartHeight)||f.Height>=uint64(cache.BlockHeight())||
 f.Ordinal!=f.Height-uint64(k.config.StartHeight)+1||f.Slot!=f.Ordinal||
 f.Ordinal>=s.Ordinal||s.Ordinal-f.Ordinal>maxRarityAge||
 expiry<=s.Ordinal||expiry-s.Ordinal>maxRarityAge||budget.IsNil()||!budget.IsPositive()||
 cache.KVStore(k.key).Has(rarityKey(f.Slot)){return fmt.Errorf("invalid or duplicate rarity fund")}
 held,err:=k.rarityHeld(cache);if err!=nil{return err}
 ceiling,err:=RarityBudgetAt(f.Ordinal,s.Genesis);if err!=nil{return err}
 if budget.GT(ceiling){return fmt.Errorf("rarity budget exceeds historical slot allocation")}
 if budget.GT(k.balance(cache,ModuleName+"_rarity").Sub(held)){return fmt.Errorf("unfunded rarity budget")}
 admitted,err:=eligibility.AdmitOnce(cache,k.key,resolver,f,k.config.Denom,minimum,claims);if err!=nil{return err}
 count:=int64(len(admitted))
 each:=budget.QuoRaw(count);remainder:=budget.Sub(each.MulRaw(count)).Int64()
 if each.IsZero(){return fmt.Errorf("budget below participant count")}
 rec:=RarityFund{Fund:f,Expiry:expiry,Remaining:budget}
 // AdmitOnce returns canonical transaction index order. Equal shares;
 // leftover base units go to earliest admitted transaction indices.
 for i,r:=range admitted{
  n:=each;if int64(i)<remainder{n=n.AddRaw(1)}
  rec.Claims=append(rec.Claims,RarityClaim{r.Owner,n,false})
 }
 if err=k.saveFund(cache,rec,held.Add(budget));err!=nil{return err}
 if err=k.invariant(cache,s);err!=nil{return err}
 write();return nil
}
// ClaimRarity always pays the pre-bound owner, never the caller or an
// arbitrary destination. Anyone may relay this fixed-destination operation.
func(k Keeper) ClaimRarity(ctx sdk.Context,slot uint64,owner string)error{
 b,err:=k.settlement();if err!=nil{return err}
 cache,write:=ctx.CacheContext()
 s,err:=k.State(cache);if err!=nil{return err}
 if !k.currentOrdinal(cache,s){return fmt.Errorf("invalid settlement height")}
 if err=k.invariant(cache,s);err!=nil{return err}
 f,err:=k.RarityFund(cache,slot);if err!=nil{return err}
 if f.Closed||s.Ordinal>=f.Expiry{return fmt.Errorf("closed or expired fund")}
 addr,err:=hex.DecodeString(owner)
 if err!=nil||len(addr)!=20||hex.EncodeToString(addr)!=owner{return fmt.Errorf("invalid owner")}
 held,err:=k.rarityHeld(cache);if err!=nil{return err}
 for i,c:=range f.Claims{
  if c.Owner!=owner{continue}
  if c.Claimed||c.Amount.IsNil()||!c.Amount.IsPositive()||held.LT(c.Amount)||f.Remaining.LT(c.Amount){return fmt.Errorf("invalid or claimed entitlement")}
  reserve:=k.balance(cache,ModuleName+"_rarity")
  recipient:=k.bank.GetBalance(cache,sdk.AccAddress(addr),k.config.Denom).Amount
  supply:=k.bank.GetSupply(cache,k.config.Denom).Amount
  if err=b.SendCoinsFromModuleToAccount(cache,ModuleName+"_rarity",sdk.AccAddress(addr),k.coins(c.Amount));err!=nil{return err}
  if !k.balance(cache,ModuleName+"_rarity").Equal(reserve.Sub(c.Amount))||
   !k.bank.GetBalance(cache,sdk.AccAddress(addr),k.config.Denom).Amount.Equal(recipient.Add(c.Amount))||
   !k.bank.GetSupply(cache,k.config.Denom).Amount.Equal(supply){
   return fmt.Errorf("rarity payout bank delta mismatch")
  }
  f.Claims[i].Claimed=true;f.Remaining=f.Remaining.Sub(c.Amount);f.Closed=f.Remaining.IsZero()
  if err=k.saveFund(cache,f,held.Sub(c.Amount));err!=nil{return err}
  if err=k.invariant(cache,s);err!=nil{return err}
  write();return nil
 }
 return fmt.Errorf("owner not admitted")
}
func(k Keeper) ExpireRarity(ctx sdk.Context,slot uint64)error{
 cache,write:=ctx.CacheContext()
 s,err:=k.State(cache);if err!=nil{return err}
 if !k.currentOrdinal(cache,s){return fmt.Errorf("invalid settlement height")}
 if err=k.invariant(cache,s);err!=nil{return err}
 f,err:=k.RarityFund(cache,slot);if err!=nil{return err}
 if f.Closed||s.Ordinal<f.Expiry{return fmt.Errorf("closed or early expiry")}
 held,err:=k.rarityHeld(cache);if err!=nil{return err}
 if held.LT(f.Remaining){return fmt.Errorf("reserve underflow")}
 remaining:=f.Remaining;f.Remaining=sdkmath.ZeroInt();f.Closed=true
 if err=k.saveFund(cache,f,held.Sub(remaining));err!=nil{return err}
 if err=k.invariant(cache,s);err!=nil{return err}
 write();return nil
}
