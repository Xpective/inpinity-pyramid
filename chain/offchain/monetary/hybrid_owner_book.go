package monetary

import(
 "fmt"
 "math/big"
 "sort"
 "strings"
)

// Bounded private owning-store candidate. The host supplies the exact
// policy/custody and authenticated operation pins, and commits this book
// together with the existing budget and actual BankKeeper transfer.
// No payout authority, quote admission or LP withdrawal lock is implied.
const HybridOwnerBookLimit=4096
const HybridOwnerOperationLimit=8192

type HybridOwnerRow struct{
 Original NativeCustodyClaim
 OriginPin,Remaining,Paid,Released,Status string
}
type HybridOwnerBook struct{
 PolicyPin,Custody string
 Rows []HybridOwnerRow
 Operations []string
}

func NewHybridOwnerBook(policyPin,custody string)HybridOwnerBook{
 return HybridOwnerBook{PolicyPin:policyPin,Custody:custody,Rows:[]HybridOwnerRow{},Operations:[]string{}}
}

func reviewHybridBook(book HybridOwnerBook,policyPin,custody string,p LiquidityBudgetPolicy,budget LiquidityBudgetState,actualBalance string)([]NativeCustodyClaim,*big.Int,error){
 fail:=func(s string)([]NativeCustodyClaim,*big.Int,error){return nil,nil,fmt.Errorf("%s",s)}
 v,err:=budget.validate(p);if err!=nil{return nil,nil,err}
 if !validCheckpointHash(policyPin)||book.PolicyPin!=policyPin||book.Custody!=custody||!evmNativeAddress.MatchString(custody)||
  custody==strings.Repeat("0",len(custody))||actualBalance!=budget.Balance||len(book.Rows)>HybridOwnerBookLimit||len(book.Operations)>HybridOwnerOperationLimit{return fail("hybrid owner book scope")}
 used:=map[string]bool{}
 for i,op:=range book.Operations{
  if !validCheckpointHash(op)||i>0&&book.Operations[i-1]>=op{return fail("hybrid owner operation roster")}
  used[op]=true
 }
 claims:=[]NativeCustodyClaim{}
 owed,paid:=new(big.Int),new(big.Int)
 origins:=map[string]bool{}
 for i,row:=range book.Rows{
  c:=row.Original
  n,err:=nativeCustodyClaimAmount(c)
  if err!=nil||c.Module!="liquidity"||c.Custody!=custody||!strings.HasPrefix(c.ID,"liquidity/")||c.ID=="liquidity/"||
   i>0&&book.Rows[i-1].Original.ID>=c.ID||!used[row.OriginPin]||origins[row.OriginPin]{return fail("hybrid owner claim identity")}
  origins[row.OriginPin]=true
  rem,err:=budgetInt(row.Remaining);if err!=nil{return nil,nil,err}
  sent,err:=budgetInt(row.Paid);if err!=nil{return nil,nil,err}
  released,err:=budgetInt(row.Released);if err!=nil{return nil,nil,err}
  if budgetAdd(budgetAdd(rem,sent),released).Cmp(n)!=0{return fail("hybrid owner claim conservation")}
  switch row.Status{
  case "open":
   if rem.Sign()==0||released.Sign()!=0{return fail("open owner claim")}
   c.Units=rem.String();claims=append(claims,c);owed.Add(owed,rem)
  case "paid":
   if rem.Sign()!=0||released.Sign()!=0{return fail("paid owner claim")}
  case "released":
   if rem.Sign()!=0||released.Sign()==0{return fail("released owner claim")}
  default:return fail("owner claim status")
  }
  paid.Add(paid,sent)
 }
 if owed.Cmp(v[2])>0||paid.Cmp(v[1])>0{return fail("owner book bank/budget coverage")}
 return claims,owed,nil
}

// ReviewHybridOwnerBook checks the entire retained book, including closed
// IDs, against the independently selected existing budget and actual
// balance. Empty reports are not inferred from absence of a store.
func ReviewHybridOwnerBook(book HybridOwnerBook,policyPin,custody string,p LiquidityBudgetPolicy,budget LiquidityBudgetState,actualBalance string)([]NativeCustodyClaim,error){
 claims,_,err:=reviewHybridBook(book,policyPin,custody,p,budget,actualBalance)
 return claims,err
}

