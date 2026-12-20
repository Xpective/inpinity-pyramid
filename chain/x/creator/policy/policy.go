// Package policy models proposed creator lifecycle and project review rules.
// All inputs are synthetic snapshots. No signatures, claims, locks or scores are persisted.
package policy

import (
	"fmt"
	"regexp"
)

const (
	Day int64 = 86400
	Wait = 30 * Day
	Year = 365 * Day
	Version = "inpinity.creator-review.draft1"
)

var revisionPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// CreationView is hypothetical upstream state, not caller-provided authorization.
type CreationView struct {
	Now int64
	ClaimAt int64
	LastArchivedAt int64 // zero means never archived
	CitizenEligible bool
	HasReservedProject bool // includes pending, active, paused and disputed
}

func CanOpen(v CreationView) error {
	if v.ClaimAt <= 0 || v.Now < v.ClaimAt || v.LastArchivedAt < 0 ||
		v.LastArchivedAt > v.Now || (v.LastArchivedAt != 0 && v.LastArchivedAt < v.ClaimAt) {
		return fmt.Errorf("invalid time snapshot")
	}
	if !v.CitizenEligible || v.HasReservedProject {
		return fmt.Errorf("creator not eligible or project already reserved")
	}
	start := v.ClaimAt
	if v.LastArchivedAt > start {
		start = v.LastArchivedAt
	}
	if v.Now-start < Wait {
		return fmt.Errorf("creation waiting period")
	}
	return nil
}

// ReviewView is an already-reviewed, hypothetical project snapshot.
// The lock and quarter flags are assertions, not proof verification.
type ReviewView struct {
	Now int64
	ObservationStart int64
	LockedSince int64
	LockedUntil int64
	Revision string
	ReviewedRevision string
	QuarterEvidence [4]bool
	IndependentApproval bool
	ExternalEarlyReview bool
	// Candidate maxima: supply/admin 25, LP lock 25, evidence 20,
	// security/testing 20, disclosure 10.
	Points [5]uint8
}

type Result struct {
	Status string
	HasScore bool
	Score uint8
}

func Assess(v ReviewView) (Result, error) {
	if v.ObservationStart <= 0 || v.Now < v.ObservationStart ||
		v.LockedSince <= 0 || v.LockedSince > v.Now ||
		v.LockedUntil < v.LockedSince ||
		!revisionPattern.MatchString(v.Revision) ||
		!revisionPattern.MatchString(v.ReviewedRevision) {
		return Result{}, fmt.Errorf("invalid review snapshot")
	}
	maxima := [5]uint8{25,25,20,20,10}
	var score uint8
	for i, p := range v.Points {
		if p > maxima[i] {
			return Result{}, fmt.Errorf("points exceed rubric")
		}
		score += p
	}
	pending := Result{Status:"PENDING_EVIDENCE"}
	// Material revision changes need new review; old scores are historical.
	if v.Revision != v.ReviewedRevision || !v.IndependentApproval {
		return pending, nil
	}
	// The qualifying LP lock must cover the whole observation window.
	// An expired lock cannot support a current reviewed label.
	if v.LockedSince > v.ObservationStart || v.LockedUntil <= v.Now ||
		v.LockedUntil-v.ObservationStart < Year {
		return pending, nil
	}
	if v.Now-v.ObservationStart < Year {
		if v.ExternalEarlyReview {
			return Result{Status:"EARLY_REVIEW_CANDIDATE", HasScore:true, Score:score}, nil
		}
		return pending, nil
	}
	for _, present := range v.QuarterEvidence {
		if !present {
			return pending, nil
		}
	}
	return Result{Status:"ANNUAL_REVIEW_CANDIDATE", HasScore:true, Score:score}, nil
}
