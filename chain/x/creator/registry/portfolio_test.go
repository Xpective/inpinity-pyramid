package registry

import (
 "reflect"
 "testing"

 factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

func TestPortfolioV3MultipleAndRetired(t *testing.T){
 charter:=func(name string)factory.Record{
  c,e:=factory.Create(alice,name,"100",6,factory.CreatorView{ClaimOwner:alice});if e!=nil{t.Fatal(e)};return c
 }
 old:=PortfolioRow{"old","studio",alice,Project{1,100,"archived",charter("old")},200}
 one:=PortfolioRow{"alpha","studio",bob,Project{1,300,"active",charter("alpha")},0}
 two:=PortfolioRow{"beta","studio",alice,Project{2,400,"pending",charter("beta")},0}
 rows:=[]PortfolioRow{two,old,one}
 index,e:=BuildPortfolioIndex(rows,500);if e!=nil{t.Fatal(e)}
 if index.Version!=3||len(index.ByOwner[alice])!=3||len(index.LiveByOwner[alice])!=2||len(index.ByController[bob])!=1||len(index.ByOwner[bob])!=0||len(index.BySlot[1])!=2||index.ByName["old"]!=old.Project.Charter.Denom{t.Fatal(index)}
 again,e:=BuildPortfolioIndex([]PortfolioRow{one,two,old},500);if e!=nil||!reflect.DeepEqual(index,again){t.Fatal("noncanonical order",e)}
 if rows[0]!=two{t.Fatal("input modified")}
 if e=VerifyPortfolioIndex(rows,500,index);e!=nil{t.Fatal(e)}
 delete(index.ByName,"old")
 if VerifyPortfolioIndex(rows,500,index)==nil{t.Fatal("retired name omission")}
 for _,bad:=range []PortfolioRow{
  one,
  {"alpha","studio",alice,Project{3,400,"pending",charter("new")},0},
  {"new","studio",alice,Project{1,400,"pending",charter("new")},0},
  {"new","studio",alice,Project{3,400,"archived",charter("new")},399},
  {"new","studio",alice,Project{0,400,"pending",charter("new")},0},
 }{if _,e=BuildPortfolioIndex(append(append([]PortfolioRow{},rows...),bad),500);e==nil{t.Fatal("invalid portfolio accepted",bad)}}
}
