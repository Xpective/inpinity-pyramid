// Read-only source review. Typed mode uses local cached Go dependencies.
package main

import (
 "encoding/json"
 "crypto/sha256"
 "encoding/hex"
 "flag"
 "fmt"
 "go/ast"
 "go/importer"
 "go/types"
 "io"
 "os/exec"
 "runtime"
 "sort"
 "go/parser"
 "go/token"
 "io/fs"
 "os"
 "path/filepath"
 "strings"
)

type capabilitySite struct {
 Path string `json:"path"`
 Line int `json:"line"`
 Column int `json:"column"`
 Selector string `json:"selector"`
 Kind string `json:"kind"`
 TestFile bool `json:"test_file"`
}

var selectors = map[string]string{
 "BankKeeper":"keeper_reference", "AuthKeeper":"keeper_reference", "AccountKeeper":"keeper_reference",
 "MintCoins":"supply", "BurnCoins":"supply", "SendCoins":"transfer", "InputOutputCoins":"transfer",
 "SendCoinsFromAccountToModule":"transfer", "SendCoinsFromModuleToAccount":"transfer", "SendCoinsFromModuleToModule":"transfer",
 "DelegateCoins":"transfer", "UndelegateCoins":"transfer", "DelegateCoinsFromAccountToModule":"transfer", "UndelegateCoinsFromModuleToAccount":"transfer",
 "SetBalance":"balance_write", "SetBalances":"balance_write", "SetSupply":"balance_write",
 "SetAccount":"auth_write", "RemoveAccount":"auth_write", "SetModuleAccount":"auth_write", "NewAccount":"auth_write", "NewAccountWithAddress":"auth_write",
 "WithMintCoinsRestriction":"policy", "AppendSendRestriction":"policy", "PrependSendRestriction":"policy", "ClearSendRestriction":"policy", "SetSendEnabled":"policy", "SetAllSendEnabled":"policy",
 "SetParams":"parameter_review", "BlockedAddr":"custody_read", "LockedCoins":"custody_read", "GetModuleAccount":"custody_read", "GetAccount":"custody_read",
}

// inventory is a syntactic selector inventory, not a resolved call graph.
// Include method values as well as calls. Do not follow symlinks.
func inventory(root string) ([]capabilitySite, error) {
 out:=make([]capabilitySite,0)
 for _,dir:=range []string{"app","offchain","x"} {
  err:=filepath.WalkDir(filepath.Join(root,dir),func(path string,d fs.DirEntry,err error)error{
   if err!=nil{return err}
   if d.Type()&os.ModeSymlink!=0{return fmt.Errorf("symlink in review scope: %s",path)}
   if d.IsDir()||!strings.HasSuffix(path,".go"){return nil}
   if !d.Type().IsRegular(){return fmt.Errorf("nonregular Go source: %s",path)}
   rel,err:=filepath.Rel(root,path);if err!=nil{return err}
   fset:=token.NewFileSet()
   file,err:=parser.ParseFile(fset,path,nil,parser.SkipObjectResolution);if err!=nil{return err}
   ast.Inspect(file,func(n ast.Node)bool{
    sel,ok:=n.(*ast.SelectorExpr);if !ok{return true}
    kind,ok:=selectors[sel.Sel.Name];if !ok{return true}
    p:=fset.PositionFor(sel.Sel.Pos(),false)
    out=append(out,capabilitySite{filepath.ToSlash(rel),p.Line,p.Column,sel.Sel.Name,kind,strings.HasSuffix(path,"_test.go")})
    return true
   })
   return nil
  });if err!=nil{return nil,err}
 }
 return out,nil
}

func main(){
 root:=flag.String("root",".","chain source directory")
 typed:=flag.Bool("typed",false,"resolve active non-test selectors using local Go export data")
 expected:=flag.String("expect-capabilities","","independently reviewed capability fingerprint (typed mode only)")
 flag.Parse()
 if !*typed&&*expected!=""{fmt.Fprintln(os.Stderr,"expected fingerprint requires typed mode");os.Exit(1)}
 if *typed{
  rows,err:=typedInventory(*root);if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
  groups:=groupCapabilities(rows)
  pin:=capabilityFingerprint(groups)
  report:=struct{Status string `json:"status"`;ProductionAuthorized bool `json:"production_authorized"`;Sites []typedSite `json:"sites"`;Capabilities []capabilityGroup `json:"capabilities"`;Fingerprint string `json:"capability_sha256"`}{"TYPED_SELECTOR_REVIEW_ONLY",false,rows,groups,pin}
  enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");if err=enc.Encode(report);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
  if *expected!=""&&*expected!=pin{fmt.Fprintln(os.Stderr,"capability fingerprint drift");os.Exit(1)};return
 }
 rows,err:=inventory(*root);if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 report:=struct{
  Status string `json:"status"`
  ProductionAuthorized bool `json:"production_authorized"`
  Sites []capabilitySite `json:"sites"`
 }{"SYNTACTIC_REVIEW_ONLY",false,rows}
 enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ")
 if err=enc.Encode(report);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}

