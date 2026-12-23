package policy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const PassportVersion = "inpinity.creator-passport.study.v1"

var quarterEnds = [5]int64{0, 90 * Day, 180 * Day, 270 * Day, Year}

// All identity, reviewer, LP-lock and evidence observations are trusted
// synthetic inputs. Digests bind references, not signatures or truth.
type PassportContext struct {
	Project, Owner, Revision string
	Now, Start, LockedSince, LockedUntil int64
	Reviewers map[string]bool
}

type QuarterRecord struct {
	Number uint8
	From, Until, ObservedAt int64
	Revision, Evidence string
}

type ReviewRecord struct {
	Revision, Evidence string
	LockedSince, LockedUntil int64
	ExternalEarlyReview bool
	Points [5]uint8
	Quarters []QuarterRecord
}

type PassportEvent struct {
	ID, Kind, Actor string
	At int64
	Review *ReviewRecord
	Target, Evidence, Decision string
}

type PassportResult struct {
	Version, Project, Revision, Head string
	CurrentReview, Status string
	Events int
	HasScore bool
	Score uint8
	Points [5]uint8
	ReviewSecondProject bool
	BonusCandidatePercent uint8
	OpenAppeal bool
}

func validQuarterRecords(start, now int64, q []QuarterRecord) ([4]bool, error) {
	var present [4]bool
	if len(q)>4 {return present, fmt.Errorf("too many quarters")}
	used:=map[string]bool{}
	for _,r:=range q {
		if r.Number<1||r.Number>4 {return present,fmt.Errorf("invalid quarter")}
		i:=int(r.Number)-1
		if present[i]||r.From<start||r.Until<r.From||
			r.From-start!=quarterEnds[i]||r.Until-start!=quarterEnds[i+1]||
			r.ObservedAt<r.Until||r.ObservedAt>now||
			!revisionPattern.MatchString(r.Revision)||!revisionPattern.MatchString(r.Evidence)||used[r.Evidence]{
			return present,fmt.Errorf("duplicate, premature or incomplete quarter evidence")
		}
		present[i]=true
		used[r.Evidence]=true
	}
	return present,nil
}

func passportHash(previous string, value any) (string,error) {
	raw,err:=json.Marshal(value)
	if err!=nil{return "",err}
	h:=sha256.New()
	h.Write([]byte(PassportVersion+"\n"+previous+"\n"))
	h.Write(raw)
	return hex.EncodeToString(h.Sum(nil)),nil
}

