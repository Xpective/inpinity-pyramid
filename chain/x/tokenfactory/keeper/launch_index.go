package keeper

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "slices"
 "sort"

 sdk "github.com/cosmos/cosmos-sdk/types"
)

const launchIndexKey="launch-index/v1"
const launchIndexMarker="launch-index-version"
const launchIndexVersion=1

// LaunchIndexLimit bounds this disposable full-list read, not Citizen
// eligibility or a production launch quota. A scalable production index
// needs owner/operation/allocation point lookups and measured gas bounds.
const LaunchIndexLimit=4096

type launchIndexEntry struct{Denom,Operation,Pin string}
type launchIndexSnapshot struct{
 Version uint64
 ChainID string
 Entries []launchIndexEntry
}

func launchIndexHash(domain string,v any)(string,error){
 raw,e:=json.Marshal(v);if e!=nil{return "",e}
 h:=sha256.Sum256(append([]byte(domain+"\x00"),raw...))
 return hex.EncodeToString(h[:]),nil
}

// Pin immutable charter fields and original registration receipt; later
// mint/burn/close cannot change this identity.
func indexEntryFor(s State,r Receipt)(launchIndexEntry,error){
 pin,e:=launchIndexHash("inpinity.tokenfactory.registration-index.entry.v1",struct{
  Schema,ChainID,Root,Project,Denom,Creator,Subdenom,Cap string
  Slot uint64
  Decimals uint8
  Receipt Receipt
 }{s.Schema,s.ChainID,s.Root,s.Project,s.Record.Denom,s.Record.Creator,s.Record.Subdenom,s.Record.Cap,s.Slot,s.Record.Decimals,r})
 if e!=nil{return launchIndexEntry{},e}
 return launchIndexEntry{s.Record.Denom,r.Operation,pin},nil
}

func(k Keeper) readLaunchIndex(ctx sdk.Context)(launchIndexSnapshot,bool,error){
 var idx launchIndexSnapshot
 if e:=k.checkContext(ctx);e!=nil{return idx,false,e}
 kv:=ctx.KVStore(k.key)
 marker,raw:=kv.Get([]byte(launchIndexMarker)),kv.Get([]byte(launchIndexKey))
 if marker==nil&&raw==nil{return idx,false,nil}
 if string(marker)!="1"||raw==nil{return idx,false,fmt.Errorf("launch index marker mismatch")}
 if e:=canonical(raw,&idx);e!=nil{return idx,false,e}
 if idx.Version!=launchIndexVersion||idx.ChainID!=k.chainID||idx.Entries==nil||len(idx.Entries)>LaunchIndexLimit{
  return launchIndexSnapshot{},false,fmt.Errorf("invalid launch index")
 }
 return idx,true,nil
}

func(k Keeper) indexedLaunches(ctx sdk.Context,idx launchIndexSnapshot)([]RegisteredLaunch,error){
 out:=make([]RegisteredLaunch,0,len(idx.Entries))
 projects,operations:=map[string]bool{},map[string]bool{}
 usedEvidence:=map[string]bool{}
 for i,entry:=range idx.Entries{
  if i>0&&idx.Entries[i-1].Denom>=entry.Denom||operations[entry.Operation]{return nil,fmt.Errorf("unordered or duplicate launch index")}
  s,e:=k.State(ctx,entry.Denom);if e!=nil{return nil,e}
  r,e:=k.Operation(ctx,entry.Operation);if e!=nil{return nil,e}
  if r.Action!="register"||r.Denom!=entry.Denom||r.Actor!=s.Record.Creator||projects[s.Project]{
   return nil,fmt.Errorf("invalid indexed registration")
  }
  want,e:=indexEntryFor(s,r);if e!=nil{return nil,e}
  if want!=entry{return nil,fmt.Errorf("launch index entry pin mismatch")}
  if e=addFundingRefs(usedEvidence,r.Funding);e!=nil{return nil,e}
  projects[s.Project],operations[entry.Operation]=true,true
  out=append(out,RegisteredLaunch{s,r})
 }
 return out,nil
}

func(k Keeper) buildLaunchIndex(rows []RegisteredLaunch)(launchIndexSnapshot,error){
 idx:=launchIndexSnapshot{Version:launchIndexVersion,ChainID:k.chainID,Entries:[]launchIndexEntry{}}
 if len(rows)>LaunchIndexLimit{return idx,fmt.Errorf("launch index fixture bound")}
 for _,row:=range rows{
  entry,e:=indexEntryFor(row.State,row.Registration);if e!=nil{return idx,e}
  idx.Entries=append(idx.Entries,entry)
 }
 sort.Slice(idx.Entries,func(i,j int)bool{return idx.Entries[i].Denom<idx.Entries[j].Denom})
 return idx,nil
}