type typedSite struct {
 capabilitySite
 Consumer string `json:"consumer"`
 Receiver string `json:"receiver"`
 DeclaringPackage string `json:"declaring_package"`
 Selection string `json:"selection"`
}

type listedPackage struct {
 Dir, ImportPath, Export string
 GoFiles, CgoFiles []string
 DepOnly bool
 ImportMap map[string]string
}

// Resolve the review root once, including macOS /var -> /private/var.
func canonicalReviewRoot(root string)(string,error){
 abs,e:=filepath.Abs(root);if e!=nil{return "",e}
 return filepath.EvalSymlinks(abs)
}
func reviewRelative(root,path string)(string,error){
 rel,e:=filepath.Rel(root,path)
 if e!=nil||rel==".."||strings.HasPrefix(rel,".."+string(filepath.Separator)){return "",fmt.Errorf("source outside review root")}
 return rel,nil
}
// Go list may return a physical directory while the caller supplied an
// alias. Check resolved containment and reject symlinked source entries.
func canonicalReviewSource(root,dir,name string)(string,error){
 if !filepath.IsLocal(name)||filepath.Base(name)!=name{return "",fmt.Errorf("invalid review source filename")}
 abs,e:=filepath.Abs(dir);if e!=nil{return "",e}
 real,e:=filepath.EvalSymlinks(abs);if e!=nil{return "",e}
 if _,e=reviewRelative(root,real);e!=nil{return "",e}
 if _,e=reviewRelative(root,abs);e==nil&&abs!=real{return "",fmt.Errorf("symlinked review source directory")}
 path:=filepath.Join(real,name)
 info,e:=os.Lstat(path);if e!=nil{return "",e}
 if !info.Mode().IsRegular(){return "",fmt.Errorf("nonregular review source")}
 return path,nil
}

// typedInventory uses the local pinned toolchain and its export data. It
// examines active non-test source, not dynamic dispatch or DI reachability.
// Missing dependencies/type errors fail the report, never silently downgrade.
func typedInventory(root string) ([]typedSite,error) {
 root,err:=canonicalReviewRoot(root);if err!=nil{return nil,err}
 cmd:=exec.Command("go","list","-mod=readonly","-deps","-export","-json","./app/...","./offchain/...","./x/...")
 cmd.Dir=root
 for _,v:=range os.Environ(){
  if !strings.HasPrefix(v,"GOPROXY=")&&!strings.HasPrefix(v,"GOSUMDB=")&&!strings.HasPrefix(v,"GOTOOLCHAIN=")&&!strings.HasPrefix(v,"GOWORK=")&&!strings.HasPrefix(v,"GO111MODULE=") {cmd.Env=append(cmd.Env,v)}
 }
 cmd.Env=append(cmd.Env,"GOPROXY=off","GOSUMDB=off","GOTOOLCHAIN=local","GOWORK=off","GO111MODULE=on")
 raw,err:=cmd.Output();if err!=nil{if exit,ok:=err.(*exec.ExitError);ok{return nil,fmt.Errorf("go list export data unavailable: %w: %s",err,exit.Stderr)};return nil,fmt.Errorf("go list export data unavailable: %w",err)}
 dec:=json.NewDecoder(strings.NewReader(string(raw)))
 exports:=map[string]string{};targets:=[]listedPackage{}
 for {var p listedPackage;err=dec.Decode(&p);if err==io.EOF{break};if err!=nil{return nil,err};if p.Export!=""{exports[p.ImportPath]=p.Export};if !p.DepOnly{targets=append(targets,p)}}
 if len(targets)==0{return nil,fmt.Errorf("no active target packages")}
 rows:=make([]typedSite,0)
 for _,p:=range targets {
  if len(p.CgoFiles)!=0{return nil,fmt.Errorf("cgo target unsupported: %s",p.ImportPath)}
  fset:=token.NewFileSet();files:=[]*ast.File{}
  for _,name:=range p.GoFiles{
   path,e:=canonicalReviewSource(root,p.Dir,name);if e!=nil{return nil,fmt.Errorf("%s: %w",p.ImportPath,e)}
   file,e:=parser.ParseFile(fset,path,nil,parser.SkipObjectResolution);if e!=nil{return nil,e};files=append(files,file)
  }
  lookup:=func(path string)(io.ReadCloser,error){if mapped:=p.ImportMap[path];mapped!=""{path=mapped};if file:=exports[path];file!=""{return os.Open(file)};return nil,fmt.Errorf("missing export for %s",path)}
  info:=types.Info{Selections:map[*ast.SelectorExpr]*types.Selection{},Uses:map[*ast.Ident]types.Object{}}
  cfg:=types.Config{Importer:importer.ForCompiler(fset,"gc",lookup),Sizes:types.SizesFor("gc",runtime.GOARCH)}
  if _,e:=cfg.Check(p.ImportPath,fset,files,&info);e!=nil{return nil,e}
  for _,file:=range files{ast.Inspect(file,func(n ast.Node)bool{
   s,ok:=n.(*ast.SelectorExpr);if !ok{return true};kind,ok:=selectors[s.Sel.Name];if !ok{return true}
   pos:=fset.PositionFor(s.Sel.Pos(),false);rel,_:=filepath.Rel(root,pos.Filename)
   r:=typedSite{capabilitySite:capabilitySite{filepath.ToSlash(rel),pos.Line,pos.Column,s.Sel.Name,kind,false},Consumer:p.ImportPath}
   obj:=info.Uses[s.Sel];r.Selection="package-selector"
   if sel:=info.Selections[s];sel!=nil{obj=sel.Obj();r.Receiver=types.TypeString(sel.Recv(),func(p *types.Package)string{return p.Path()});switch sel.Kind(){case types.FieldVal:r.Selection="field";case types.MethodVal:r.Selection="method-value";case types.MethodExpr:r.Selection="method-expression"}}
   if obj!=nil&&obj.Pkg()!=nil{r.DeclaringPackage=obj.Pkg().Path()};rows=append(rows,r);return true
  })}
 }
 sort.Slice(rows,func(i,j int)bool{a,b:=rows[i],rows[j];if a.Path!=b.Path{return a.Path<b.Path};if a.Line!=b.Line{return a.Line<b.Line};return a.Column<b.Column})
 return rows,nil
}

