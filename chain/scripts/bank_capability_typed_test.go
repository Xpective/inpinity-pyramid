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
 alias:=filepath.Join(t.TempDir(),"alias");if e=os.Symlink(root,alias);e!=nil{t.Fatal(e)}
 aliased,e:=typedInventory(alias);if e!=nil||!reflect.DeepEqual(rows,aliased){t.Fatal("alias inventory mismatch",e)}
 write("offchain/o.go","package offchain\nvar _ = missing\n")
 if _,e=typedInventory(root);e==nil{t.Fatal("accepted broken package")}
}

func TestCapabilityGroups(t *testing.T){
 site:=func(consumer,recv string,line int)typedSite{
  return typedSite{capabilitySite:capabilitySite{Path:"app/a.go",Line:line,Column:1,Selector:"SendCoins",Kind:"transfer"},Consumer:consumer,Receiver:recv,DeclaringPackage:"bank",Selection:"method-value"}
 }
 rows:=[]typedSite{site("app","Raw",9),site("app","Port",2),site("app","Raw",1),site("citizen","Port",3)}
 got:=groupCapabilities(rows)
 if len(got)!=3||got[0].Receiver!="Port"||len(got[1].Sites)!=2||got[1].Sites[0].Line!=1||got[2].Consumer!="citizen"{t.Fatal(got)}
 for i,j:=0,len(rows)-1;i<j;i,j=i+1,j-1{rows[i],rows[j]=rows[j],rows[i]}
 if !reflect.DeepEqual(got,groupCapabilities(rows)){t.Fatal("unstable grouping")}
}

func TestCapabilityFingerprintDrift(t *testing.T){
 a:=typedSite{capabilitySite:capabilitySite{Path:"a.go",Line:1,Column:2,Selector:"SendCoins",Kind:"transfer"},Consumer:"app",Receiver:"Port",DeclaringPackage:"bank",Selection:"method-value"}
 b:=a;b.Line=100
 pin:=capabilityFingerprint(groupCapabilities([]typedSite{a}))
 if len(pin)!=64||pin!=capabilityFingerprint(groupCapabilities([]typedSite{b})){t.Fatal("location-only drift")}
 b.Receiver="Raw"
 if pin==capabilityFingerprint(groupCapabilities([]typedSite{b})){t.Fatal("receiver drift not detected")}
 if pin==capabilityFingerprint(groupCapabilities([]typedSite{a,a})){t.Fatal("count drift not detected")}
 if pin==capabilityFingerprint(groupCapabilities(nil)){t.Fatal("removal not detected")}
 if capabilityFingerprint(groupCapabilities([]typedSite{a,b}))!=capabilityFingerprint(groupCapabilities([]typedSite{b,a})){t.Fatal("order drift")}
}

func TestCanonicalReviewSource(t *testing.T){
 parent:=t.TempDir();real:=filepath.Join(parent,"real");if e:=os.MkdirAll(filepath.Join(real,"app"),0700);e!=nil{t.Fatal(e)}
 file:=filepath.Join(real,"app","a.go");if e:=os.WriteFile(file,[]byte("package app\n"),0600);e!=nil{t.Fatal(e)}
 alias:=filepath.Join(parent,"alias");if e:=os.Symlink(real,alias);e!=nil{t.Fatal(e)}
 root,e:=canonicalReviewRoot(alias);if e!=nil{t.Fatal(e)}
 for _,dir:=range []string{filepath.Join(root,"app"),filepath.Join(alias,"app")}{p,e:=canonicalReviewSource(root,dir,"a.go");if e!=nil||p!=filepath.Join(root,"app","a.go"){t.Fatal(p,e)}}
 outside:=filepath.Join(parent,"outside");if e=os.Mkdir(outside,0700);e!=nil{t.Fatal(e)}
 if _,e=canonicalReviewSource(root,outside,"a.go");e==nil{t.Fatal("outside directory accepted")}
 if _,e=canonicalReviewSource(root,filepath.Join(root,"app"),"../a.go");e==nil{t.Fatal("traversal accepted")}
 if e=os.Symlink(file,filepath.Join(root,"app","link.go"));e!=nil{t.Fatal(e)}
 if _,e=canonicalReviewSource(root,filepath.Join(root,"app"),"link.go");e==nil{t.Fatal("source symlink accepted")}
 if e=os.Symlink(filepath.Join(root,"app"),filepath.Join(root,"nested"));e!=nil{t.Fatal(e)}
 if _,e=canonicalReviewSource(root,filepath.Join(root,"nested"),"a.go");e==nil{t.Fatal("directory symlink accepted")}
}