// ReplayPassport does not grant any rights. A second-project restriction or
// 5% benefit is a candidate for human review, never a fee or payout operation.
// The supplied reviewer allowlist is a fixed fixture for this replay.
func ReplayPassport(c PassportContext, events []PassportEvent)(PassportResult,error){
	bad:=func(msg string)(PassportResult,error){return PassportResult{},fmt.Errorf("%s",msg)}
	if !riskID.MatchString(c.Project)||!riskID.MatchString(c.Owner)||!revisionPattern.MatchString(c.Revision)||
		c.Start<=0||c.Now<c.Start||c.LockedSince<=0||c.LockedSince>c.Now||
		c.LockedUntil<c.LockedSince||len(events)>10000||len(c.Reviewers)>1000{
		return bad("invalid passport context")
	}
	for r:=range c.Reviewers {if !riskID.MatchString(r)||r==c.Owner{return bad("invalid independent reviewer")}}
	head,err:=passportHash("",struct{Project,Owner string; Start int64}{c.Project,c.Owner,c.Start})
	if err!=nil{return PassportResult{},err}
	out:=PassportResult{Version:PassportVersion,Project:c.Project,Revision:c.Revision,Head:head,Status:"PENDING_EVIDENCE"}
	seen:=map[string]bool{}
	appealed:=map[string]bool{}
	var current *ReviewRecord
	var reviewer,appealID string
	var evaluated Result
	previous:=c.Start
	for _,e:=range events {
		if !riskID.MatchString(e.ID)||!riskID.MatchString(e.Actor)||seen[e.ID]||e.At<previous||e.At>c.Now{
			return bad("invalid, duplicate or unordered event")
		}
		switch e.Kind{
		case "review":
			if !c.Reviewers[e.Actor]||e.Review==nil||appealID!=""||e.Target!=""||e.Evidence!=""||e.Decision!="" {
				return bad("invalid or contested review")
			}
			r:=e.Review
			if !revisionPattern.MatchString(r.Evidence){return bad("invalid review digest")}
			q,err:=validQuarterRecords(c.Start,e.At,r.Quarters)
			if err!=nil{return PassportResult{},err}
			result,err:=Assess(ReviewView{Now:e.At,ObservationStart:c.Start,LockedSince:r.LockedSince,LockedUntil:r.LockedUntil,
				Revision:r.Revision,ReviewedRevision:r.Revision,QuarterEvidence:q,IndependentApproval:true,
				ExternalEarlyReview:r.ExternalEarlyReview,Points:r.Points})
			if err!=nil{return PassportResult{},err}
			// A pending review remains evidence, but is not a scored passport.
			copyOfReview:=*r
			current=&copyOfReview
			reviewer=e.Actor
			evaluated=result
			out.CurrentReview=e.ID
		case "appeal":
			if e.Actor!=c.Owner||current==nil||appealID!=""||appealed[out.CurrentReview]||
				e.Target!=out.CurrentReview||e.Review!=nil||e.Decision!=""||!revisionPattern.MatchString(e.Evidence){
				return bad("invalid appeal")
			}
			appealID=e.ID
			appealed[out.CurrentReview]=true
		case "resolve":
			if !c.Reviewers[e.Actor]||e.Actor==reviewer||appealID==""||e.Target!=appealID||
				e.Review!=nil||!revisionPattern.MatchString(e.Evidence)||(e.Decision!="uphold"&&e.Decision!="withdraw"){
				return bad("invalid independent resolution")
			}
			if e.Decision=="withdraw"{
				current=nil
				evaluated=Result{}
			}
			appealID=""
		default:return bad("unknown passport event")
		}
		out.Head,err=passportHash(out.Head,e)
		if err!=nil{return PassportResult{},err}
		out.Events++
		seen[e.ID]=true
		previous=e.At
	}
	out.OpenAppeal=appealID!=""
	if out.OpenAppeal{out.Status="APPEAL_PENDING";return out,nil}
	if current==nil||!evaluated.HasScore{return out,nil}
	if current.Revision!=c.Revision||c.LockedSince>c.Start||c.LockedUntil<=c.Now||
		current.LockedUntil<=c.Now||c.LockedSince!=current.LockedSince||c.LockedUntil<current.LockedUntil{
		out.Status="STALE_REVIEW"
		return out,nil
	}
	out.Status=evaluated.Status
	out.Score=evaluated.Score
	out.HasScore=true
	out.Points=current.Points
	// An early score is never sufficient for economic or second-project benefits.
	if evaluated.Status=="ANNUAL_REVIEW_CANDIDATE"{
		out.ReviewSecondProject=out.Score<30
		if out.Score>=70{out.BonusCandidatePercent=5}
	}
	return out,nil
}

type FundingObservation struct {
	TxHash, Project, Source, Evidence string
	At, RestrictionObservedAt int64
	SourceRestricted bool
}

// FundingReview returns a count and deadline only. It never labels a
// recipient as restricted, and repeated transactions cannot extend a window
// by replay. The source restriction is an external historical assertion.
func FundingReview(project string, now int64, rows []FundingObservation)(int,int64,error){
	if !riskID.MatchString(project)||now<=0||len(rows)>10000{return 0,0,fmt.Errorf("invalid funding context")}
	seen:=map[string]bool{}
	count:=0
	var last int64
	for _,r:=range rows {
		if !revisionPattern.MatchString(r.TxHash)||!revisionPattern.MatchString(r.Evidence)||
			!riskID.MatchString(r.Project)||!riskID.MatchString(r.Source)||seen[r.TxHash]||
			r.At<=0||r.At>now||r.RestrictionObservedAt<0||r.RestrictionObservedAt>r.At||
			(r.SourceRestricted&&r.RestrictionObservedAt==0){
			return 0,0,fmt.Errorf("invalid funding observation")
		}
		seen[r.TxHash]=true
		if r.Project==project&&r.SourceRestricted&&now-r.At<Wait {
			if r.At>int64(1<<63-1)-Wait{return 0,0,fmt.Errorf("deadline overflow")}
			count++
			last=max(last,r.At+Wait)
		}
	}
	return count,last,nil
}
