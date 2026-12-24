package keeper

import (
 "bytes"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "sort"
 "strings"

 sdk "github.com/cosmos/cosmos-sdk/types"
)

const pointIndexMarker="launch-point-version"
const pointIndexPrefix="launch-point/v1/"
const pointIndexEnd="launch-point/v10"

func pointOwner(owner string)string{return pointIndexPrefix+"owner/"+owner}
func pointKey(kind,value string)string{return pointIndexPrefix+kind+"/"+value}

// Separate derived keys referencing the SAME immutable registration
// entry. No new economic identity, owner or receipt is created.
func launchPointEntries(s State,r Receipt)(map[string][]byte,error){
 entry,e:=indexEntryFor(s,r);if e!=nil{return nil,e}
 raw,e:=json.Marshal(entry);if e!=nil{return nil,e}
 out:=map[string][]byte{
  pointKey("denom",s.Record.Denom):raw,pointKey("project",s.Project):raw,pointKey("operation",r.Operation):raw,
 }
 if r.Funding!=nil{
  for _,ref:=range []string{r.Funding.Intent.FundingRef,r.Funding.Intent.ApprovalRef}{
   key:=pointKey("evidence",ref)
   if _,ok:=out[key];ok{return nil,fmt.Errorf("duplicate point reference")}
   out[key]=raw
  }
  if r.Funding.Registration!=nil{
   for _,ref:=range signedRegistrationKeys(*r.Funding.Registration){out[pointKey("position",ref)]=raw}
  }
 }
 return out,nil
}

func buildLaunchPoints(rows []RegisteredLaunch)(map[string][]byte,error){
 out:=map[string][]byte{}
 counts:=map[string]uint64{}
 for _,row:=range rows{
  entries,e:=launchPointEntries(row.State,row.Registration);if e!=nil{return nil,e}
  for key,raw:=range entries{
   if _,ok:=out[key];ok{return nil,fmt.Errorf("duplicate launch point")}
   out[key]=raw
  }
  counts[row.State.Record.Creator]++
 }
 for owner,n:=range counts{out[pointOwner(owner)]=binary.BigEndian.AppendUint64(nil,n)}
 return out,nil
}

func(k Keeper) pointInstalled(ctx sdk.Context)(bool,error){
 if e:=k.checkContext(ctx);e!=nil{return false,e}
 raw:=ctx.KVStore(k.key).Get([]byte(pointIndexMarker))
 if raw==nil{return false,nil}
 if string(raw)!="1"||!ctx.KVStore(k.key).Has([]byte(launchIndexMarker)){return false,fmt.Errorf("launch point index marker mismatch")}
 return true,nil
}

func(k Keeper) auditLaunchPoints(ctx sdk.Context,rows []RegisteredLaunch)error{
 installed,e:=k.pointInstalled(ctx);if e!=nil{return e}
 kv:=ctx.KVStore(k.key)
 it:=kv.Iterator([]byte(pointIndexPrefix),[]byte(pointIndexEnd));defer it.Close()
 if !installed{
  if it.Valid(){return fmt.Errorf("orphan launch point index")}
  return nil
 }
 want,e:=buildLaunchPoints(rows);if e!=nil{return e}
 for ;it.Valid();it.Next(){
  key:=string(it.Key())
  raw,ok:=want[key]
  if !ok||!bytes.Equal(raw,it.Value()){return fmt.Errorf("launch point reconciliation mismatch")}
  delete(want,key)
 }
 if e=it.Error();e!=nil&&(it.Valid()||e.Error()!="invalid cacheMergeIterator"){return e}
 if len(want)!=0{return fmt.Errorf("incomplete launch point index")}
 return nil
}

func(k Keeper) ReviewLaunchPointSource(ctx sdk.Context)(string,error){
 installed,e:=k.pointInstalled(ctx);if e!=nil{return "",e}
 if installed{return "",fmt.Errorf("launch point index already installed")}
 rows,e:=k.auditLaunchRows(ctx);if e!=nil{return "",e}
 idx,e:=k.buildLaunchIndex(rows);if e!=nil{return "",e}
 return launchIndexHash("inpinity.tokenfactory.launch-point.source.v1",idx)
}

