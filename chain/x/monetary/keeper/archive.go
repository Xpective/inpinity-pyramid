package keeper

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "strconv"
 "strings"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
)

const StoreArchiveSchema="inpinity.monetary-store-archive.v1"
const maxArchiveBytes=16*1024*1024
const maxArchiveRows=20000

type ArchiveRow struct{Key,Value []byte}
type ArchiveBalance struct{Name,Amount string}
type StoreArchive struct{
 Schema string
 Config Config
 Height int64
 Supply string
 Balances []ArchiveBalance
 Rows []ArchiveRow
}

// StoreArchive contains exact monetary KV bytes, not a complete SDK state
// export or a proof of the canonical AppHash. The external pin must be
// obtained from a trusted source at the intended committed height. No
// auth, bank, distribution, staking or consensus keys are exported here.
func archiveDigest(raw []byte)string{
 h:=sha256.New()
 h.Write([]byte(StoreArchiveSchema+"\x00"));h.Write(raw)
 return hex.EncodeToString(h.Sum(nil))
}
func validArchiveKey(key []byte)bool{
 if len(key)==0||len(key)>160{return false}
 s:=string(key)
 for _,c:=range s{if c<33||c>126{return false}}
 switch s{
 case "state/v1","state/v2","rarity-held/v1",expiryVersion,gatewaySequenceKey:return true
 }
 for _,p:=range []string{burnPrefix,expiryPrefix,"rarity-fund/v1/","observed/v1/","fund/","tx/","validator-reward/v1/"}{
  if strings.HasPrefix(s,p)&&len(s)>len(p){return true}
 }
 return false
}
func(k Keeper) archiveBalances(ctx sdk.Context)[]ArchiveBalance{
 out:=[]ArchiveBalance{{ModuleName,k.balance(ctx,ModuleName).String()}}
 for _,name:=range buckets{
  module:=ModuleName+"_"+name
  out=append(out,ArchiveBalance{module,k.balance(ctx,module).String()})
 }
 return out
}

// Validate funds and expiry membership without changing their bytes.
// Historical admissions, receipts and other replay markers are preserved
// byte-for-byte; this is not independent authentication of their origin.
func(k Keeper) validateArchiveState(ctx sdk.Context,rows []ArchiveRow)error{
 if _,err:=k.VerifyBlockSettlement(ctx);err!=nil{return err}
 if _,err:=k.AuditBurns(ctx,10000);err!=nil{return err}
 store:=ctx.KVStore(k.key)
 if string(store.Get([]byte(expiryVersion)))!="1"{return fmt.Errorf("archive requires complete expiry index")}
 s,err:=k.State(ctx);if err!=nil{return err}
 if raw:=store.Get([]byte(gatewaySequenceKey));raw!=nil{
  seq,err:=strconv.ParseUint(string(raw),10,64)
  if err!=nil||seq==0||strconv.FormatUint(seq,10)!=string(raw){return fmt.Errorf("invalid archive burn gateway sequence")}
 }
 held:=sdkmath.ZeroInt()
 expected:=map[string]bool{}
 found:=map[string]bool{}
 for _,row:=range rows{
  key:=string(row.Key)
  if strings.HasPrefix(key,expiryPrefix){
   if _,_,err:=parseExpiryKey(row.Key);err!=nil||string(row.Value)!="1"{return fmt.Errorf("invalid archive expiry entry")}
   found[key]=true
  }
  if !strings.HasPrefix(key,"rarity-fund/v1/"){continue}
  var f RarityFund
  if err=json.Unmarshal(row.Value,&f);err!=nil{return err}
  if !bytes.Equal(row.Key,rarityKey(f.Fund.Slot))||f.Fund.Slot==0||f.Fund.Slot!=f.Fund.Ordinal||
   f.Fund.Chain!=k.config.ChainID||f.Fund.Root!=k.config.Root||
   f.Fund.Height<uint64(k.config.StartHeight)||f.Fund.Height>uint64(ctx.BlockHeight())||
   f.Fund.Ordinal!=f.Fund.Height-uint64(k.config.StartHeight)+1||f.Fund.Ordinal>=s.Ordinal||
   f.Expiry<=f.Fund.Ordinal||f.Remaining.IsNil()||f.Remaining.IsNegative()||
   f.Closed!=f.Remaining.IsZero()||len(f.Claims)==0||len(f.Claims)>1000{
   return fmt.Errorf("archive fund identity")
  }
  if _,err=ValidateRarityEntitlements(f,s.Ordinal);err!=nil{return err}
  owners:=map[string]bool{};unclaimed:=sdkmath.ZeroInt()
  for _,c:=range f.Claims{
   addr,err:=hex.DecodeString(c.Owner)
   if err!=nil||len(addr)!=20||hex.EncodeToString(addr)!=c.Owner||owners[c.Owner]||
    c.Amount.IsNil()||!c.Amount.IsPositive()||c.Amount.GT(s.Gross){return fmt.Errorf("archive claim identity")}
   owners[c.Owner]=true
   if !c.Claimed{
    if c.Amount.GT(s.Gross.Sub(unclaimed)){return fmt.Errorf("archive claim sum exceeds gross")}
    unclaimed=unclaimed.Add(c.Amount)
   }
  }
  if !f.Closed{
   if !unclaimed.Equal(f.Remaining)||f.Remaining.GT(s.Gross.Sub(held)){return fmt.Errorf("archive held reserve mismatch")}
   held=held.Add(f.Remaining);expected[string(expiryKey(f.Expiry,f.Fund.Slot))]=true
  }else if unclaimed.IsPositive()&&s.Ordinal<f.Expiry{return fmt.Errorf("archive prematurely closed fund")}
 }
 actual,err:=k.rarityHeld(ctx);if err!=nil{return err}
 if !held.Equal(actual)||len(expected)!=len(found){return fmt.Errorf("archive reserve or expiry index mismatch")}
 for key:=range expected{if !found[key]{return fmt.Errorf("archive missing expiry entry")}}
 return nil
}

