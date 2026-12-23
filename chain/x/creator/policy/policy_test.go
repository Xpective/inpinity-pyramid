package policy

import (
	"strings"
	"testing"
)

func TestCreationWaitingBoundary(t *testing.T) {
	v := CreationView{ClaimAt:1, Now:Wait, CitizenEligible:true}
	if CanOpen(v) == nil { t.Fatal("early creation") }
	v.Now++
	if err := CanOpen(v); err != nil { t.Fatal(err) }
	v.HasReservedProject = true
	if CanOpen(v) == nil { t.Fatal("second reserved project") }
}

func TestArchiveCooldownAndEligibility(t *testing.T) {
	v := CreationView{ClaimAt:1, LastArchivedAt:Wait+1, Now:2*Wait, CitizenEligible:true}
	if CanOpen(v) == nil { t.Fatal("archive bypass") }
	v.Now++
	if err := CanOpen(v); err != nil { t.Fatal(err) }
	v.CitizenEligible = false
	if CanOpen(v) == nil { t.Fatal("citizen gate bypass") }
	v.CitizenEligible = true
	v.LastArchivedAt = v.Now+1
	if CanOpen(v) == nil { t.Fatal("future archive") }
}

func reviewFixture() ReviewView {
	r := strings.Repeat("a",64)
	return ReviewView{Now:Year+1, ObservationStart:1, LockedSince:1,
		LockedUntil:2*Year+1, Revision:r, ReviewedRevision:r,
		QuarterEvidence:[4]bool{true,true,true,true},
		IndependentApproval:true, Points:[5]uint8{25,25,20,20,10}}
}

func TestAnnualReviewBoundary(t *testing.T) {
	v := reviewFixture()
	v.Now--
	r, err := Assess(v)
	if err != nil || r.HasScore { t.Fatalf("premature %+v %v",r,err) }
	v.Now++
	r, err = Assess(v)
	if err != nil || !r.HasScore || r.Score != 100 || r.Status != "ANNUAL_REVIEW_CANDIDATE" {
		t.Fatalf("annual %+v %v",r,err)
	}
}

func TestEarlyReviewSeparate(t *testing.T) {
	v := reviewFixture()
	v.Now = 30*Day+1
	v.QuarterEvidence = [4]bool{}
	v.ExternalEarlyReview = true
	r, err := Assess(v)
	if err != nil || !r.HasScore || r.Status != "EARLY_REVIEW_CANDIDATE" { t.Fatalf("%+v %v",r,err) }
	v.IndependentApproval = false
	r, err = Assess(v)
	if err != nil || r.HasScore { t.Fatal("payment or external flag alone cannot approve") }
}

func TestReviewNeedsEvidenceAndCurrentLock(t *testing.T) {
	for _, change := range []func(*ReviewView){
		func(v *ReviewView){ v.QuarterEvidence[2] = false },
		func(v *ReviewView){ v.LockedSince++ },
		func(v *ReviewView){ v.LockedUntil = v.Now },
		func(v *ReviewView){ v.ReviewedRevision = strings.Repeat("b",64) },
		func(v *ReviewView){ v.IndependentApproval = false },
	} {
		v := reviewFixture()
		change(&v)
		r,err := Assess(v)
		if err != nil || r.HasScore { t.Fatalf("accepted stale/insufficient evidence %+v %v",r,err) }
	}
}

func TestScoreChangesAndBounds(t *testing.T) {
	v := reviewFixture()
	v.Points = [5]uint8{20,25,15,12,8}
	r,err := Assess(v)
	if err != nil || r.Score != 80 || !r.HasScore { t.Fatalf("%+v %v",r,err) }
	v.Points[3] = 2
	r,err = Assess(v)
	if err != nil || r.Score != 70 { t.Fatalf("%+v %v",r,err) }
	v.Points[0] = 26
	if _,err := Assess(v); err == nil { t.Fatal("excess points") }
}

func TestInvalidReview(t *testing.T) {
	v := reviewFixture()
	v.Revision = "invalid"
	if _,err := Assess(v); err == nil { t.Fatal("bad revision") }
	v = reviewFixture()
	v.Now = 0
	if _,err := Assess(v); err == nil { t.Fatal("bad time") }
}

