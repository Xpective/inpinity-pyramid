package main

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "strings"
)

const coverageSchema="inpinity.supply-coverage-review.v1"

// RelatedTests identifies existing candidate checks, NOT a claim that a
// particular call site has been exercised or that these tests passed.
// In particular, lexical declarations are not executable supply paths.
type reviewRule struct {
 Category string
 RequiredControl string
 RelatedTests []string
 Outstanding []string
}
type reviewEntry struct {
 ID string
 SiteIndex int
 Category,Status string
}
type coverageReport struct {
 Schema,SourceSHA256,RegistrySHA256 string
 Rules []reviewRule
 Entries []reviewEntry
 Total,Pending,Unclassified int
 RuntimeCoverageVerified,ProductionAuthorized,ReleaseReady bool
}

func reviewRules()[]reviewRule{
 return []reviewRule{
  {"BANK_SUPPLY_PRIMITIVE_REVIEW",
   "Restrict native supply authority and enforce atomic per-operation deltas.",
   []string{"x/monetary/keeper/keeper_test.go","app/p0_native_integration_test.go"},
   []string{"resolve actual dynamic bank dispatch and all direct supply writers","prove denial of bypasses in the production assembly"}},
  {"GOVERNANCE_DEPOSIT_REVIEW",
   "Book authorized native governance burns exactly once; refunds must conserve supply.",
   []string{"app/p0_burn_runtime_test.go","scripts/native_network_msg.py","cmd/checkpointverify/governance_burn.go"},
   []string{"exercise rejection, deposit expiry and all governance settlement branches with production parameters"}},
  {"IBC_NATIVE_ESCROW_VOUCHER_SEPARATION_REVIEW",
   "Escrow native funds without changing native supply; restrict voucher mint and burn to the transfer port.",
   []string{"x/monetary/keeper/ibc_supply_test.go","app/p0_burn_runtime_test.go","app/native_bilateral_ibc_test.go","app/native_bilateral_handshake_test.go","app/native_bilateral_transfer_test.go"},
   []string{"verify actual relayed packets, acknowledgements, timeouts, traces and backing on two chains","exercise the firewall in the selected release binary"}},
  {"LEGACY_MINT_DISABLE_REVIEW",
   "Remove native issuance authority from legacy mint in the native profile.",
   []string{"app/native_candidate_test.go","scripts/native_network_drill.py"},
   []string{"prove ordinary production release assembly and every upgrade/restart preserve the permission boundary"}},
  {"MONETARY_AUTHORITY_AND_DOUBLE_ACCOUNTING_REVIEW",
   "Conserve gross/net cap and prevent stale, nested or duplicate burn accounting.",
   []string{"x/monetary/keeper/keeper_test.go","app/p0_native_integration_test.go","app/p0_burn_runtime_test.go"},
   []string{"resolve each caller and its authorization, gas simulation and replay semantics","exercise all remaining release paths, not just guarded fixtures"}},
  {"STAKING_AND_KEY_ROTATION_REVIEW",
   "Route authorized staking burns through the correct native ledger boundary.",
   []string{"app/p0_native_integration_test.go","app/p0_burn_runtime_test.go"},
   []string{"authenticate actual slashing evidence in a validator network","account for key rotation and all remaining staking fee paths"}},
  {"SDK_TEST_HELPER_REACHABILITY_REVIEW",
   "Exclude test funding helpers from the reachable native release issuance surface.",
   []string{"cmd/supplypaths/coverage_test.go","cmd/chaind/cmd/testnet_test.go"},
   []string{"resolve the exact caller and dependency reachability in the selected daemon","verify test helper calls cannot obtain native mint authority"}},
  {"UNCLASSIFIED_MANUAL_REVIEW",
   "Inspect the exact source reference before assigning a supply-control obligation.",
   []string{},
   []string{"identify owner, reachable caller, denomination and authority","add targeted integration and negative tests"}},
 }
}

func validDigest(s string)bool{
 b,err:=hex.DecodeString(s)
 return err==nil&&len(b)==32&&hex.EncodeToString(b)==s
}
func registryDigest(domain string,v any)(string,error){
 raw,err:=json.Marshal(v);if err!=nil{return "",err}
 h:=sha256.New();h.Write([]byte(domain+"\x00"));h.Write(raw)
 return hex.EncodeToString(h.Sum(nil)),nil
}

// buildCoverage creates a version-bound work register for EVERY lexical
// reference, even unclassified ones. Index distinguishes repeated
// references on a single source line. A new source digest invalidates
// old IDs; no old review can silently attach to changed source.
func buildCoverage(source string,sites []site)(coverageReport,error){
 fail:=func(s string)(coverageReport,error){return coverageReport{},fmt.Errorf("coverage registry: %s",s)}
 if !validDigest(source)||len(sites)==0||len(sites)>maxHits{return fail("invalid source or site count")}
 out:=coverageReport{Schema:coverageSchema,SourceSHA256:source,Rules:reviewRules(),Entries:[]reviewEntry{}}
 rules:=map[string]bool{}
 for _,r:=range out.Rules{
  if rules[r.Category]||len(r.Outstanding)==0||r.RequiredControl==""{return fail("invalid review rule")}
  rules[r.Category]=true
 }
 for i,s:=range sites{
  if s.Package==""||s.File==""||s.Line<1||s.Expression==""||s.Function==""||
   !symbol(s.Symbol)||s.Review!=review(s.Package,s.Symbol)||!rules[s.Review]{return fail("invalid site classification")}
  switch s.Kind{
  case "selector_reference","selector_call","direct_call","declaration":
  default:return fail("invalid reference kind")
  }
  id,err:=registryDigest(coverageSchema+"/site",struct{Source string;Index int;Site site}{source,i,s})
  if err!=nil{return coverageReport{},err}
  out.Entries=append(out.Entries,reviewEntry{id,i,s.Review,"OPEN_SITE_REVIEW"})
  if s.Review=="UNCLASSIFIED_MANUAL_REVIEW"{out.Unclassified++}
 }
 out.Total=len(out.Entries);out.Pending=out.Total
 // Digest covers all fields with RegistrySHA256 empty. It is an
 // integrity identifier, not a signature or proof of canonical chain.
 pin,err:=registryDigest(coverageSchema,out)
 if err!=nil{return coverageReport{},err}
 out.RegistrySHA256=pin
 return out,nil
}

// Fail on stale candidate references instead of advertising nonexistent
// tests. Path existence alone does not establish a passing test result.
func checkReviewSources(root string,rules []reviewRule)error{
 for _,r:=range rules{
  for _,path:=range r.RelatedTests{
   if !filepath.IsLocal(path)||strings.Contains(path,"\\"){return fmt.Errorf("invalid review source path")}
   stat,err:=os.Stat(filepath.Join(root,path))
   if err!=nil||!stat.Mode().IsRegular(){return fmt.Errorf("missing review source: %s",path)}
  }
 }
 return nil
}
