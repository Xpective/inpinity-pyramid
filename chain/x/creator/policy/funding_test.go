package policy

import(
 "reflect"
 "strings"
 "testing"
)
func TestCreditPortfolioSharedPrincipal(t *testing.T){
 gen:=strings.Repeat("a",64)
 makeID:=func(project,owner,loan string)CreditIdentity{return CreditIdentity{"fixture",gen,project,strings.Repeat(owner,40),strings.Repeat(loan,64),strings.Repeat("d",64),"creator-credit-principal"}}
 i,j:=makeID("pitrone","a","b"),makeID("other","b","c")
 v:=CreditEligibilityView{Now:1+Year,ActiveSince:1,AuthenticatedRegistration:true,ContinuousActivity:true,IndependentApproval:true}
 p:=CreditPortfolioReview{Capital:"100",Cash:"100"}
 a,e:=ReviewCreditDraw(p,"100","fixture",gen,"100",i,"60","60","60",v);if e!=nil||a.Cash!="40"{t.Fatal(a,e)}
 for _,x:=range []struct{id CreditIdentity;n,limit,stress string}{
  {j,"41","100","100"},{j,"40","39","100"},{j,"40","100","39"},{i,"1","100","100"},
 }{got,e:=ReviewCreditDraw(a,"100","fixture",gen,"40",x.id,x.n,x.limit,x.stress,v);if e==nil||!reflect.DeepEqual(got,a){t.Fatal("unbacked draw",x,got,e)}}
 b,e:=ReviewCreditDraw(a,"100","fixture",gen,"40",j,"40","40","40",v);if e!=nil||b.Cash!="0"{t.Fatal(b,e)}
 pin,_:=CreditIdentityPin(i)
 before:=CreditRewardBalances{"13","0","0","0","1000"}
 after:=CreditRewardBalances{"0","6","6","1","1000"}
 next,res,e:=ReviewPortfolioRepayment(b,"100","fixture",gen,pin,10,"13",before,after)
 if e!=nil||res.CreatorNet!="6"||next.Cash!="6"||next.Loans[0].State.Outstanding!="54"||next.Loans[1]!=b.Loans[1]{t.Fatal(next,res,e)}
 for _,bad:=range []CreditRewardBalances{before,{"0","5","7","1","1000"},{"0","6","6","1","1001"},{"0","6","6","0","1000"}}{
  got,_,e:=ReviewPortfolioRepayment(b,"100","fixture",gen,pin,10,"13",before,bad);if e==nil||!reflect.DeepEqual(got,b){t.Fatal("bad repayment",bad)}
 }
 replayBefore:=CreditRewardBalances{"13","6","6","1","1000"}
 replayAfter:=CreditRewardBalances{"0","12","12","2","1000"}
 if _,_,e=ReviewPortfolioRepayment(next,"100","fixture",gen,pin,10,"13",replayBefore,replayAfter);e==nil{t.Fatal("repayment replay")}
 if e=next.Validate("101","fixture",gen,"6");e==nil{t.Fatal("changed original capital")}
 if e=next.Validate("100","fixture",gen,"7");e==nil{t.Fatal("unbacked cash")}
}
func TestMilestonesAndMaintenance(t *testing.T){
 owner,reviewer:=strings.Repeat("a",40),strings.Repeat("b",40)
 reviewers:=map[string]bool{reviewer:true}
 events:=[]MilestoneEvidence{}
 for j,want:=range []string{"5","15","30","50","75","101"}{
  events=append(events,MilestoneEvidence{uint8(j+1),strings.Repeat(string(rune('a'+j)),64),reviewer,int64(j+1)})
  got,e:=ReviewMilestones(owner,"101","101",want,10,events,reviewers)
  if e!=nil||got.Released!=want||got.Completed!=uint8(j+1){t.Fatal(got,e)}
 }
 if _,e:=ReviewMilestones(owner,"101","100","101",10,events,reviewers);e==nil{t.Fatal("unfunded milestone")}
 if _,e:=ReviewMilestones(owner,"101","101","100",10,events,reviewers);e==nil{t.Fatal("incorrect paid amount")}
 bad:=append([]MilestoneEvidence(nil),events...);bad[1].Digest=bad[0].Digest
 if _,e:=ReviewMilestones(owner,"101","101","101",10,bad,reviewers);e==nil{t.Fatal("replayed evidence")}
 bad=append([]MilestoneEvidence(nil),events...);bad[0].Reviewer=owner
 if _,e:=ReviewMilestones(owner,"101","101","101",10,bad,map[string]bool{owner:true,reviewer:true});e==nil{t.Fatal("self review")}
 for _,x:=range []struct{days int64;verified bool;want string}{{29,true,"CURRENT"},{30,true,"CHECKPOINT_30"},{60,true,"WARNING_60"},{90,true,"FUTURE_SUPPORT_REVIEW_90"},{180,true,"FUTURE_SUPPORT_REVIEW_180"},{180,false,"EVIDENCE_REQUIRED"}}{
  got,e:=ReviewMaintenance(1+x.days*Day,1,x.verified);if e!=nil||got!=x.want{t.Fatal(got,e)}
 }
}

func TestCreditDrawAndMilestoneReserveDeltas(t *testing.T){
 gen:=strings.Repeat("a",64)
 i:=CreditIdentity{"fixture",gen,"pitrone",strings.Repeat("a",40),strings.Repeat("b",64),strings.Repeat("d",64),"creator-credit-principal"}
 v:=CreditEligibilityView{Now:1+Year,ActiveSince:1,AuthenticatedRegistration:true,ContinuousActivity:true,IndependentApproval:true}
 p:=CreditPortfolioReview{Capital:"100",Cash:"100"}
 next,e:=ReviewCreditDraw(p,"100","fixture",gen,"100",i,"60","60","60",v);if e!=nil{t.Fatal(e)}
 before:=CreditDrawBalances{"100","10","1000"}
 after:=CreditDrawBalances{"40","70","1000"}
 if e=VerifyCreditDrawDelta(p,next,"100","fixture",gen,before,after);e!=nil{t.Fatal(e)}
 for _,bad:=range []CreditDrawBalances{before,{"40","69","1000"},{"40","70","1001"},{"41","70","1000"}}{
  if VerifyCreditDrawDelta(p,next,"100","fixture",gen,before,bad)==nil{t.Fatal("unbacked draw delta",bad)}
 }
 awards:=[]MilestoneCommitment{{strings.Repeat("a",64),"60","9"},{strings.Repeat("b",64),"40","2"}}
 free,e:=ReviewMilestoneReserve("100","89",awards);if e!=nil||free!="0"{t.Fatal(free,e)}
 for _,bad:=range [][]MilestoneCommitment{
  append(append([]MilestoneCommitment(nil),awards...),MilestoneCommitment{strings.Repeat("c",64),"1","0"}),
  {{awards[0].ID,"60","9"},{awards[0].ID,"40","2"}},
  {{awards[0].ID,"60","61"}},
 }{if _,e=ReviewMilestoneReserve("100","89",bad);e==nil{t.Fatal("invalid awards",bad)}}
 if _,e=ReviewMilestoneReserve("100","90",awards);e==nil{t.Fatal("wrong bank reserve")}
}
