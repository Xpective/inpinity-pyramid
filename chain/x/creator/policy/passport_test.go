package policy

import (
	"strings"
	"testing"
)

func hashChar(c string)string{return strings.Repeat(c,64)}
func passportFixture()(PassportContext,PassportEvent){
	c:=PassportContext{Project:"project",Owner:"owner",Revision:hashChar("a"),
		Now:Year+1,Start:1,LockedSince:1,LockedUntil:2*Year+1,
		Reviewers:map[string]bool{"auditor":true,"appeal-reviewer":true}}
	r:=&ReviewRecord{Revision:c.Revision,Evidence:hashChar("b"),LockedSince:1,LockedUntil:c.LockedUntil,
		Points:[5]uint8{25,25,20,20,10}}
	for i:=0;i<4;i++{
		r.Quarters=append(r.Quarters,QuarterRecord{uint8(i+1),1+quarterEnds[i],1+quarterEnds[i+1],1+quarterEnds[i+1],c.Revision,hashChar(string(rune('c'+i)))})
	}
	return c,PassportEvent{ID:"review",Kind:"review",Actor:"auditor",At:c.Now,Review:r}
}

func TestPassportScoreQuarterAndRevision(t *testing.T){
	c,e:=passportFixture()
	r,err:=ReplayPassport(c,[]PassportEvent{e})
	if err!=nil||!r.HasScore||r.Score!=100||r.BonusCandidatePercent!=5{t.Fatalf("%+v %v",r,err)}
	again,err:=ReplayPassport(c,[]PassportEvent{e})
	if err!=nil||again!=r{t.Fatal("nondeterministic replay")}
	e.Review.Points=[5]uint8{10,10,5,4,0}
	r,err=ReplayPassport(c,[]PassportEvent{e})
	if err!=nil||r.Score!=29||!r.ReviewSecondProject||r.BonusCandidatePercent!=0{t.Fatalf("%+v %v",r,err)}
	e.Review.Points=[5]uint8{20,20,10,10,10}
	r,err=ReplayPassport(c,[]PassportEvent{e})
	if err!=nil||r.Score!=70||r.BonusCandidatePercent!=5{t.Fatalf("%+v %v",r,err)}
	c.Revision=hashChar("9")
	r,err=ReplayPassport(c,[]PassportEvent{e})
	if err!=nil||r.HasScore||r.Status!="STALE_REVIEW"{t.Fatalf("%+v %v",r,err)}
	c.Revision=e.Review.Revision
	e.Review.Quarters[1].Evidence=e.Review.Quarters[0].Evidence
	if _,err=ReplayPassport(c,[]PassportEvent{e});err==nil{t.Fatal("duplicate evidence")}
}

func TestPassportAppealAndEarly(t *testing.T){
	c,e:=passportFixture()
	a:=PassportEvent{ID:"appeal",Kind:"appeal",Actor:c.Owner,At:c.Now,Target:e.ID,Evidence:hashChar("7")}
	r,err:=ReplayPassport(c,[]PassportEvent{e,a})
	if err!=nil||r.HasScore||!r.OpenAppeal{t.Fatalf("%+v %v",r,err)}
	x:=PassportEvent{ID:"resolve",Kind:"resolve",Actor:e.Actor,At:c.Now,Target:a.ID,Evidence:hashChar("8"),Decision:"uphold"}
	if _,err=ReplayPassport(c,[]PassportEvent{e,a,x});err==nil{t.Fatal("self resolution")}
	x.Actor="appeal-reviewer"
	r,err=ReplayPassport(c,[]PassportEvent{e,a,x})
	if err!=nil||!r.HasScore||r.OpenAppeal{t.Fatalf("%+v %v",r,err)}
	x.Decision="withdraw"
	r,err=ReplayPassport(c,[]PassportEvent{e,a,x})
	if err!=nil||r.HasScore{t.Fatalf("%+v %v",r,err)}
	e.At=30*Day+1
	e.Review.Quarters=nil
	e.Review.ExternalEarlyReview=true
	r,err=ReplayPassport(c,[]PassportEvent{e})
	if err!=nil||!r.HasScore||r.BonusCandidatePercent!=0||r.ReviewSecondProject{t.Fatalf("%+v %v",r,err)}
	e.Actor=c.Owner
	if _,err=ReplayPassport(c,[]PassportEvent{e});err==nil{t.Fatal("owner review")}
}

func TestFundingReviewWindow(t *testing.T){
	r:=FundingObservation{TxHash:hashChar("a"),Project:"p",Source:"s",Evidence:hashChar("b"),At:100,RestrictionObservedAt:99,SourceRestricted:true}
	n,until,err:=FundingReview("p",99+Wait,[]FundingObservation{r})
	if err!=nil||n!=1||until!=100+Wait{t.Fatalf("%d %d %v",n,until,err)}
	n,_,err=FundingReview("p",100+Wait,[]FundingObservation{r})
	if err!=nil||n!=0{t.Fatal("expired observation")}
	if _,_,err=FundingReview("p",100,[]FundingObservation{r,r});err==nil{t.Fatal("replay")}
	r.RestrictionObservedAt=101
	if _,_,err=FundingReview("p",101,[]FundingObservation{r});err==nil{t.Fatal("future evidence")}
}

func TestPassportLockCannotShortenReviewedCommitment(t *testing.T){
 c,e:=passportFixture()
 original:=c.LockedUntil
 for _,until:=range []int64{c.Now+1,original-1}{
  c.LockedUntil=until
  r,err:=ReplayPassport(c,[]PassportEvent{e})
  if err!=nil||r.HasScore||r.Status!="STALE_REVIEW"||r.BonusCandidatePercent!=0||r.ReviewSecondProject{t.Fatal(r,err)}
 }
 for _,until:=range []int64{original,original+Day}{
  c.LockedUntil=until
  r,err:=ReplayPassport(c,[]PassportEvent{e})
  if err!=nil||!r.HasScore||r.Score!=100||r.BonusCandidatePercent!=5{t.Fatal(r,err)}
 }
}
