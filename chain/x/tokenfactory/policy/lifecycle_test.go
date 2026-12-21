package policy

import (
 "fmt"
 "testing"
)
func TestLifecycleAdminAndCap(t *testing.T){
 r:=fixture(t,"100")
 ev:=func(i int,kind,actor,before string)LifecycleEvent{return LifecycleEvent{ID:fmt.Sprintf("%064x",i),Evidence:fmt.Sprintf("%064x",i+100),Kind:kind,Actor:actor,BankBefore:before}}
 a:=ev(1,"mint",alice,"0");a.Units="100"
 b:=ev(2,"nominate",alice,"100");b.Target=bob
 c:=ev(3,"accept",bob,"100")
 d:=ev(4,"burn",bob,"100");d.Units="10";d.Spendable="10"
 e:=ev(5,"metadata",bob,"90");e.Target=fmt.Sprintf("%064x",999)
 f:=ev(6,"close",bob,"90")
 history:=[]LifecycleEvent{a,b,c,d,e,f}
 s,err:=ReplayLifecycle(r,history);if err!=nil{t.Fatal(err)}
 if s.Record.Creator!=alice||s.Admin!=bob||s.Record.Denom!=r.Denom||s.Supply!="90"||!s.Record.MintClosed||s.Events!=6{t.Fatalf("bad state %+v",s)}
 again,err:=ReplayLifecycle(r,history);if err!=nil||again!=s{t.Fatal("nondeterministic")}
 m:=ev(7,"mint",bob,"90");m.Units="1"
 if _,err:=ReplayLifecycle(r,append(history[:4:4],m));err==nil{t.Fatal("burn reopened gross cap")}
 if _,err:=ReplayLifecycle(r,append(history,m));err==nil{t.Fatal("closed mint")}
 bad:=ev(7,"metadata",alice,"90");bad.Target=e.Target
 if _,err:=ReplayLifecycle(r,append(history,bad));err==nil{t.Fatal("former admin")}
 if _,err:=ReplayLifecycle(r,append(history, f));err==nil{t.Fatal("replay")}
 if _,err:=ReplayLifecycle(r,[]LifecycleEvent{a,c});err==nil{t.Fatal("unapproved admin")}
}

func TestLifecycleNewAdminMintAndCancellation(t *testing.T) {
 r:=fixture(t,"100")
 ev:=func(i int,kind,actor,before string)LifecycleEvent{return LifecycleEvent{ID:fmt.Sprintf("%064x",i),Evidence:fmt.Sprintf("%064x",i+100),Kind:kind,Actor:actor,BankBefore:before}}
 a:=ev(1,"nominate",alice,"0");a.Target=bob
 b:=ev(2,"cancel",alice,"0")
 c:=ev(3,"accept",bob,"0")
 if _,err:=ReplayLifecycle(r,[]LifecycleEvent{a,b,c});err==nil{t.Fatal("cancelled nomination accepted")}
 m:=ev(4,"mint",bob,"0");m.Units="40"
 s,err:=ReplayLifecycle(r,[]LifecycleEvent{a,c,m});if err!=nil||s.Supply!="40"||s.Record.Creator!=alice{t.Fatalf("new admin mint: %+v %v",s,err)}
 m.Actor=alice
 if _,err:=ReplayLifecycle(r,[]LifecycleEvent{a,c,m});err==nil{t.Fatal("old admin mint accepted")}
}
