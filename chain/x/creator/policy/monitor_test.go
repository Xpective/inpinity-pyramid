package policy

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestMonitorDemoFixture(t *testing.T){
	r,err:=MonitorDemo();if err!=nil{t.Fatal(err)}
	raw,err:=os.ReadFile("../../../explorer/creator-security-demo.json");if err!=nil{t.Fatal(err)}
	var fixture SecurityReport
	if err=json.Unmarshal(raw,&fixture);err!=nil{t.Fatal(err)}
	if !reflect.DeepEqual(r,fixture){t.Fatalf("demo drift: %+v / %+v",r,fixture)}
}

func TestMonitorBoundariesAndMissing(t *testing.T){
	c,e:=passportFixture()
	cur:=EconomicSnapshot{Project:c.Project,Revision:c.Revision,Source:"fixture",Evidence:hashChar("7"),At:c.Now,LaunchedAt:c.Now-48*3600,
		Decimals:6,Supply:"150",CreatorUnits:"135",NativeReserve:"100000000",NominalReserve:"100000000",
		LockedLP:"100",TotalLP:"100",LockedUntil:c.Now+1,Minted:"50",Burned:"0"}
	old:=cur;old.At-=3600;old.Supply="100";old.CreatorUnits="";old.Evidence=hashChar("8")
	r,err:=Monitor(c,[]PassportEvent{e},cur,&old)
	if err!=nil||r.PassportScore==nil||*r.PassportScore!=100||r.ReviewRequired{t.Fatalf("%+v %v",r,err)}
	for k,v:=range r.Checks{if v==nil||*v{t.Fatalf("boundary %s",k)}}
	cur.Minted="49"
	r,err=Monitor(c,nil,cur,&old)
	if err!=nil||r.Checks["supply_flow_mismatch"]==nil||!*r.Checks["supply_flow_mismatch"]{t.Fatal("missing mismatch")}
	cur.Minted="";cur.NativeReserve=""
	r,err=Monitor(c,nil,cur,&old)
	if err!=nil||r.Checks["supply_flow_mismatch"]!=nil||r.Checks["liquidity_under_100_inpi"]!=nil{t.Fatal("unknown treated as clear")}
	c.Now+=3601
	r,err=Monitor(c,nil,cur,&old)
	if err!=nil||!r.Stale{t.Fatal("staleness")}
	for _,v:=range r.Checks{if v!=nil{t.Fatal("stale signal")}}
	old.Revision=hashChar("9")
	if _,err=Monitor(c,nil,cur,&old);err==nil{t.Fatal("cross-revision input")}
}

func TestMonitorKnownNoLockAndUnknownExpiry(t *testing.T){
 c,e:=passportFixture()
 cur:=EconomicSnapshot{Project:c.Project,Revision:c.Revision,Source:"fixture",Evidence:hashChar("7"),At:c.Now,TotalLP:"100",LockedLP:"0"}
 r,err:=Monitor(c,[]PassportEvent{e},cur,nil)
 if err!=nil||r.Checks["lp_lock_insufficient"]==nil||!*r.Checks["lp_lock_insufficient"]||!r.ReviewRequired||r.AutomaticSanction||r.Authenticated{t.Fatal(r,err)}
 cur.LockedLP="100"
 r,err=Monitor(c,[]PassportEvent{e},cur,nil)
 if err!=nil||r.Checks["lp_lock_insufficient"]!=nil||!r.ReviewRequired||r.AutomaticSanction{t.Fatal(r,err)}
}
