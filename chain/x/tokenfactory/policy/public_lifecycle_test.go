package policy

import "testing"

func TestPublicLifecycleCandidateTransitions(t *testing.T){
 r:=fixture(t,"1000")
 mint,e:=PreviewPublicLifecycle(r,alice,"active",alice,"mint","1000","0","0")
 if e!=nil||mint.Next.GrossMinted!="1000"||mint.SupplyAfter!="1000"||r.GrossMinted!="0"{t.Fatal(mint,e)}
 paused,e:=PreviewPublicLifecycle(mint.Next,alice,"active",alice,"pause","","1000","750")
 if e!=nil||paused.StatusAfter!="paused"||paused.Next!=mint.Next{t.Fatal(paused,e)}
 burn,e:=PreviewPublicLifecycle(paused.Next,alice,"paused",bob,"burn","100","1000","250")
 if e!=nil||burn.SupplyAfter!="900"||burn.Next.GrossMinted!="1000"||burn.Next.Burned!="100"{t.Fatal(burn,e)}
 resumed,e:=PreviewPublicLifecycle(burn.Next,alice,"paused",alice,"resume","","900","750")
 if e!=nil||resumed.StatusAfter!="active"{t.Fatal(resumed,e)}
 if _,e=PreviewPublicLifecycle(resumed.Next,alice,"active",alice,"mint","1","900","750");e==nil{t.Fatal("burn reopened gross cap")}
 closed,e:=PreviewPublicLifecycle(burn.Next,alice,"paused",alice,"close","","900","750")
 if e!=nil||!closed.Next.MintClosed||closed.StatusAfter!="paused"{t.Fatal(closed,e)}
 resumed,e=PreviewPublicLifecycle(closed.Next,alice,"paused",alice,"resume","","900","750")
 if e!=nil||!resumed.Next.MintClosed{t.Fatal("resume changed irreversible closure",e)}
 if _,e=PreviewPublicLifecycle(resumed.Next,alice,"active",alice,"mint","1","900","750");e==nil{t.Fatal("closed mint reopened")}
 retired,e:=PreviewPublicLifecycle(closed.Next,alice,"paused",alice,"archive","","900","750")
 if e!=nil||retired.StatusAfter!="archived"||retired.SupplyAfter!="900"||retired.Next!=closed.Next{t.Fatal(retired,e)}
 holder,e:=PreviewPublicLifecycle(retired.Next,alice,"archived",bob,"burn","150","900","150")
 if e!=nil||holder.SupplyAfter!="750"||holder.Next.Burned!="250"{t.Fatal(holder,e)}
}

func TestPublicLifecycleCandidateDenials(t *testing.T){
 r:=fixture(t,"1000")
 for _,v:=range []struct{controller,status,actor,action,units,supply,balance string}{
  {bob,"active",alice,"mint","1","0","0"},
  {alice,"active",bob,"mint","1","0","0"},
  {alice,"paused",alice,"mint","1","0","0"},
  {alice,"disputed",alice,"mint","1","0","0"},
  {alice,"active",alice,"mint","1001","0","0"},
  {alice,"active",alice,"mint","01","0","0"},
  {alice,"active",alice,"mint","1","1","0"},
  {alice,"active",bob,"burn","1","0","0"},
  {alice,"active",bob,"close","","0","0"},
  {alice,"active",alice,"close","0","0","0"},
  {alice,"active",bob,"pause","","0","0"},
  {alice,"paused",alice,"pause","","0","0"},
  {alice,"active",alice,"resume","","0","0"},
  {alice,"disputed",alice,"resume","","0","0"},
  {alice,"paused",alice,"archive","","0","0"},
  {alice,"active",alice,"archive","","0","0"},
  {alice,"archived",alice,"resume","","0","0"},
  {alice,"active",alice,"reopen","","0","0"},
  {alice,"active",alice,"change-cap","1001","0","0"},
  {alice,"unknown",alice,"mint","1","0","0"},
 }{
  if _,e:=PreviewPublicLifecycle(r,v.controller,v.status,v.actor,v.action,v.units,v.supply,v.balance);e==nil{t.Fatal("accepted",v)}
 }
 bad:=r;bad.Denom="uinpi"
 if _,e:=PreviewPublicLifecycle(bad,alice,"active",alice,"mint","1","0","0");e==nil{t.Fatal("native issuance accepted")}
}
