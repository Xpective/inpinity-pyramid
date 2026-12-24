package main

import (
 "reflect"
 "strings"
 "testing"
)

func TestDependencyReviewPathsAndPins(t *testing.T){
 graph:=map[string][]string{"daemon":{"z","a"},"a":{"helper"},"z":{"helper"},"helper":{},"money":{"bank"},"bank":{},"outside":{}}
 source:=strings.Repeat("a",64)
 r,e:=buildDependencyReview(source,graph,"daemon",[]string{"money"},[]string{"helper","bank"});if e!=nil{t.Fatal(e)}
 if len(r.Targets)!=2||r.Packages!=7||r.Edges!=5||r.FunctionReachabilityVerified||r.RuntimeCoverageVerified||r.ProductionAuthorized||r.ReleaseReady{t.Fatal(r)}
 bank,h:=r.Targets[0],r.Targets[1]
 if bank.Package!="bank"||len(bank.DaemonPath)!=0||!reflect.DeepEqual(bank.MonetaryPath,[]string{"money","bank"}){t.Fatal(bank)}
 if h.Package!="helper"||len(h.MonetaryPath)!=0||!reflect.DeepEqual(h.DaemonPath,[]string{"daemon","a","helper"})||!reflect.DeepEqual(h.DirectImporters,[]string{"a","z"}){t.Fatal(h)}
 again,e:=buildDependencyReview(source,graph,"daemon",[]string{"money"},[]string{"bank","helper"});if e!=nil||!reflect.DeepEqual(r,again){t.Fatal("nondeterministic evidence",e)}
 pin:=r.ReviewSHA256;r.ReviewSHA256=""
 calculated,e:=dependencyDigest(dependencySchema,r);if e!=nil||pin!=calculated{t.Fatal("review pin",e)}
 changed,e:=buildDependencyReview(strings.Repeat("b",64),graph,"daemon",[]string{"money"},[]string{"bank","helper"});if e!=nil||changed.ReviewSHA256==pin||changed.GraphSHA256!=r.GraphSHA256{t.Fatal("source binding",e)}
 graph["daemon"]=[]string{"z","a","bank"}
 changed,e=buildDependencyReview(source,graph,"daemon",[]string{"money"},[]string{"bank","helper"});if e!=nil||changed.GraphSHA256==r.GraphSHA256||len(changed.Targets[0].DaemonPath)!=2{t.Fatal("graph binding",e)}
}

func TestDependencyReviewRejectsInvalidScope(t *testing.T){
 source:=strings.Repeat("c",64)
 for _,tc:=range []struct{name string;graph map[string][]string;daemon string;roots,targets []string}{
  {"missing dependency",map[string][]string{"d":{"absent"},"m":{}},"d",[]string{"m"},[]string{"m"}},
  {"duplicate edge",map[string][]string{"d":{"m","m"},"m":{}},"d",[]string{"m"},[]string{"m"}},
  {"self edge",map[string][]string{"d":{"d"},"m":{}},"d",[]string{"m"},[]string{"m"}},
  {"missing root",map[string][]string{"d":{}},"d",[]string{"m"},[]string{"d"}},
  {"duplicate root",map[string][]string{"d":{},"m":{}},"d",[]string{"m","m"},[]string{"d"}},
  {"unreachable target",map[string][]string{"d":{},"m":{},"x":{}},"d",[]string{"m"},[]string{"x"}},
  {"duplicate target",map[string][]string{"d":{},"m":{}},"d",[]string{"m"},[]string{"d","d"}},
 }{t.Run(tc.name,func(t *testing.T){if _,e:=buildDependencyReview(source,tc.graph,tc.daemon,tc.roots,tc.targets);e==nil{t.Fatal("accepted invalid scope")}})}
}
