package main

import (
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

func TestCapabilityInventory(t *testing.T){
 root:=t.TempDir()
 for _,dir:=range []string{"app","offchain","x"}{if err:=os.Mkdir(filepath.Join(root,dir),0700);err!=nil{t.Fatal(err)}}
 write:=func(path,src string){t.Helper();if err:=os.WriteFile(filepath.Join(root,path),[]byte(src),0600);err!=nil{t.Fatal(err)}}
 write("app/a.go","package app\n// bank.MintCoins()\nfunc f(){ _ = \"bank.BurnCoins()\"; b.SendCoins(); _ = b.MintCoins; a.AuthKeeper.SetAccount() }\n")
 write("x/b_test.go","package x\nfunc f(){ b.BlockedAddr() }\n")
 rows,err:=inventory(root);if err!=nil{t.Fatal(err)}
 var got []string
 for _,r:=range rows{got=append(got,r.Selector);if r.Line<1||r.Column<1{t.Fatal(r)}}
 want:=[]string{"SendCoins","MintCoins","SetAccount","AuthKeeper","BlockedAddr"}
 if !reflect.DeepEqual(got,want)||len(rows)!=5||rows[0].TestFile||!rows[4].TestFile||rows[0].Path!="app/a.go"{t.Fatal(rows)}
 again,err:=inventory(root);if err!=nil||!reflect.DeepEqual(rows,again){t.Fatal("nondeterministic",err)}
 write("offchain/broken.go","not go")
 if _,err=inventory(root);err==nil{t.Fatal("accepted malformed Go source")}
 if err=os.Remove(filepath.Join(root,"offchain/broken.go"));err!=nil{t.Fatal(err)}
 if err=os.Symlink(filepath.Join(root,"app/a.go"),filepath.Join(root,"x/link.go"));err!=nil{t.Fatal(err)}
 if _,err=inventory(root);err==nil{t.Fatal("accepted symlink")}
}
