package main

import (
 "strings"
 "testing"
)

func TestCoverageRegistryBindsAllReferences(t *testing.T){
 raw:=[]byte("package keeper\nfunc run(){ bank.MintCoins(); bank.MintCoins() }\n")
 rows,err:=scan(project+"/unknown","run.go",raw);if err!=nil{t.Fatal(err)}
 source:=strings.Repeat("a",64)
 r,err:=buildCoverage(source,rows);if err!=nil{t.Fatal(err)}
 if r.Total!=2||r.Pending!=2||r.Unclassified!=2||r.RuntimeCoverageVerified||r.ProductionAuthorized||r.ReleaseReady{t.Fatalf("invalid review %+v",r)}
 if r.Entries[0].ID==r.Entries[1].ID||r.Entries[1].SiteIndex!=1{t.Fatal("ambiguous site identity")}
 pin:=r.RegistrySHA256;r.RegistrySHA256=""
 again,err:=registryDigest(coverageSchema,r);if err!=nil||again!=pin{t.Fatal("registry digest mismatch")}
 next,err:=buildCoverage(strings.Repeat("b",64),rows);if err!=nil{t.Fatal(err)}
 if next.Entries[0].ID==r.Entries[0].ID||next.RegistrySHA256==pin{t.Fatal("stale review survives source change")}
 altered:=append([]site{},rows...);altered[0].Review="BANK_SUPPLY_PRIMITIVE_REVIEW"
 if _,err=buildCoverage(source,altered);err==nil{t.Fatal("false classification accepted")}
 if _,err=buildCoverage("bad",rows);err==nil{t.Fatal("bad source accepted")}
 if _,err=buildCoverage(source,nil);err==nil{t.Fatal("empty inventory accepted")}
 altered[0]=rows[0];altered[0].Kind="verified"
 if _,err=buildCoverage(source,altered);err==nil{t.Fatal("invented reference kind accepted")}
 if err=checkReviewSources(t.TempDir(),reviewRules());err==nil{t.Fatal("missing test sources accepted")}
}

func TestCoverageRulesCoverAllKnownGroups(t *testing.T){
 paths:=[]string{project+"/unknown",project+"/x/monetary/keeper",sdkModule+"/x/bank/keeper",
 sdkModule+"/x/staking/keeper",sdkModule+"/x/gov/keeper",sdkModule+"/x/mint/keeper",ibcModule+"/modules/apps/transfer/keeper"}
 var all []site
 for _,path:=range paths{
  rows,err:=scan(path,"run.go",[]byte("package keeper\nfunc run(){ bank.BurnCoins() }\n"));if err!=nil{t.Fatal(err)}
  all=append(all,rows...)
 }
 r,err:=buildCoverage(strings.Repeat("c",64),all);if err!=nil{t.Fatal(err)}
 if r.Total!=len(paths)||r.Unclassified!=1||r.Pending!=r.Total{t.Fatal("incorrect coverage accounting")}
 if err=checkReviewSources("../..",r.Rules);err!=nil{t.Fatal(err)}
}

func TestSDKTestHelperClassificationIsNotApproval(t *testing.T){
 raw:=[]byte("package sims\nfunc fund(){ bank.MintCoins(); bank.BurnCoins() }\n")
 rows,err:=scan(sdkModule+"/testutil/sims","address_helpers.go",raw);if err!=nil{t.Fatal(err)}
 if len(rows)!=2||rows[0].Review!="SDK_TEST_HELPER_REACHABILITY_REVIEW"||rows[1].Review!="UNCLASSIFIED_MANUAL_REVIEW"{t.Fatalf("unexpected classification %+v",rows)}
 r,err:=buildCoverage(strings.Repeat("d",64),rows);if err!=nil{t.Fatal(err)}
 if r.Pending!=2||r.Unclassified!=1||r.RuntimeCoverageVerified||r.ProductionAuthorized||r.ReleaseReady||r.Entries[0].Status!="OPEN_SITE_REVIEW"{t.Fatal("classification must not imply approval")}
 if review(sdkModule+"/testutil/sims-extra","MintCoins")!="UNCLASSIFIED_MANUAL_REVIEW"||review(project+"/unknown","MintCoins")!="UNCLASSIFIED_MANUAL_REVIEW"{t.Fatal("test helper classification too broad")}
}
