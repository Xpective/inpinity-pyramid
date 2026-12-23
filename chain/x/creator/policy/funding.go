package policy

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/big"
 "regexp"
)

var fundingOwner=regexp.MustCompile("^[0-9a-f]{40}$")

// CreditIdentity binds a loan to the original authenticated project and
// separate principal bucket. No automatic transfer of debt with a project.
type CreditIdentity struct {
 Chain, Genesis, Project, Owner, Loan, Terms, Bucket string
}
func CreditIdentityPin(i CreditIdentity)(string,error){
 if !riskID.MatchString(i.Chain)||!revisionPattern.MatchString(i.Genesis)||
 !riskID.MatchString(i.Project)||!fundingOwner.MatchString(i.Owner)||
 !revisionPattern.MatchString(i.Loan)||!revisionPattern.MatchString(i.Terms)||
 i.Bucket!="creator-credit-principal"{return "",fmt.Errorf("invalid credit identity")}
 raw,e:=json.Marshal(i);if e!=nil{return "",e}
 h:=sha256.Sum256(append([]byte("inpinity.creator.credit.review.v1\x00"),raw...))
 return hex.EncodeToString(h[:]),nil
}
type CreditLoanReview struct{
 Identity CreditIdentity
 State CreditRecoveryReview
}
// CreditPortfolioReview is a bounded read-only aggregate over existing loan
// records, not another ledger. Closed loans are retained; writeoffs and new
// funding are not implemented. Capital is independently pinned principal,
// not LP principal, creator-token valuation or a future reward forecast.
type CreditPortfolioReview struct {
 Capital, Cash string
 Loans []CreditLoanReview
}
func (p CreditPortfolioReview) Validate(capital,chain,genesis,bankCash string)error{
 if p.Capital!=capital||p.Cash!=bankCash||!riskID.MatchString(chain)||!revisionPattern.MatchString(genesis)||len(p.Loans)>10000{return fmt.Errorf("portfolio context")}
 cap,e:=creditAmount(capital);if e!=nil{return e}
 cash,e:=creditAmount(bankCash);if e!=nil{return e}
 outstanding:=new(big.Int)
 ids,projects:=map[string]bool{},map[string]bool{}
 for _,l:=range p.Loans{
  i:=l.Identity
  pin,e:=CreditIdentityPin(i);if e!=nil{return e}
  if i.Chain!=chain||i.Genesis!=genesis||ids[i.Loan]{return fmt.Errorf("duplicate or foreign loan")}
  ids[i.Loan]=true
  if e=l.State.Validate(pin);e!=nil{return e}
  d,_:=creditAmount(l.State.Outstanding)
  if d.Sign()>0{
   if projects[i.Project]{return fmt.Errorf("multiple open project loans")}
   projects[i.Project]=true
  }
  outstanding.Add(outstanding,d)
 }
 if new(big.Int).Add(cash,outstanding).Cmp(cap)!=0{return fmt.Errorf("unbacked portfolio principal")}
 return nil
}
// ReviewCreditDraw is a proposed portfolio transition. Limits are
// independently approved integer caps, not inferred from passport scores.
// Actual bank transfer and authenticated approval must occur atomically.
func ReviewCreditDraw(p CreditPortfolioReview,capital,chain,genesis,bankCash string,i CreditIdentity,
 principal,projectLimit,stressLimit string,v CreditEligibilityView)(CreditPortfolioReview,error){
 if e:=p.Validate(capital,chain,genesis,bankCash);e!=nil{return p,e}
 if e:=ReviewCreditEligibility(v);e!=nil{return p,e}
 pin,e:=CreditIdentityPin(i);if e!=nil{return p,e}
 if i.Chain!=chain||i.Genesis!=genesis||len(p.Loans)>=10000{return p,fmt.Errorf("foreign loan or portfolio full")}
 n,e:=creditAmount(principal);if e!=nil||n.Sign()==0{return p,fmt.Errorf("invalid principal")}
 a,e:=creditAmount(projectLimit);if e!=nil{return p,e}
 b,e:=creditAmount(stressLimit);if e!=nil{return p,e}
 cash,_:=creditAmount(bankCash)
 if n.Cmp(a)>0||n.Cmp(b)>0||n.Cmp(cash)>0{return p,fmt.Errorf("credit limits")}
 next:=p
 next.Cash=new(big.Int).Sub(cash,n).String()
 next.Loans=append(append([]CreditLoanReview(nil),p.Loans...),CreditLoanReview{i,CreditRecoveryReview{IdentityPin:pin,Principal:principal,Outstanding:principal,Repaid:"0",Liquidity:"0"}})
 if e=next.Validate(capital,chain,genesis,next.Cash);e!=nil{return p,e}
 return next,nil
}
// CreditRewardBalances represents five independently bound accounts and
// total native supply. Reward source is the already-posted PERSONAL reward
// bucket; no debit of the borrower's unrelated wallet holdings.
type CreditRewardBalances struct { RewardSource, Creator, PrincipalVault, Liquidity, Supply string }
func ReviewPortfolioRepayment(p CreditPortfolioReview,capital,chain,genesis,loanPin string,ordinal uint64,
 personalReward string,before,after CreditRewardBalances)(CreditPortfolioReview,CreditRewardReview,error){
 var empty CreditRewardReview
 if e:=p.Validate(capital,chain,genesis,before.PrincipalVault);e!=nil{return p,empty,e}
 idx:=-1
 for j,l:=range p.Loans{if l.State.IdentityPin==loanPin{idx=j;break}}
 if idx<0{return p,empty,fmt.Errorf("unknown loan")}
 updated,result,e:=p.Loans[idx].State.AdvanceCreditReview(loanPin,ordinal,personalReward);if e!=nil{return p,empty,e}
 values:=[]string{before.RewardSource,before.Creator,before.PrincipalVault,before.Liquidity,before.Supply,
 after.RewardSource,after.Creator,after.PrincipalVault,after.Liquidity,after.Supply,
 personalReward,result.CreatorNet,result.PrincipalRepayment,result.LiquidityContribution}
 n:=make([]*big.Int,len(values))
 for j,raw:=range values{n[j],e=creditAmount(raw);if e!=nil{return p,empty,e}}
 if n[0].Cmp(n[10])<0||new(big.Int).Sub(n[0],n[10]).Cmp(n[5])!=0||
 new(big.Int).Add(n[1],n[11]).Cmp(n[6])!=0||new(big.Int).Add(n[2],n[12]).Cmp(n[7])!=0||
 new(big.Int).Add(n[3],n[13]).Cmp(n[8])!=0||n[4].Cmp(n[9])!=0{return p,empty,fmt.Errorf("credit bank delta")}
 for _,start:=range []int{0,5}{
  total:=new(big.Int);for _,v:=range n[start:start+4]{total.Add(total,v)}
  if total.Cmp(n[start+4])>0{return p,empty,fmt.Errorf("balances exceed supply")}
 }
 next:=p;next.Cash=after.PrincipalVault;next.Loans=append([]CreditLoanReview(nil),p.Loans...);next.Loans[idx].State=updated
 if e=next.Validate(capital,chain,genesis,next.Cash);e!=nil{return p,empty,e}
 return next,result,nil
}

