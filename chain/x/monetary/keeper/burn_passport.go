package keeper

import(
 "encoding/hex"
 "encoding/json"
 "fmt"
 "sort"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

const burnPrefix="external-burn/v1/"
const BurnPassportSchema="inpinity.burn-passport.v2"

// BurnPassport is persisted at the existing globally unique operation
// key in the same SDK cache as the actual burn. It never authenticates
// the underlying infraction on its own; its producer must be trusted.
type BurnPassport struct{
 Schema,OperationID,Chain,Root,Denom,Kind string
 Height int64
 Ordinal uint64
 Amount,SupplyBefore,SupplyAfter,Gross,ExternalBefore,ExternalAfter sdkmath.Int
}
type legacyBurn struct{Kind string;Amount sdkmath.Int;Height int64}
type BurnAudit struct{
 Records,LegacyRecords,PassportRecords uint64
 ExternalBurned,RegularBurned,TotalBurned,Gross,Net sdkmath.Int
}

func validBurnID(id string)bool{
 b,err:=hex.DecodeString(id)
 return err==nil&&len(b)==32&&hex.EncodeToString(b)==id
}
func validBurnKind(kind string)bool{
 switch kind{
 case "staking","staking-historical","staking-bank","voluntary","humanity",govtypes.ModuleName,authtypes.FeeCollectorName:return true
 default:return false
 }
}

// AuditBurns is a bounded diagnostic, not a consensus hook. It preserves
// old three-field records without inventing their missing provenance.
// Incomplete scans fail closed. For production-scale history use a
// paginated authenticated archive; no unbounded per-block scan.
func(k Keeper) AuditBurns(ctx sdk.Context,maxRecords uint64)(BurnAudit,error){
 var out BurnAudit
 fail:=func(reason string)(BurnAudit,error){return BurnAudit{},fmt.Errorf("burn audit: %s",reason)}
 if maxRecords==0||maxRecords>10000{return fail("invalid record budget")}
 s,err:=k.State(ctx);if err!=nil{return out,err}
 if err=k.invariant(ctx,s);err!=nil{return out,err}
 prefix:=[]byte(burnPrefix);end:=append([]byte{},prefix...);end[len(end)-1]++
 it:=ctx.KVStore(k.key).Iterator(prefix,end)
 closed:=false;defer func(){if !closed{_ = it.Close()}}()
 sum:=sdkmath.ZeroInt()
 legacyTotal:=sdkmath.ZeroInt()
 // Bounded by maxRecords. Keep only the counters and height needed
 // for the independent interval audit, not a second persisted journal.
 type interval struct{before,after sdkmath.Int;height int64}
 intervals:=make([]interval,0)
 for ;it.Valid();it.Next(){
  if err:=it.Error();err!=nil{return out,err}
  if out.Records==maxRecords{return fail("incomplete record scan")}
  key:=string(it.Key())
  if len(key)!=len(burnPrefix)+64||!validBurnID(key[len(burnPrefix):])||len(it.Value())>4096{return fail("invalid record key or size")}
  var header struct{Schema string}
  if err=json.Unmarshal(it.Value(),&header);err!=nil{return out,err}
  var n sdkmath.Int
  if header.Schema==""{
   var r legacyBurn
   if err=json.Unmarshal(it.Value(),&r);err!=nil{return out,err}
   if !validBurnKind(r.Kind)||r.Amount.IsNil()||r.Amount.IsNegative()||
    r.Height<k.config.StartHeight||r.Height>ctx.BlockHeight(){return fail("invalid legacy record")}
   n=r.Amount;out.LegacyRecords++
  }else{
   var r BurnPassport
   if err=json.Unmarshal(it.Value(),&r);err!=nil{return out,err}
   if r.Schema!=BurnPassportSchema||r.OperationID!=key[len(burnPrefix):]||
    r.Chain!=k.config.ChainID||r.Root!=k.config.Root||r.Denom!=k.config.Denom||
    !validBurnKind(r.Kind)||r.Height<k.config.StartHeight||r.Height>ctx.BlockHeight()||r.Ordinal>s.Ordinal||
    r.Ordinal!=uint64(r.Height-k.config.StartHeight)+1{
    return fail("passport identity")
   }
   for _,v:=range []sdkmath.Int{r.Amount,r.SupplyBefore,r.SupplyAfter,r.Gross,r.ExternalBefore,r.ExternalAfter}{
    if v.IsNil()||v.IsNegative()||v.GT(s.Gross){return fail("invalid passport amount")}
   }
   if r.SupplyBefore.GT(r.Gross)||r.Amount.GT(r.SupplyBefore)||
    !r.SupplyBefore.Sub(r.Amount).Equal(r.SupplyAfter)||
    !r.ExternalBefore.Add(r.Amount).Equal(r.ExternalAfter)||r.ExternalAfter.GT(s.ExternalBurned){
    return fail("passport delta")
   }
   historical:=monetary.Project(r.Ordinal,s.Genesis.BigInt())
   expectedGross,regular:=amount(historical.Gross),amount(historical.Burned)
   if !r.Gross.Equal(expectedGross)||r.ExternalBefore.GT(expectedGross.Sub(regular))||
    !expectedGross.Sub(regular).Sub(r.ExternalBefore).Equal(r.SupplyBefore){
    return fail("passport historical supply mismatch")
   }
   n=r.Amount;out.PassportRecords++
   intervals=append(intervals,interval{r.ExternalBefore,r.ExternalAfter,r.Height})
  }
  if n.GT(s.ExternalBurned.Sub(sum)){return fail("record total exceeds external burns")}
  sum=sum.Add(n);out.Records++
  if header.Schema==""{legacyTotal=legacyTotal.Add(n)}
 }
 err=it.Close();closed=true;if err!=nil{return out,err}
 if !sum.Equal(s.ExternalBurned){return fail("external burn record sum mismatch")}
 // Operation IDs are hash-ordered, not execution-ordered. Reconstruct
 // the cumulative intervals instead. Zero burns may share a boundary:
 // sort those before the positive interval and by height at equal points.
 sort.Slice(intervals,func(i,j int)bool{
  a,b:=intervals[i],intervals[j]
  if !a.before.Equal(b.before){return a.before.LT(b.before)}
  if !a.after.Equal(b.after){return a.after.LT(b.after)}
  return a.height<b.height
 })
 cursor,gaps:=sdkmath.ZeroInt(),sdkmath.ZeroInt()
 var lastHeight int64
 for _,v:=range intervals{
  if v.before.LT(cursor){return fail("overlapping passport intervals")}
  if v.height<lastHeight{return fail("passport height order")}
  gaps=gaps.Add(v.before.Sub(cursor))
  cursor=v.after
  lastHeight=v.height
 }
 gaps=gaps.Add(s.ExternalBurned.Sub(cursor))
 // Legacy records contain no interval endpoints. Only their total may
 // explain uncovered ranges; do not claim reconstructed legacy ordering.
 if !gaps.Equal(legacyTotal){return fail("passport interval coverage mismatch")}
 projected:=monetary.Project(s.Ordinal,s.Genesis.BigInt())
 regular:=amount(projected.Burned)
 if !amount(projected.Gross).Equal(s.Gross)||!regular.Add(sum).Equal(s.Burned){
  return fail("issuance or regular burn drift")
 }
 out.ExternalBurned=sum;out.RegularBurned=regular;out.TotalBurned=s.Burned;out.Gross=s.Gross;out.Net=s.Gross.Sub(s.Burned)
 return out,nil
}