func reviewHybridReservationCapacity(p LiquidityBudgetPolicy,budget LiquidityBudgetState,owed,n *big.Int)error{
 v,err:=budget.validate(p);if err!=nil{return err}
 limit:=budgetMin(v[2],v[3])
 for _,x:=range []*big.Int{budgetSub(v[4],v[5]),budgetSub(v[6],v[7])}{limit=budgetMin(limit,x)}
 if budget.Ordinal==0||n.Sign()<=0||n.Cmp(v[9])>0||budgetAdd(owed,n).Cmp(limit)>0{return fmt.Errorf("hybrid entitlement overcommits funded budget")}
 return nil
}

// PlanHybridOwnerAction preserves closed identity and operation tombstones.
// The returned book and budget are candidates; the caller must verify the
// exact actual transfer and atomically persist them. No ID can reopen.
// Rollover may temporarily remove spending capacity without erasing claims.
func PlanHybridOwnerAction(book HybridOwnerBook,policyPin,custody string,p LiquidityBudgetPolicy,budget LiquidityBudgetState,actualBalance string,action NativeHybridEntitlementAction)(HybridOwnerBook,LiquidityBudgetState,error){
 fail:=func(s string)(HybridOwnerBook,LiquidityBudgetState,error){return book,budget,fmt.Errorf("%s",s)}
 _,owed,err:=reviewHybridBook(book,policyPin,custody,p,budget,actualBalance);if err!=nil{return book,budget,err}
 if !validCheckpointHash(action.EvidencePin)||len(book.Operations)>=HybridOwnerOperationLimit{return fail("owner operation scope")}
 op:=sort.SearchStrings(book.Operations,action.EvidencePin)
 if op<len(book.Operations)&&book.Operations[op]==action.EvidencePin{return fail("owner operation replay")}
 claim:=action.Claim
 amount,err:=nativeCustodyClaimAmount(claim)
 if err!=nil||claim.Module!="liquidity"||claim.Custody!=custody||!strings.HasPrefix(claim.ID,"liquidity/")||claim.ID=="liquidity/"{return fail("owner action claim")}
 n,err:=budgetInt(action.Units);if err!=nil||n.Sign()==0||n.Cmp(amount)>0{return fail("owner action amount")}
 i:=sort.Search(len(book.Rows),func(i int)bool{return book.Rows[i].Original.ID>=claim.ID})
 exists:=i<len(book.Rows)&&book.Rows[i].Original.ID==claim.ID
 next:=book;next.Rows=append([]HybridOwnerRow{},book.Rows...);next.Operations=append([]string{},book.Operations...)
 nextBudget:=budget
 switch action.Kind{
 case "reserve":
  if exists||len(book.Rows)>=HybridOwnerBookLimit||action.Units!=claim.Units{return fail("owner identity already used or bound")}
  if err=reviewHybridReservationCapacity(p,budget,owed,n);err!=nil{return book,budget,err}
  next.Rows=append(next.Rows,HybridOwnerRow{})
  copy(next.Rows[i+1:],next.Rows[i:])
  next.Rows[i]=HybridOwnerRow{Original:claim,OriginPin:action.EvidencePin,Remaining:claim.Units,Paid:"0",Released:"0",Status:"open"}
 case "release","settle":
  if !exists||next.Rows[i].Status!="open"{return fail("owner claim not open")}
  row:=next.Rows[i];prior:=row.Original;prior.Units=row.Remaining
  if prior!=claim{return fail("owner stale claim")}
  if action.Kind=="release"{
   if action.Units!=row.Remaining{return fail("owner full release required")}
   row.Released=row.Remaining;row.Remaining="0";row.Status="released"
  }else{
   nextBudget,err=budget.Spend(p,budget.Ordinal,action.Units);if err!=nil{return book,budget,err}
   sent,_:=budgetInt(row.Paid);row.Paid=budgetAdd(sent,n).String()
   row.Remaining=budgetSub(amount,n).String()
   if row.Remaining=="0"{row.Status="paid"}
  }
  next.Rows[i]=row
 default:return fail("owner action kind")
 }
 next.Operations=append(next.Operations,"");copy(next.Operations[op+1:],next.Operations[op:]);next.Operations[op]=action.EvidencePin
 if _,_,err=reviewHybridBook(next,policyPin,custody,p,nextBudget,nextBudget.Balance);err!=nil{return book,budget,err}
 return next,nextBudget,nil
}