// MilestoneReview replays a bounded six-stage commitment for a single
// separately funded award. It neither owns bank funds nor grants matching.
// A portfolio adapter must reserve the full award before creating it.
type MilestoneEvidence struct { Stage uint8; Digest, Reviewer string; At int64 }
type MilestoneReview struct { Released, Remaining string; Completed uint8 }
func ReviewMilestones(owner,cap,backed,expectedPaid string,now int64,events []MilestoneEvidence,reviewers map[string]bool)(MilestoneReview,error){
 var empty MilestoneReview
 if !fundingOwner.MatchString(owner)||now<=0||len(events)>6{return empty,fmt.Errorf("invalid award")}
 n,e:=creditAmount(cap);if e!=nil||n.Sign()==0{return empty,fmt.Errorf("invalid award cap")}
 funded,e:=creditAmount(backed);if e!=nil||funded.Cmp(n)!=0{return empty,fmt.Errorf("award not fully reserved")}
 seen:=map[string]bool{};last:=int64(0);paid:=new(big.Int)
 cumulative:=[6]int64{5,15,30,50,75,100}
 for j,v:=range events{
  if v.Stage!=uint8(j+1)||!revisionPattern.MatchString(v.Digest)||seen[v.Digest]||
  !fundingOwner.MatchString(v.Reviewer)||v.Reviewer==owner||!reviewers[v.Reviewer]||v.At<=last||v.At>now{return empty,fmt.Errorf("invalid milestone evidence")}
  seen[v.Digest]=true;last=v.At
  paid.Quo(new(big.Int).Mul(n,big.NewInt(cumulative[j])),big.NewInt(100))
 }
 if paid.String()!=expectedPaid{return empty,fmt.Errorf("milestone paid mismatch")}
 return MilestoneReview{paid.String(),new(big.Int).Sub(n,paid).String(),uint8(len(events))},nil
}

