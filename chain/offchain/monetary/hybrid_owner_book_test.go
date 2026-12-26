package monetary

import("reflect";"strings";"testing")

func TestHybridOwnerBookLifecycle(t *testing.T){
 p:=LiquidityBudgetPolicy{Burst:"12",PerTx:"10"}
 budget,err:=NewLiquidityBudget().Fund(p,1,"20");if err!=nil{t.Fatal(err)}
 policy,custody:=strings.Repeat("1",64),strings.Repeat("c",40)
 book:=NewHybridOwnerBook(policy,custody)
 c:=NativeCustodyClaim{ID:"liquidity/a",Module:"liquidity",Custody:custody,Owner:strings.Repeat("e",40),Units:"7"}
 run:=func(kind string,c NativeCustodyClaim,n,op string)(HybridOwnerBook,LiquidityBudgetState,error){
  return PlanHybridOwnerAction(book,policy,custody,p,budget,budget.Balance,NativeHybridEntitlementAction{Kind:kind,Claim:c,Units:n,EvidencePin:strings.Repeat(op,64)})
 }
 book,budget,err=run("reserve",c,"7","a");if err!=nil{t.Fatal(err)}
 other:=c;other.ID="liquidity/b";other.Units="6"
 snapshot:=book
 if b,s,e:=run("reserve",other,"6","b");e==nil||!reflect.DeepEqual(b,snapshot)||s!=budget{t.Fatal("overbook")}
 book,budget,err=run("settle",c,"4","b");if err!=nil||budget.Balance!="16"{t.Fatal(err,budget)}
 if _,_,e:=run("settle",c,"3","c");e==nil{t.Fatal("stale claim")}
 c.Units="3"
 if _,_,e:=run("settle",c,"3","b");e==nil{t.Fatal("replayed operation")}
 book,budget,err=run("release",c,"3","c");if err!=nil||book.Rows[0].Paid!="4"||book.Rows[0].Released!="3"{t.Fatal(err,book)}
 c.Units="7"
 if _,_,e:=run("reserve",c,"7","d");e==nil{t.Fatal("closed identity reopened")}
 claims,e:=ReviewHybridOwnerBook(book,policy,custody,p,budget,"16");if e!=nil||len(claims)!=0{t.Fatal(e)}
 if _,e=ReviewHybridOwnerBook(book,policy,custody,p,budget,"17");e==nil{t.Fatal("wrong bank balance")}
}
