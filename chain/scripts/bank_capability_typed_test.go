package main

import (
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

func TestTypedCapabilityInventory(t *testing.T){
 root:=t.TempDir()
 write:=func(path,src string){t.Helper();p:=filepath.Join(root,path);if e:=os.MkdirAll(filepath.Dir(p),0700);e!=nil{t.Fatal(e)};if e:=os.WriteFile(p,[]byte(src),0600);e!=nil{t.Fatal(e)}}
 write("go.mod","module example.test/chain\n\ngo 1.23\n")
 write("x/bank/bank.go","package bank\ntype Port interface { SendCoins() }; type Raw struct{};func(Raw) MintCoins(){}\n")
 write("app/app.go","package app\nimport \"example.test/chain/x/bank\"\ntype App struct{BankKeeper bank.Port};func f(a App,r bank.Raw){ a.BankKeeper.SendCoins(); _=bank.Raw.MintCoins; _=r.MintCoins }\n")
 write("app/app_test.go","package app\nfunc test(a App){a.BankKeeper.SendCoins()}\n")
 write("offchain/o.go","package offchain\n")
 rows,e:=typedInventory(root);if e!=nil{t.Fatal(e)}
 var got []string
 for _,r:=range rows {got=append(got,r.Selector+":"+r.Selection+":"+r.DeclaringPackage);if r.Consumer!="example.test/chain/app"||r.TestFile{t.Fatal(r)}}
 want:=[]string{"BankKeeper:field:example.test/chain/app","SendCoins:method-value:example.test/chain/x/bank","MintCoins:method-expression:example.test/chain/x/bank","MintCoins:method-value:example.test/chain/x/bank"}
 if !reflect.DeepEqual(got,want){t.Fatal(rows)}
 if rows[1].Receiver!="example.test/chain/x/bank.Port"{t.Fatal(rows[1])}
 again,e:=typedInventory(root);if e!=nil||!reflect.DeepEqual(rows,again){t.Fatal("nondeterministic",e)}
 write("offchain/o.go","package offchain\nvar _ = missing\n")
 if _,e=typedInventory(root);e==nil{t.Fatal("accepted broken package")}
}
