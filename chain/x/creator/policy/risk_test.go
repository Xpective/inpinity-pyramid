package policy

import (
 "fmt"
 "testing"
 "math"
)

func TestRiskBoundaries(t *testing.T) {
 now:=int64(100000)
 for _,n:=range []int{1,2,3,4,5,9,10} {
  var rows []Opening
  for i:=0;i<n;i++ {rows=append(rows,Opening{fmt.Sprint(i),"group",now-1})}
  rows=append(rows,Opening{"expired","group",now-Day},Opening{"other","other",now-1})
  r,err:=Risk("group",now,rows,nil)
  want:=0
  if n>=10 {want=365} else if n>=5 {want=180} else if n>=3 {want=30}
  if err!=nil||r.Openings!=n||r.CandidateDays!=want||(n==2&&r.Review!="warning"){t.Fatalf("%d: %+v %v",n,r,err)}
 }
}
func TestRiskMarketDedupAndOverflow(t *testing.T) {
 rows:=[]Opening{{"a","g",1},{"b","g",1},{"c","g",1}}
 prices:=[]MarketObservation{{"a","g",1,3601,math.MaxUint64,math.MaxUint64/10,true},
 {"b","g",1,3600,100,10,true},{"c","g",1,3600,100,10,false}}
 r,err:=Risk("g",4000,rows,append(prices,prices[0]))
 if err!=nil||r.Flagged!=2||r.PermanentReview {t.Fatalf("%+v %v",r,err)}
 prices[2].Comparable=true
 r,err=Risk("g",4000,rows,prices)
 if err!=nil||!r.PermanentReview {t.Fatalf("%+v %v",r,err)}
 if _,err=Risk("g",4000,append(rows,rows[0]),nil);err==nil{t.Fatal("duplicate accepted")}
}
