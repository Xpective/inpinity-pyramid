// Command supplypaths inventories lexical supply-changing API references
// in the selected daemon and Monetary candidate's Go dependency sources.
// It is a read-only review aid, NOT call-graph/reachability analysis or
// evidence of runtime wiring. No dependency or production state is edited.
package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "go/ast"
 "go/parser"
 "go/printer"
 "go/token"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "sort"
 "strings"
 "time"
)

const project = "github.com/xpective/inpinity-pyramid/chain"
const sdkModule = "github.com/cosmos/cosmos-sdk"
const ibcModule = "github.com/cosmos/ibc-go/v11"
const schema = "inpinity.supply-path-inventory.study.v1"
const maxSource = 16*1024*1024
const maxTotal = 512*1024*1024
const maxFiles = 40000
const maxHits = 20000

type moduleInfo struct {
 Path,Version,Sum,GoModSum string
 Replace *moduleInfo
}
type pkg struct {
 ImportPath,Dir string
 Standard,DepOnly bool
 Module *moduleInfo
 GoFiles,CgoFiles,Imports []string
 ImportMap map[string]string
 Error *struct{Err string}
}
type site struct {
 Package,File,Function,Symbol,Expression,Kind,Review string
 Line int
}
type moduleRef struct{Path,Version,Sum,GoModSum string}
type report struct {
 Schema,Scope,GoVersion,GOOS,GOARCH,SourceSHA256 string
 Packages,Files,SourceBytes int
 Modules []moduleRef
 ExcludedModules []string
 Sites []site
 Coverage coverageReport
 DependencyReview dependencyReview
 RuntimeCoverageVerified,ProductionAuthorized,ReleaseReady bool
}
func family(path string)bool{
 return path==project||path==sdkModule||path==ibcModule||
 strings.HasPrefix(path,"cosmossdk.io/x/")
}
func symbol(name string)bool{
 switch name{
 case "MintCoins","BurnCoins","mintCoins","burnCoins","SetSupply","setSupply",
  "ApplyStakingBurn","ApplyHistoricalSlash","applyBurn":return true
 }
 return false
}
func review(path,name string)string{
 switch {
 // SDK simulation helper is a lexical reference, not a proven safe path.
 case path==sdkModule+"/testutil/sims"&&name=="MintCoins":
  return "SDK_TEST_HELPER_REACHABILITY_REVIEW"
 case strings.HasPrefix(path,ibcModule+"/"):
  return "IBC_NATIVE_ESCROW_VOUCHER_SEPARATION_REVIEW"
 case strings.HasPrefix(path,project+"/x/monetary/"):
  return "MONETARY_AUTHORITY_AND_DOUBLE_ACCOUNTING_REVIEW"
 case strings.HasPrefix(path,sdkModule+"/x/bank/"):
  return "BANK_SUPPLY_PRIMITIVE_REVIEW"
 case strings.HasPrefix(path,sdkModule+"/x/staking/"):
  return "STAKING_AND_KEY_ROTATION_REVIEW"
 case strings.HasPrefix(path,sdkModule+"/x/gov/"):
  return "GOVERNANCE_DEPOSIT_REVIEW"
 case strings.HasPrefix(path,sdkModule+"/x/mint/"):
  return "LEGACY_MINT_DISABLE_REVIEW"
 default:return "UNCLASSIFIED_MANUAL_REVIEW"
 }
}
func scan(path,file string,raw []byte)([]site,error){
 fs:=token.NewFileSet()
 f,err:=parser.ParseFile(fs,file,raw,parser.SkipObjectResolution)
 if err!=nil{return nil,err}
 names:=map[ast.Node]string{}
 // Record actual function declaration context, including receiver type.
 // Function literals retain their enclosing declaration's name.
 for _,d:=range f.Decls{
  fn,ok:=d.(*ast.FuncDecl);if !ok{continue}
  name:=fn.Name.Name
  if fn.Recv!=nil&&len(fn.Recv.List)>0{
   var b bytes.Buffer
   if err:=printer.Fprint(&b,fs,fn.Recv.List[0].Type);err!=nil{return nil,err}
   name=b.String()+"."+name
  }
  names[fn]=name
 }
 calls:=map[ast.Expr]bool{}
 ast.Inspect(f,func(n ast.Node)bool{
  if c,ok:=n.(*ast.CallExpr);ok{calls[c.Fun]=true}
  return true
 })
 out:=[]site{}
 add:=func(n ast.Node,name,expr,kind string){
  if len(expr)>512{expr=expr[:512]}
  fn:="<package>"
  for d,v:=range names{if d.Pos()<=n.Pos()&&n.End()<=d.End(){fn=v;break}}
  out=append(out,site{path,file,fn,name,expr,kind,review(path,name),fs.PositionFor(n.Pos(),false).Line})
 }
 ast.Inspect(f,func(n ast.Node)bool{
  switch v:=n.(type){
  case *ast.SelectorExpr:
   if symbol(v.Sel.Name){
    var b bytes.Buffer
    if printer.Fprint(&b,fs,v)==nil{
     kind:="selector_reference";if calls[v]{kind="selector_call"}
     add(v,v.Sel.Name,b.String(),kind)
    }
   }
  case *ast.CallExpr:
   if id,ok:=v.Fun.(*ast.Ident);ok&&symbol(id.Name){add(id,id.Name,id.Name,"direct_call")}
  case *ast.FuncDecl:
   if symbol(v.Name.Name){add(v.Name,v.Name.Name,v.Name.Name,"declaration")}
  }
  return true
 })
 return out,nil
}
func command(ctx context.Context,args ...string)([]byte,error){
 cmd:=exec.CommandContext(ctx,"go",args...)
 // The inventory is the ordinary build profile, not temporary overlay
 // flags or a workspace-selected alternate source tree.
 for _,v:=range os.Environ(){
  if !strings.HasPrefix(v,"GOFLAGS=")&&!strings.HasPrefix(v,"GOWORK="){cmd.Env=append(cmd.Env,v)}
 }
 cmd.Env=append(cmd.Env,"GOFLAGS=","GOWORK=off")
 var stderr bytes.Buffer;cmd.Stderr=&stderr
 raw,err:=cmd.Output()
 if err!=nil{return nil,fmt.Errorf("go command failed: %w: %.1000s",err,stderr.String())}
 if len(raw)>64*1024*1024{return nil,fmt.Errorf("go listing budget")}
 return raw,nil
}
func collect(ctx context.Context)(report,error){
 out:=report{Schema:schema,Scope:"ordinary daemon dependencies plus untagged monetary candidate; lexical references only",Sites:[]site{},Modules:[]moduleRef{},ExcludedModules:[]string{}}
 env,err:=command(ctx,"env","-json","GOVERSION","GOOS","GOARCH","GOMOD");if err!=nil{return out,err}
 var info map[string]string
 if err=json.Unmarshal(env,&info);err!=nil{return out,err}
 out.GoVersion,out.GOOS,out.GOARCH=info["GOVERSION"],info["GOOS"],info["GOARCH"]
 if filepath.Base(info["GOMOD"])!="go.mod"{return out,fmt.Errorf("run from chain module")}
 raw,err:=command(ctx,"list","-mod=readonly","-deps","-json","./cmd/chaind","./x/monetary/...")
 if err!=nil{return out,err}
 dec:=json.NewDecoder(bytes.NewReader(raw));packages:=[]pkg{}
 seen:=map[string]bool{}
 graph:=map[string][]string{}
 monetaryRoots:=[]string{}
 for {
  var p pkg
  err=dec.Decode(&p);if err==io.EOF{break};if err!=nil{return out,err}
  if p.Error!=nil{return out,fmt.Errorf("dependency listing error: %s",p.ImportPath)}
  if seen[p.ImportPath]{return out,fmt.Errorf("duplicate dependency package")}
  seen[p.ImportPath]=true
  if len(seen)>20000{return out,fmt.Errorf("package budget")}
  imports:=[]string{}
  direct:=map[string]bool{}
  for _,q:=range p.Imports{
   if mapped,ok:=p.ImportMap[q];ok{q=mapped}
   // C is the cgo pseudo-import, not a Go package.
   if q!="C"&&!direct[q]{imports=append(imports,q);direct[q]=true}
  }
  graph[p.ImportPath]=imports
  if !p.DepOnly&&(p.ImportPath==project+"/x/monetary"||strings.HasPrefix(p.ImportPath,project+"/x/monetary/")){
   monetaryRoots=append(monetaryRoots,p.ImportPath)
  }
  if !p.Standard&&p.Module!=nil{packages=append(packages,p)}
 }
 sort.Slice(packages,func(i,j int)bool{return packages[i].ImportPath<packages[j].ImportPath})
 digest:=sha256.New();modules:=map[string]moduleRef{};excluded:=map[string]bool{}
 for _,p:=range packages{
  m:=p.Module
  if !family(m.Path){excluded[m.Path]=true;continue}
  if m.Replace!=nil{return out,fmt.Errorf("selected module replacement needs explicit review: %s",m.Path)}
  modules[m.Path]=moduleRef{m.Path,m.Version,m.Sum,m.GoModSum}
  out.Packages++
  files:=append(append([]string{},p.GoFiles...),p.CgoFiles...);sort.Strings(files)
  for _,file:=range files{
   if filepath.Base(file)!=file||!strings.HasSuffix(file,".go"){return out,fmt.Errorf("unexpected source filename")}
   path:=filepath.Join(p.Dir,file)
   f,err:=os.Open(path);if err!=nil{return out,err}
   source,err:=io.ReadAll(io.LimitReader(f,maxSource+1));closeErr:=f.Close()
   if err!=nil{return out,err};if closeErr!=nil{return out,closeErr}
   if len(source)>maxSource||out.Files>=maxFiles||len(source)>maxTotal-out.SourceBytes{return out,fmt.Errorf("source inventory budget")}
   out.Files++;out.SourceBytes+=len(source)
   sum:=sha256.Sum256(source)
   fmt.Fprintf(digest,"%s\x00%s\x00%s\n",p.ImportPath,file,hex.EncodeToString(sum[:]))
   sites,err:=scan(p.ImportPath,file,source);if err!=nil{return out,err}
   if len(sites)>maxHits-len(out.Sites){return out,fmt.Errorf("site inventory budget")}
   out.Sites=append(out.Sites,sites...)
  }
 }
 for _,path:=range []string{project,sdkModule,ibcModule}{if _,ok:=modules[path];!ok{return out,fmt.Errorf("missing required module: %s",path)}}
 for _,v:=range modules{out.Modules=append(out.Modules,v)}
 sort.Slice(out.Modules,func(i,j int)bool{return out.Modules[i].Path<out.Modules[j].Path})
 for v:=range excluded{out.ExcludedModules=append(out.ExcludedModules,v)};sort.Strings(out.ExcludedModules)
 if len(out.Sites)==0{return out,fmt.Errorf("empty supply path inventory")}
 out.SourceSHA256=hex.EncodeToString(digest.Sum(nil))
 out.Coverage,err=buildCoverage(out.SourceSHA256,out.Sites)
 if err!=nil{return out,err}
 if err=checkReviewSources(filepath.Dir(info["GOMOD"]),out.Coverage.Rules);err!=nil{return out,err}
 targetSet:=map[string]bool{};targets:=[]string{}
 for _,s:=range out.Sites{if !targetSet[s.Package]{targets=append(targets,s.Package);targetSet[s.Package]=true}}
 out.DependencyReview,err=buildDependencyReview(out.SourceSHA256,graph,project+"/cmd/chaind",monetaryRoots,targets)
 if err!=nil{return out,err}
 return out,nil
}
func main(){
 if len(os.Args)!=1{fmt.Fprintln(os.Stderr,"usage: go run ./cmd/supplypaths (from chain/)");os.Exit(1)}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 r,err:=collect(ctx);if err==nil{enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");err=enc.Encode(r)}
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
