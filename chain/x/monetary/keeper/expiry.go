package keeper

import(
 "fmt"
 "strconv"
 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
)

const expiryPrefix="rarity-expiry/v1/"
const expiryVersion="rarity-expiry-version"
const maxExpiryBatch uint64=16
const NativeExpiryBatch uint64=8

func expiryKey(expiry,slot uint64)[]byte{
 return []byte(fmt.Sprintf("%s%020d/%020d",expiryPrefix,expiry,slot))
}
func parseExpiryKey(key []byte)(uint64,uint64,error){
 s:=string(key)
 if len(s)!=len(expiryPrefix)+41||s[:len(expiryPrefix)]!=expiryPrefix||s[len(expiryPrefix)+20]!='/'{
  return 0,0,fmt.Errorf("invalid expiry key")
 }
 expiry,e:=strconv.ParseUint(s[len(expiryPrefix):len(expiryPrefix)+20],10,64)
 slot,f:=strconv.ParseUint(s[len(expiryPrefix)+21:],10,64)
 if e!=nil||f!=nil||expiry==0||slot==0||string(expiryKey(expiry,slot))!=s{return 0,0,fmt.Errorf("invalid expiry identity")}
 return expiry,slot,nil
}

type ExpiryResult struct{
 Ordinal uint64
 Released sdkmath.Int
 Slots []uint64
 MoreDue bool
}

// ProcessRarityExpiries runs only against an initialized index. It reads
// at most limit+1 ordered keys, closes the iterator before writes and
// commits the entire bounded batch or nothing. Claims already reject
// expired ordinals even if a backlog delays reserve release.
func(k Keeper) ProcessRarityExpiries(ctx sdk.Context,limit uint64)(ExpiryResult,error){
 out:=ExpiryResult{Released:sdkmath.ZeroInt(),Slots:[]uint64{}}
 fail:=func(err error)(ExpiryResult,error){return ExpiryResult{},err}
 if limit==0||limit>maxExpiryBatch{return fail(fmt.Errorf("expiry batch limit"))}
 cache,write:=ctx.CacheContext()
 s,err:=k.State(cache);if err!=nil{return fail(err)}
 if !k.currentOrdinal(cache,s){return fail(fmt.Errorf("expiry ordinal mismatch"))}
 if err=k.invariant(cache,s);err!=nil{return fail(err)}
 store:=cache.KVStore(k.key)
 if string(store.Get([]byte(expiryVersion)))!="1"{return fail(fmt.Errorf("expiry index requires explicit migration"))}
 out.Ordinal=s.Ordinal
 prefix:=[]byte(expiryPrefix);end:=append([]byte{},prefix...);end[len(end)-1]++
 it:=store.Iterator(prefix,end)
 closed:=false;defer func(){if !closed{_ = it.Close()}}()
 type entry struct{expiry,slot uint64}
 rows:=[]entry{}
 for ;it.Valid();it.Next(){
  if err:=it.Error();err!=nil{return fail(err)}
  expiry,slot,err:=parseExpiryKey(it.Key());if err!=nil{return fail(err)}
  if string(it.Value())!="1"{return fail(fmt.Errorf("invalid expiry index value"))}
  if expiry>s.Ordinal{break}
  if uint64(len(rows))==limit{out.MoreDue=true;break}
  rows=append(rows,entry{expiry,slot})
 }
 err=it.Close();closed=true;if err!=nil{return fail(err)}
 for _,row:=range rows{
  fund,err:=k.RarityFund(cache,row.slot);if err!=nil{return fail(err)}
  if fund.Closed||fund.Expiry!=row.expiry||!fund.Remaining.IsPositive(){return fail(fmt.Errorf("expiry index and fund mismatch"))}
  if err=k.ExpireRarity(cache,row.slot);err!=nil{return fail(err)}
  out.Released=out.Released.Add(fund.Remaining)
  out.Slots=append(out.Slots,row.slot)
 }
 if err=k.invariant(cache,s);err!=nil{return fail(err)}
 write();return out,nil
}

// RebuildRarityExpiryIndex is an explicit privileged migration for old
// stores. It is intentionally bounded; a larger legacy history needs
// a separately reviewed paginated migration. No implicit partial index.
func(k Keeper) RebuildRarityExpiryIndex(ctx sdk.Context,maxFunds uint64)error{
 if maxFunds==0||maxFunds>10000{return fmt.Errorf("expiry rebuild budget")}
 cache,write:=ctx.CacheContext()
 s,err:=k.State(cache);if err!=nil{return err}
 if err=k.invariant(cache,s);err!=nil{return err}
 store:=cache.KVStore(k.key)
 if store.Has([]byte(expiryVersion)){return fmt.Errorf("expiry index already initialized")}
 prefix:=[]byte(expiryPrefix);end:=append([]byte{},prefix...);end[len(end)-1]++
 existing:=store.Iterator(prefix,end);has:=existing.Valid()
 if err=existing.Close();err!=nil{return err}
 if has{return fmt.Errorf("unexpected legacy expiry entries")}
 prefix=[]byte("rarity-fund/v1/");end=append([]byte{},prefix...);end[len(end)-1]++
 it:=store.Iterator(prefix,end)
 closed:=false;defer func(){if !closed{_ = it.Close()}}()
 held:=sdkmath.ZeroInt()
 rows:=[][]byte{};var count uint64
 for ;it.Valid();it.Next(){
  if err=it.Error();err!=nil{return err}
  count++;if count>maxFunds{return fmt.Errorf("expiry rebuild incomplete")}
  key:=string(it.Key())
  if len(key)!=len(prefix)+20{return fmt.Errorf("invalid fund key")}
  slot,err:=strconv.ParseUint(key[len(prefix):],10,64)
  if err!=nil||slot==0||key!=string(rarityKey(slot)){return fmt.Errorf("invalid fund slot")}
  f,err:=k.RarityFund(cache,slot);if err!=nil{return err}
  if f.Expiry==0||f.Closed!=f.Remaining.IsZero(){return fmt.Errorf("invalid legacy fund state")}
  if f.Closed{continue}
  held=held.Add(f.Remaining)
  rows=append(rows,expiryKey(f.Expiry,slot))
 }
 err=it.Close();closed=true;if err!=nil{return err}
 actual,err:=k.rarityHeld(cache);if err!=nil{return err}
 if !held.Equal(actual){return fmt.Errorf("legacy held reserve mismatch")}
 for _,key:=range rows{store.Set(key,[]byte("1"))}
 store.Set([]byte(expiryVersion),[]byte("1"))
 write();return nil
}
