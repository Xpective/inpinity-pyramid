package main

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "sort"
)

const dependencySchema="inpinity.supply-package-import-review.v1"

type packageImportEvidence struct{
 Package string
 DirectImporters,DaemonPath,MonetaryPath []string
}
type dependencyReview struct{
 Schema,SourceSHA256,GraphSHA256,ReviewSHA256 string
 DaemonRoot string
 MonetaryRoots []string
 Packages,Edges int
 Targets []packageImportEvidence
 FunctionReachabilityVerified,RuntimeCoverageVerified,ProductionAuthorized,ReleaseReady bool
}

func dependencyDigest(domain string,v any)(string,error){
 raw,err:=json.Marshal(v);if err!=nil{return "",err}
 h:=sha256.Sum256(append([]byte(domain+"\x00"),raw...))
 return hex.EncodeToString(h[:]),nil
}

// Package import paths only. A path through an imported package does not
// establish that a specific function is linked, invoked or authorized.
// Include all listed packages (including excluded source families) so the
// path cannot silently omit an intermediate dependency.
func buildDependencyReview(source string,graph map[string][]string,daemon string,monetary,targets []string)(dependencyReview,error){
 fail:=func(msg string)(dependencyReview,error){return dependencyReview{},fmt.Errorf("dependency review: %s",msg)}
 decoded,e:=hex.DecodeString(source)
 if e!=nil||len(decoded)!=32||hex.EncodeToString(decoded)!=source||len(graph)==0||len(graph)>20000||len(monetary)==0||len(targets)==0{return fail("invalid scope")}
 normalized:=map[string][]string{}
 reverse:=map[string][]string{}
 edges:=0
 for p,imports:=range graph{
  if p==""{return fail("empty package")}
  list:=append([]string{},imports...);sort.Strings(list)
  for i,q:=range list{
   if q==""||q==p||(i>0&&q==list[i-1]){return fail("invalid import edge")}
   if _,ok:=graph[q];!ok{return fail("missing imported package: "+q)}
   edges++;if edges>200000{return fail("edge budget")}
   reverse[q]=append(reverse[q],p)
  }
  normalized[p]=list
 }
 roots:=append([]string{},monetary...);sort.Strings(roots)
 for i,p:=range roots{
  if p==daemon||(i>0&&p==roots[i-1]){return fail("invalid monetary roots")}
  if _,ok:=graph[p];!ok{return fail("missing monetary root")}
 }
 if _,ok:=graph[daemon];!ok{return fail("missing daemon root")}
 parents:=func(starts []string)map[string]string{
  seen:=map[string]string{};queue:=append([]string{},starts...)
  for _,p:=range queue{seen[p]=""}
  for i:=0;i<len(queue);i++{p:=queue[i];for _,q:=range normalized[p]{if _,ok:=seen[q];!ok{seen[q]=p;queue=append(queue,q)}}}
  return seen
 }
 d,m:=parents([]string{daemon}),parents(roots)
 path:=func(p string,seen map[string]string)[]string{
  if _,ok:=seen[p];!ok{return []string{}}
  out:=[]string{};for p!=""{out=append(out,p);p=seen[p]}
  for i,j:=0,len(out)-1;i<j;i,j=i+1,j-1{out[i],out[j]=out[j],out[i]}
  return out
 }
 out:=dependencyReview{Schema:dependencySchema,SourceSHA256:source,DaemonRoot:daemon,MonetaryRoots:roots,Packages:len(graph),Edges:edges,Targets:[]packageImportEvidence{}}
 out.GraphSHA256,e=dependencyDigest(dependencySchema+"/graph",normalized);if e!=nil{return fail("graph digest")}
 names:=append([]string{},targets...);sort.Strings(names)
 for i,p:=range names{
  if i>0&&p==names[i-1]{return fail("duplicate target")}
  dp,mp:=path(p,d),path(p,m)
  if len(dp)==0&&len(mp)==0{return fail("unreachable inventory package: "+p)}
  importers:=append([]string{},reverse[p]...);sort.Strings(importers)
  out.Targets=append(out.Targets,packageImportEvidence{p,importers,dp,mp})
 }
 out.ReviewSHA256,e=dependencyDigest(dependencySchema,out);if e!=nil{return fail("review digest")}
 return out,nil
}
