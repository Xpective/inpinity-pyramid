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