// Maintenance only reviews future support. Existing entitlements are
// unaffected. Missing evidence is not treated as verified inactivity.
func ReviewMaintenance(now,lastVerified int64,verified bool)(string,error){
 if now<=0||lastVerified<=0||lastVerified>now{return "",fmt.Errorf("invalid maintenance time")}
 if !verified{return "EVIDENCE_REQUIRED",nil}
 age:=now-lastVerified
 switch{case age>=180*Day:return "FUTURE_SUPPORT_REVIEW_180",nil;case age>=90*Day:return "FUTURE_SUPPORT_REVIEW_90",nil;case age>=60*Day:return "WARNING_60",nil;case age>=30*Day:return "CHECKPOINT_30",nil;default:return "CURRENT",nil}
}

// CreditDrawBalances is the actual separately bound principal account,
// borrower account and native supply, before and after the proposed draw.
// Recompute the decision locally before comparing these observations.
type CreditDrawBalances struct { PrincipalVault, Borrower, Supply string }
func VerifyCreditDrawDelta(prior,next CreditPortfolioReview,capital,chain,genesis string,before,after CreditDrawBalances)error{
 if e:=prior.Validate(capital,chain,genesis,before.PrincipalVault);e!=nil{return e}
 if e:=next.Validate(capital,chain,genesis,after.PrincipalVault);e!=nil{return e}
 if len(next.Loans)!=len(prior.Loans)+1{return fmt.Errorf("draw record count")}
 for j,l:=range prior.Loans{if l!=next.Loans[j]{return fmt.Errorf("existing loan changed")}}
 last:=next.Loans[len(prior.Loans)].State
 if last.Outstanding!=last.Principal||last.LastOrdinal!=0||last.Repaid!="0"||last.Liquidity!="0"{return fmt.Errorf("noninitial draw")}
 values:=[]string{before.PrincipalVault,before.Borrower,before.Supply,after.PrincipalVault,after.Borrower,after.Supply,last.Principal}
 v:=make([]*big.Int,len(values))
 for j,x:=range values{n,e:=creditAmount(x);if e!=nil{return e};v[j]=n}
 if new(big.Int).Sub(v[0],v[6]).Cmp(v[3])!=0||new(big.Int).Add(v[1],v[6]).Cmp(v[4])!=0||
 v[2].Cmp(v[5])!=0||new(big.Int).Add(v[0],v[1]).Cmp(v[2])>0||
 new(big.Int).Add(v[3],v[4]).Cmp(v[5])>0{return fmt.Errorf("credit draw bank delta")}
 return nil
}

// MilestoneCommitment is a locally replayed award record. Its identity,
// event history, paid amount and immutable original ceiling must be
// independently authenticated. This check is not an award issuer or ledger.
type MilestoneCommitment struct { ID, Cap, Paid string }
// ReviewMilestoneReserve verifies that all commitments share one pinned,
// prefunded envelope. Unpaid commitments + free reserve equal actual cash;
// paid funds never replenish this nonrevolving award budget.
func ReviewMilestoneReserve(capital,bankCash string,awards []MilestoneCommitment)(string,error){
 if len(awards)>10000{return "",fmt.Errorf("award bound")}
 cap,e:=creditAmount(capital);if e!=nil{return "",e}
 cash,e:=creditAmount(bankCash);if e!=nil{return "",e}
 total,paid:=new(big.Int),new(big.Int)
 seen:=map[string]bool{}
 for _,a:=range awards{
  if !revisionPattern.MatchString(a.ID)||seen[a.ID]{return "",fmt.Errorf("duplicate award")}
  seen[a.ID]=true
  n,e:=creditAmount(a.Cap);if e!=nil||n.Sign()==0{return "",fmt.Errorf("award cap")}
  p,e:=creditAmount(a.Paid);if e!=nil||p.Cmp(n)>0{return "",fmt.Errorf("award paid")}
  total.Add(total,n);paid.Add(paid,p)
 }
 if total.Cmp(cap)>0||new(big.Int).Sub(cap,paid).Cmp(cash)!=0{return "",fmt.Errorf("unbacked award reserve")}
 return new(big.Int).Sub(cap,total).String(),nil
}
