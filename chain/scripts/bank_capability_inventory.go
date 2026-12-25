// Read-only source review. No chain state, network, or dependency loading.
package main

import (
 "encoding/json"
 "flag"
 "fmt"
 "go/ast"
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
 flag.Parse()
 rows,err:=inventory(*root);if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 report:=struct{
  Status string `json:"status"`
  ProductionAuthorized bool `json:"production_authorized"`
  Sites []capabilitySite `json:"sites"`
 }{"SYNTACTIC_REVIEW_ONLY",false,rows}
 enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ")
 if err=enc.Encode(report);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
