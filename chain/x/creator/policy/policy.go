// Package policy models proposed creator lifecycle and project review rules.
// All inputs are synthetic snapshots. No signatures, claims, locks or scores are persisted.
package policy

import (
	"fmt"
	"math/big"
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

// CreditEligibilityView is a reviewed upstream snapshot, not authentication.
// Age alone never authorizes a loan or draws from the protected LP vault.
type CreditEligibilityView struct {
 Now, ActiveSince int64
 AuthenticatedRegistration, ContinuousActivity, IndependentApproval bool
 Blocked, HasOpenCredit bool
}
func ReviewCreditEligibility(v CreditEligibilityView) error {
 if v.ActiveSince<=0||v.Now<v.ActiveSince{return fmt.Errorf("invalid credit time snapshot")}
 if v.Now-v.ActiveSince<Year||!v.AuthenticatedRegistration||!v.ContinuousActivity||!v.IndependentApproval||v.Blocked||v.HasOpenCredit{
  return fmt.Errorf("credit review ineligible")
 }
 return nil
}

var creditAmountPattern=regexp.MustCompile("^(0|[1-9][0-9]{0,77})$")
// CreditRewardReview is arithmetic only. C is the borrower's own actually
// posted reward, never the global creator allocation or a wallet balance.
type CreditRewardReview struct { CreatorNet, PrincipalRepayment, LiquidityContribution, Outstanding string }
func creditAmount(s string)(*big.Int,error){
 if !creditAmountPattern.MatchString(s){return nil,fmt.Errorf("invalid credit amount")}
 n,_:=new(big.Int).SetString(s,10);if n.BitLen()>256{return nil,fmt.Errorf("credit amount overflow")};return n,nil
}
func ReviewCreditReward(personalReward,outstanding string)(CreditRewardReview,error){
 var empty CreditRewardReview
 c,e:=creditAmount(personalReward);if e!=nil{return empty,e}
 debt,e:=creditAmount(outstanding);if e!=nil{return empty,e}
 // R=min(debt,floor(6*C/13)); L=min(floor(C/13),floor(R/6)).
 r:=new(big.Int).Quo(new(big.Int).Mul(c,big.NewInt(6)),big.NewInt(13))
 if r.Cmp(debt)>0{r.Set(debt)}
 l:=new(big.Int).Quo(c,big.NewInt(13))
 limit:=new(big.Int).Quo(r,big.NewInt(6));if l.Cmp(limit)>0{l.Set(limit)}
 net:=new(big.Int).Sub(new(big.Int).Sub(c,r),l)
 return CreditRewardReview{net.String(),r.String(),l.String(),new(big.Int).Sub(debt,r).String()},nil
}

// CreditRecoveryReview is a hypothetical snapshot for one loan. IdentityPin
// must bind the independently authenticated chain/project/owner/loan/terms.
// This is not a keeper, account, receipt signature or loan authorization.
type CreditRecoveryReview struct {
 IdentityPin string
 LastOrdinal uint64
 Principal, Outstanding, Repaid, Liquidity string
}

func (s CreditRecoveryReview) Validate(expectedPin string) error {
 if !revisionPattern.MatchString(expectedPin)||s.IdentityPin!=expectedPin{return fmt.Errorf("credit identity mismatch")}
 p,e:=creditAmount(s.Principal);if e!=nil{return e}
 d,e:=creditAmount(s.Outstanding);if e!=nil{return e}
 r,e:=creditAmount(s.Repaid);if e!=nil{return e}
 l,e:=creditAmount(s.Liquidity);if e!=nil{return e}
 if p.Sign()==0||new(big.Int).Add(d,r).Cmp(p)!=0||l.Cmp(new(big.Int).Quo(r,big.NewInt(6)))>0||
  (s.LastOrdinal==0&&(r.Sign()!=0||l.Sign()!=0)){
  return fmt.Errorf("credit recovery invariant")
 }
 return nil
}

// AdvanceCreditReview is a pure transition over one already-posted personal
// reward receipt. Ordinals can be sparse; the future keeper must aggregate
// one receipt per loan/ordinal and prove no omission. Never use as authority
// to move bank funds; atomic persistence/receipt verification are separate.
func (s CreditRecoveryReview) AdvanceCreditReview(expectedPin string,ordinal uint64,personalReward string)(CreditRecoveryReview,CreditRewardReview,error){
 var empty CreditRewardReview
 if e:=s.Validate(expectedPin);e!=nil{return s,empty,e}
 if ordinal<=s.LastOrdinal||ordinal==0{return s,empty,fmt.Errorf("credit reward replay or regression")}
 result,e:=ReviewCreditReward(personalReward,s.Outstanding);if e!=nil{return s,empty,e}
 r,_:=creditAmount(s.Repaid);l,_:=creditAmount(s.Liquidity)
 dr,_:=creditAmount(result.PrincipalRepayment);dl,_:=creditAmount(result.LiquidityContribution)
 next:=s
 next.LastOrdinal=ordinal
 next.Outstanding=result.Outstanding
 next.Repaid=new(big.Int).Add(r,dr).String()
 next.Liquidity=new(big.Int).Add(l,dl).String()
 if e=next.Validate(expectedPin);e!=nil{return s,empty,e}
 return next,result,nil
}