func TestCreditEligibility365Days(t *testing.T){
 base:=CreditEligibilityView{Now:1+Year,ActiveSince:1,AuthenticatedRegistration:true,ContinuousActivity:true,IndependentApproval:true}
 if e:=ReviewCreditEligibility(base);e!=nil{t.Fatal(e)}
 for _,days:=range []int64{0,364}{v:=base;v.Now=1+days*Day;if e:=ReviewCreditEligibility(v);e==nil{t.Fatal("early credit",days)}}
 later:=base;later.Now+=Day;if e:=ReviewCreditEligibility(later);e!=nil{t.Fatal(e)}
 for _,change:=range []func(*CreditEligibilityView){
  func(v *CreditEligibilityView){v.AuthenticatedRegistration=false},func(v *CreditEligibilityView){v.ContinuousActivity=false},
  func(v *CreditEligibilityView){v.IndependentApproval=false},func(v *CreditEligibilityView){v.Blocked=true},
  func(v *CreditEligibilityView){v.HasOpenCredit=true},func(v *CreditEligibilityView){v.ActiveSince=0},
 }{v:=base;change(&v);if e:=ReviewCreditEligibility(v);e==nil{t.Fatal("invalid eligibility",v)}}
}
func TestCreditPersonalRewardConservation(t *testing.T){
 for _,v:=range []struct{c,debt string;want CreditRewardReview}{
  {"13000000000000000000","100000000000000000000",CreditRewardReview{"6000000000000000000","6000000000000000000","1000000000000000000","94000000000000000000"}},
  {"130000000000000000","100000000000000000000",CreditRewardReview{"60000000000000000","60000000000000000","10000000000000000","99940000000000000000"}},
  {"13","5",CreditRewardReview{"8","5","0","0"}},
  {"13","6",CreditRewardReview{"6","6","1","0"}},
  {"13","0",CreditRewardReview{"13","0","0","0"}},
  {"0","100",CreditRewardReview{"0","0","0","100"}},
  {"1","100",CreditRewardReview{"1","0","0","100"}},
  {"12","100",CreditRewardReview{"7","5","0","95"}},
 }{got,e:=ReviewCreditReward(v.c,v.debt);if e!=nil||got!=v.want{t.Fatal(v,got,e)}}
 for _,v:=range [][2]string{{"-1","1"},{"01","1"},{"1","1.0"},{"1",""},{"1","-1"}}{if _,e:=ReviewCreditReward(v[0],v[1]);e==nil{t.Fatal("bad amount",v)}}
}

func TestCreditRecoveryReplayAndConservation(t *testing.T){
 const pin="aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
 start:=CreditRecoveryReview{IdentityPin:pin,Principal:"11",Outstanding:"11",Repaid:"0",Liquidity:"0"}
 next,result,e:=start.AdvanceCreditReview(pin,10,"13")
 if e!=nil||result.CreatorNet!="6"||next.Outstanding!="5"||next.Repaid!="6"||next.Liquidity!="1"{t.Fatal(next,result,e)}
 // Copy simulates an already restored typed snapshot; not a persistence test.
 restored:=next
 if got,_,e:=restored.AdvanceCreditReview(pin,10,"13");e==nil||got!=restored{t.Fatal("replay",got,e)}
 if got,_,e:=restored.AdvanceCreditReview(pin,9,"13");e==nil||got!=restored{t.Fatal("regression",got,e)}
 final,result,e:=restored.AdvanceCreditReview(pin,15,"13")
 if e!=nil||final.Outstanding!="0"||final.Repaid!="11"||final.Liquidity!="1"||result.CreatorNet!="8"{t.Fatal(final,result,e)}
 done,result,e:=final.AdvanceCreditReview(pin,16,"13")
 if e!=nil||done.Repaid!=final.Repaid||done.Liquidity!=final.Liquidity||result.CreatorNet!="13"{t.Fatal(done,result,e)}
 for _,change:=range []func(*CreditRecoveryReview){
  func(s *CreditRecoveryReview){s.Outstanding="6"},func(s *CreditRecoveryReview){s.Liquidity="2"},
  func(s *CreditRecoveryReview){s.LastOrdinal=0},func(s *CreditRecoveryReview){s.Principal="0"},
  func(s *CreditRecoveryReview){s.IdentityPin="wrong"},
 }{bad:=next;change(&bad);if bad.Validate(pin)==nil{t.Fatal("corrupt credit snapshot",bad)}}
 if next.Validate("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")==nil{t.Fatal("wrong loan identity")}
}