// Explicit fixture migration, pinned source. Existing V1 index and
// complete reconciliation are retained, so this is not yet a replacement
// for the production admission path.
func(k Keeper) InstallLaunchPoints(ctx sdk.Context,height int64,expected string)error{
 if height<=1||ctx.BlockHeight()!=height{return fmt.Errorf("launch point transition height")}
 cache,publish:=ctx.CacheContext()
 actual,e:=k.ReviewLaunchPointSource(cache);if e!=nil{return e}
 if actual!=expected{return fmt.Errorf("launch point source mismatch")}
 rows,e:=k.auditLaunchRows(cache);if e!=nil{return e}
 entries,e:=buildLaunchPoints(rows);if e!=nil{return e}
 kv:=cache.KVStore(k.key)
 keys:=make([]string,0,len(entries));for key:=range entries{keys=append(keys,key)};sort.Strings(keys)
 for _,key:=range keys{kv.Set([]byte(key),entries[key])}
 kv.Set([]byte(pointIndexMarker),[]byte("1"))
 if e=k.AuditLaunchIndex(cache);e!=nil{return e}
 publish();return nil
}

// Fixed-size count read. A missing key means zero only in a reconciled,
// trusted committed state. This read alone cannot establish completeness.
func(k Keeper) ReviewLaunchPointCount(ctx sdk.Context,owner sdk.AccAddress)(uint64,error){
 installed,e:=k.pointInstalled(ctx);if e!=nil{return 0,e}
 if !installed||len(owner)!=20{return 0,fmt.Errorf("launch point count unavailable")}
 raw:=ctx.KVStore(k.key).Get([]byte(pointOwner(hex.EncodeToString(owner))))
 if raw==nil{return 0,nil}
 if len(raw)!=8{return 0,fmt.Errorf("invalid launch point count")}
 n:=binary.BigEndian.Uint64(raw)
 if n==0||n>LaunchIndexLimit{return 0,fmt.Errorf("invalid launch point count")}
 return n,nil
}

// Point-read an exact registration via denom/project/operation/evidence
// or signed-position reference. Recheck record, receipt and matching key.
// Missing entries still require independent completeness reconciliation.
func(k Keeper) ReviewLaunchPoint(ctx sdk.Context,kind,value string)(RegisteredLaunch,error){
 var empty RegisteredLaunch
 installed,e:=k.pointInstalled(ctx);if e!=nil{return empty,e}
 if !installed||len(value)==0||len(value)>512{return empty,fmt.Errorf("launch point unavailable")}
 switch kind{case "denom","project","operation","evidence","position":default:return empty,fmt.Errorf("unknown launch point kind")}
 key:=pointKey(kind,value)
 raw:=ctx.KVStore(k.key).Get([]byte(key))
 var entry launchIndexEntry
 if e=canonical(raw,&entry);e!=nil{return empty,e}
 s,e:=k.State(ctx,entry.Denom);if e!=nil{return empty,e}
 r,e:=k.Operation(ctx,entry.Operation);if e!=nil{return empty,e}
 if r.Action!="register"||r.Denom!=s.Record.Denom||r.Actor!=s.Record.Creator{return empty,fmt.Errorf("invalid point registration")}
 entries,e:=launchPointEntries(s,r);if e!=nil{return empty,e}
 if !bytes.Equal(entries[key],raw){return empty,fmt.Errorf("launch point pin mismatch")}
 return RegisteredLaunch{s,r},nil
}

// Invoked within the existing registration cache. Validate all changes
// before writing; rollback includes these derived keys. V1 full-list
// checks remain in place and are the current write-path guard.
func(k Keeper) stageLaunchPoints(ctx sdk.Context,s State,r Receipt)error{
 installed,e:=k.pointInstalled(ctx);if e!=nil{return e}
 if !installed{return nil}
 owner,e:=hex.DecodeString(s.Record.Creator);if e!=nil{return e}
 n,e:=k.ReviewLaunchPointCount(ctx,sdk.AccAddress(owner));if e!=nil{return e}
 if n>=LaunchIndexLimit{return fmt.Errorf("launch point capacity")}
 entries,e:=launchPointEntries(s,r);if e!=nil{return e}
 kv:=ctx.KVStore(k.key)
 keys:=make([]string,0,len(entries))
 for key:=range entries{
  if !strings.HasPrefix(key,pointIndexPrefix)||kv.Has([]byte(key)){return fmt.Errorf("occupied launch point")}
  keys=append(keys,key)
 }
 sort.Strings(keys)
 for _,key:=range keys{kv.Set([]byte(key),entries[key])}
 kv.Set([]byte(pointOwner(s.Record.Creator)),binary.BigEndian.AppendUint64(nil,n+1))
 return nil
}