// ExportStore is deliberately bounded and fails rather than truncating.
// Invoke only at a committed historical context (or a disposable test
// cache). Production-scale archival requires a paginated, pinned protocol.
func(k Keeper) ExportStore(ctx sdk.Context)([]byte,string,error){
 fail:=func(err error)([]byte,string,error){return nil,"",err}
 if err:=k.checkContext(ctx);err!=nil{return fail(err)}
 out:=StoreArchive{Schema:StoreArchiveSchema,Config:k.config,Height:ctx.BlockHeight(),
  Supply:k.bank.GetSupply(ctx,k.config.Denom).Amount.String(),Balances:k.archiveBalances(ctx),Rows:[]ArchiveRow{}}
 it:=ctx.KVStore(k.key).Iterator(nil,nil)
 closed:=false;defer func(){if !closed{_ = it.Close()}}()
 size:=0
 for ;it.Valid();it.Next(){
  if err:=it.Error();err!=nil{return fail(err)}
  key,value:=it.Key(),it.Value()
  size+=len(key)+len(value)
  if len(out.Rows)==maxArchiveRows||size>maxArchiveBytes/2||!validArchiveKey(key)||len(value)==0||len(value)>200000{
   return fail(fmt.Errorf("archive row/size/key limit"))
  }
  out.Rows=append(out.Rows,ArchiveRow{bytes.Clone(key),bytes.Clone(value)})
 }
 err:=it.Close();closed=true;if err!=nil{return fail(err)}
 if err=k.validateArchiveState(ctx,out.Rows);err!=nil{return fail(err)}
 raw,err:=json.Marshal(out);if err!=nil{return fail(err)}
 if len(raw)>maxArchiveBytes{return fail(fmt.Errorf("archive byte limit"))}
 return raw,archiveDigest(raw),nil
}

// ImportStore is a privileged recovery primitive for an EMPTY monetary
// store with the same chain, denomination, height and already-restored
// SDK bank backing. It neither mints nor adjusts a balance. It must not be
// called as a public Msg, InitGenesis fallback or live upgrade.
func(k Keeper) ImportStore(ctx sdk.Context,raw []byte,expected string)error{
 if len(raw)==0||len(raw)>maxArchiveBytes||!validBurnID(expected)||archiveDigest(raw)!=expected{return fmt.Errorf("archive pin or size")}
 if err:=k.checkContext(ctx);err!=nil{return err}
 var doc StoreArchive
 if err:=json.Unmarshal(raw,&doc);err!=nil{return err}
 canonical,err:=json.Marshal(doc);if err!=nil||!bytes.Equal(canonical,raw){return fmt.Errorf("noncanonical archive encoding")}
 if doc.Schema!=StoreArchiveSchema||doc.Config!=k.config||doc.Height!=ctx.BlockHeight()||
  doc.Supply!=k.bank.GetSupply(ctx,k.config.Denom).Amount.String()||len(doc.Rows)==0||len(doc.Rows)>maxArchiveRows{
  return fmt.Errorf("archive context or bank backing mismatch")
 }
 balances:=k.archiveBalances(ctx)
 if len(balances)!=len(doc.Balances){return fmt.Errorf("archive balance count")}
 for i,v:=range balances{if v!=doc.Balances[i]{return fmt.Errorf("archive module balance mismatch")}}
 cache,write:=ctx.CacheContext();store:=cache.KVStore(k.key)
 it:=store.Iterator(nil,nil);occupied:=it.Valid()
 if err=it.Close();err!=nil{return err}
 if occupied{return fmt.Errorf("archive target store must be empty")}
 size:=0;var prior []byte
 for _,row:=range doc.Rows{
  size+=len(row.Key)+len(row.Value)
  if size>maxArchiveBytes/2||!validArchiveKey(row.Key)||len(row.Value)==0||len(row.Value)>200000||
   (prior!=nil&&bytes.Compare(prior,row.Key)>=0){return fmt.Errorf("archive row order or limit")}
  store.Set(row.Key,row.Value);prior=row.Key
 }
 if err=k.validateArchiveState(cache,doc.Rows);err!=nil{return err}
 // Re-export in the cache to check complete byte preservation.
 roundtrip,pin,err:=k.ExportStore(cache)
 if err!=nil{return err}
 if pin!=expected||!bytes.Equal(raw,roundtrip){return fmt.Errorf("archive roundtrip mismatch")}
 write();return nil
}