// ReviewLaunchIndexSource is a detached migration pin derived from the
// existing legacy registration namespace. The host must independently
// pin it against a trusted committed state. This is not upgrade authority.
func(k Keeper) ReviewLaunchIndexSource(ctx sdk.Context)(string,error){
 _,installed,e:=k.readLaunchIndex(ctx);if e!=nil{return "",e}
 if installed{return "",fmt.Errorf("launch index already installed")}
 rows,e:=k.scanLaunchNamespace(ctx,false);if e!=nil{return "",e}
 idx,e:=k.buildLaunchIndex(rows);if e!=nil{return "",e}
 return launchIndexHash("inpinity.tokenfactory.registration-index.snapshot.v1",idx)
}

// InstallLaunchIndex is an explicit isolated fixture transition. Legacy
// record/receipt bytes are untouched; index + marker are published once.
func(k Keeper) InstallLaunchIndex(ctx sdk.Context,height int64,expected string)error{
 if height<=1||ctx.BlockHeight()!=height{return fmt.Errorf("launch index transition height")}
 cache,publish:=ctx.CacheContext()
 actual,e:=k.ReviewLaunchIndexSource(cache);if e!=nil{return e}
 if actual!=expected{return fmt.Errorf("launch index source pin mismatch")}
 rows,e:=k.scanLaunchNamespace(cache,false);if e!=nil{return e}
 idx,e:=k.buildLaunchIndex(rows);if e!=nil{return e}
 raw,e:=json.Marshal(idx);if e!=nil{return e}
 kv:=cache.KVStore(k.key)
 kv.Set([]byte(launchIndexKey),raw)
 kv.Set([]byte(launchIndexMarker),[]byte("1"))
 if e=k.AuditLaunchIndex(cache);e!=nil{return e}
 publish();return nil
}

// AuditLaunchIndex reconciles index completeness with the bounded existing
// namespace. Run on a trusted committed state for migration/recovery.
// The fixture cannot authenticate a consistently replaced database.
func(k Keeper) AuditLaunchIndex(ctx sdk.Context)error{
 _,e:=k.auditLaunchRows(ctx)
 return e
}

// Reuse the independently reconciled primary rows within a single call.
// scanLaunchNamespace validates every record and receipt; rebuilding the
// exact sorted index verifies all pins, order and completeness without
// a second independent read of every indexed receipt.
func(k Keeper) auditLaunchRows(ctx sdk.Context)([]RegisteredLaunch,error){
 idx,installed,e:=k.readLaunchIndex(ctx);if e!=nil{return nil,e}
 if !installed{return nil,fmt.Errorf("launch index not installed")}
 rows,e:=k.scanLaunchNamespace(ctx,true);if e!=nil{return nil,e}
 want,e:=k.buildLaunchIndex(rows);if e!=nil{return nil,e}
 if !slices.Equal(want.Entries,idx.Entries){return nil,fmt.Errorf("launch index completeness mismatch")}
 if e=reviewUnusedFunding(rows,nil);e!=nil{return nil,e}
 if e=k.auditLaunchPoints(ctx,rows);e!=nil{return nil,e}
 return rows,nil
}

// nextLaunchIndex stages a derived entry for the same cache as record
// and receipt. Legacy fixture mode remains unchanged.
func(k Keeper) nextLaunchIndex(ctx sdk.Context,s State,r Receipt)([]byte,error){
 idx,installed,e:=k.readLaunchIndex(ctx);if e!=nil{return nil,e}
 if !installed{
  if r.Funding!=nil{return nil,fmt.Errorf("funded registration requires launch index")}
  return nil,nil
 }
 rows,e:=k.indexedLaunches(ctx,idx);if e!=nil{return nil,e}
 if len(rows)>=LaunchIndexLimit{return nil,fmt.Errorf("launch index fixture bound")}
 for _,row:=range rows{
  if row.State.Project==s.Project||row.State.Record.Denom==s.Record.Denom||row.Registration.Operation==r.Operation{
   return nil,fmt.Errorf("duplicate indexed registration")
  }
 }
 if e=reviewUnusedFunding(rows,r.Funding);e!=nil{return nil,e}
 entry,e:=indexEntryFor(s,r);if e!=nil{return nil,e}
 idx.Entries=append(idx.Entries,entry)
 sort.Slice(idx.Entries,func(i,j int)bool{return idx.Entries[i].Denom<idx.Entries[j].Denom})
 return json.Marshal(idx)
}