// Aggregate observed capabilities, never an authorization allowlist.
// Every group retains source evidence and the exact static receiver.
type capabilityGroup struct {
 Consumer string `json:"consumer"`
 Receiver string `json:"receiver"`
 DeclaringPackage string `json:"declaring_package"`
 Selector string `json:"selector"`
 Kind string `json:"kind"`
 Selection string `json:"selection"`
 Sites []capabilitySite `json:"sites"`
}
func groupCapabilities(rows []typedSite) []capabilityGroup {
 type key struct{consumer,receiver,pkg,selector,kind,selection string}
 groups:=map[key][]capabilitySite{}
 for _,r:=range rows {
  k:=key{r.Consumer,r.Receiver,r.DeclaringPackage,r.Selector,r.Kind,r.Selection}
  groups[k]=append(groups[k],r.capabilitySite)
 }
 out:=make([]capabilityGroup,0,len(groups))
 for k,sites:=range groups {
  sort.Slice(sites,func(i,j int)bool{a,b:=sites[i],sites[j];if a.Path!=b.Path{return a.Path<b.Path};if a.Line!=b.Line{return a.Line<b.Line};return a.Column<b.Column})
  out=append(out,capabilityGroup{k.consumer,k.receiver,k.pkg,k.selector,k.kind,k.selection,sites})
 }
 sort.Slice(out,func(i,j int)bool{
  a,b:=out[i],out[j]
  x,y:=[]string{a.Consumer,a.Receiver,a.DeclaringPackage,a.Selector,a.Kind,a.Selection},[]string{b.Consumer,b.Receiver,b.DeclaringPackage,b.Selector,b.Kind,b.Selection}
  for n:=range x {if x[n]!=y[n]{return x[n]<y[n]}}
  return false
 })
 return out
}

// Fingerprint the sorted grouped selector identities and occurrence counts,
// not line numbers. This detects review-surface drift, not semantic changes
// at identical selector sites or runtime authorization changes.
func capabilityFingerprint(groups []capabilityGroup) string {
 type item struct{Consumer,Receiver,DeclaringPackage,Selector,Kind,Selection string;Count int}
 rows:=make([]item,0,len(groups))
 for _,g:=range groups{rows=append(rows,item{g.Consumer,g.Receiver,g.DeclaringPackage,g.Selector,g.Kind,g.Selection,len(g.Sites)})}
 sort.Slice(rows,func(i,j int)bool{
  a,b:=rows[i],rows[j]
  x,y:=[]string{a.Consumer,a.Receiver,a.DeclaringPackage,a.Selector,a.Kind,a.Selection},[]string{b.Consumer,b.Receiver,b.DeclaringPackage,b.Selector,b.Kind,b.Selection}
  for n:=range x{if x[n]!=y[n]{return x[n]<y[n]}};return a.Count<b.Count
 })
 raw,err:=json.Marshal(rows);if err!=nil{panic(err)} // only strings and integers
 sum:=sha256.Sum256(append([]byte("inpinity.capability-selector-counts.v1\x00"),raw...))
 return hex.EncodeToString(sum[:])
}
