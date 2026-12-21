package policy

import (
 "fmt"
 "math/big"
 "regexp"
)

var riskID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")

type Opening struct {
 Project, Group string
 At int64
}
type MarketObservation struct {
 Project, Group string
 From, To int64
 Before, After uint64
 Comparable bool
}
type RiskReport struct {
 Openings, Flagged int
 Review string
 CandidateDays int
 PermanentReview bool
}

// Risk is a read-only study. Group linkage and comparable price evidence
// must be established upstream; neither is authenticated by this function.
func Risk(group string, now int64, openings []Opening, prices []MarketObservation) (RiskReport,error) {
 var out RiskReport
 if !riskID.MatchString(group)||now<=0||len(openings)>10000||len(prices)>10000 {return out,fmt.Errorf("invalid study input")}
 seen:=map[string]Opening{}
 for _,o:=range openings {
  if !riskID.MatchString(o.Project)||!riskID.MatchString(o.Group)||o.At<=0||o.At>now {return RiskReport{},fmt.Errorf("invalid opening")}
  if _,ok:=seen[o.Project];ok{return RiskReport{},fmt.Errorf("duplicate project")}
  seen[o.Project]=o
  if o.Group==group&&now-o.At<Day {out.Openings++}
 }
 flagged:=map[string]bool{}
 for _,p:=range prices {
  o,ok:=seen[p.Project]
  if !ok||o.Group!=p.Group||p.From<o.At||p.To<=p.From||p.To>now||p.Before==0{return RiskReport{},fmt.Errorf("invalid market observation")}
  if p.Group!=group||!p.Comparable||p.To-p.From>3600 {continue}
  // big.Int prevents overflow for arbitrary uint64 price units.
  ten:=new(big.Int).Mul(new(big.Int).SetUint64(p.After),big.NewInt(10))
  if ten.Cmp(new(big.Int).SetUint64(p.Before))<=0 {flagged[p.Project]=true}
 }
 out.Flagged=len(flagged)
 out.Review="normal"
 switch {
 case out.Openings>=10:out.Review="review";out.CandidateDays=365
 case out.Openings>=5:out.Review="review";out.CandidateDays=180
 case out.Openings>=3:out.Review="review";out.CandidateDays=30
 case out.Openings==2:out.Review="warning"
 }
 out.PermanentReview=out.Flagged>=3
 if out.Flagged>0 {out.Review="review"}
 return out,nil
}
