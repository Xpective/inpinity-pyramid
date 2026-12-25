package monetary

import (
 "fmt"
 "math/big"
 "sort"
)

// A separately observed module's native obligations at one trusted state.
// Empty claims are allowed only as an explicit observation. The caller
// authenticates the checkpoint, source identity and completeness.
type NativeCustodySource struct {
 Identity NativeCheckpointIdentity
 Module string
 Claims []NativeCustodyClaim
}

// ComposeNativeCustodyReview joins selected sources without making a new
// ledger or counting the same shared custody balance twice. Required is
// an independently selected module roster, not a production allowlist.
func ComposeNativeCustodyReview(bank EVMNativeSnapshot, expected NativeCheckpointIdentity, required []string, sources []NativeCustodySource)([]NativeCustodyClaim,error){
 if expected.ChainID==""||len(expected.ChainID)>128||expected.StateHeight<1||!validCheckpointHash(expected.GenesisHash)||!validCheckpointHash(expected.AppHash)||len(required)==0||len(required)>128||len(sources)!=len(required){return nil,fmt.Errorf("custody source scope")}
 roster:=map[string]bool{}
 for _,m:=range required{if !custodyClaimID.MatchString(m)||roster[m]{return nil,fmt.Errorf("custody roster identity")};roster[m]=true}
 claims:=make([]NativeCustodyClaim,0)
 for _,s:=range sources{
  if !roster[s.Module]||s.Identity!=expected||len(s.Claims)>100000-len(claims){return nil,fmt.Errorf("custody source identity or bound")}
  delete(roster,s.Module)
  for _,c:=range s.Claims{if c.Module!=s.Module{return nil,fmt.Errorf("custody claim source mismatch")};claims=append(claims,c)}
 }
 if err:=ReviewNativeCustodyCoverage(bank,claims);err!=nil{return nil,err}
 sort.Slice(claims,func(i,j int)bool{return claims[i].ID<claims[j].ID})
 return claims,nil
}

// NativeCustodyReviewIndex is a private in-memory diagnostic, initialized
// from a complete inventory and fixed claims. It cannot authenticate an
// observation or discover omitted writes. It is not safe for concurrent
// use. Explicit claim and supply transitions are reviewed separately; no
// consensus write or production authority is supported.
type NativeCustodyReviewIndex struct {
 supply string
 balances map[string]*big.Int
 owed map[string]*big.Int
 claims map[string]NativeCustodyClaim
}

func NewNativeCustodyReviewIndex(bank EVMNativeSnapshot,claims []NativeCustodyClaim)(*NativeCustodyReviewIndex,error){
 if e:=ReviewNativeCustodyCoverage(bank,claims);e!=nil{return nil,e}
 _,balances,e:=evmNativeInventory(bank);if e!=nil{return nil,e}
 x:=&NativeCustodyReviewIndex{bank.Supply,balances,map[string]*big.Int{},map[string]NativeCustodyClaim{}}
 for _,c:=range claims{
  n,_:=evmNativeInt(c.Units)
  if x.owed[c.Custody]==nil{x.owed[c.Custody]=new(big.Int)}
  x.owed[c.Custody].Add(x.owed[c.Custody],n);x.claims[c.ID]=c
 }
 return x,nil
}

// ApplyTransfers checks exact expected ordered movements and the reported
// final balances of EVERY touched address (explicit "0" for zero).
// Staged changes are published only after all checks pass. Complexity is
// proportional to the bounded batch, not the complete inventory.
func(x *NativeCustodyReviewIndex) ApplyTransfers(supply string,expected []EVMNativeTransfer,observed map[string]string)error{
 if x==nil||x.balances==nil||supply!=x.supply||len(expected)==0||len(expected)>4096||len(observed)>8192{return fmt.Errorf("incremental custody scope")}
 staged:=map[string]*big.Int{}
 get:=func(a string)*big.Int{
  if n:=staged[a];n!=nil{return n}
  n:=new(big.Int);if old:=x.balances[a];old!=nil{n.Set(old)}
  staged[a]=n;return n
 }
 for _,v:=range expected{
  if !evmNativeAddress.MatchString(v.From)||!evmNativeAddress.MatchString(v.To)||v.From==v.To{return fmt.Errorf("incremental transfer identity")}
  n,e:=evmNativeInt(v.Amount);if e!=nil||n.Sign()==0{return fmt.Errorf("incremental transfer amount")}
  a,b:=get(v.From),get(v.To)
  if a.Cmp(n)<0{return fmt.Errorf("incremental debit exceeds balance")}
  a.Sub(a,n);b.Add(b,n)
  if b.BitLen()>256{return fmt.Errorf("incremental balance overflow")}
  // Fixed obligations may not be temporarily underfunded even if a
  // later movement in the same declared batch would restore coverage.
  if owed:=x.owed[v.From];owed!=nil&&a.Cmp(owed)<0{return fmt.Errorf("incremental custody underfunded")}
 }
 if len(staged)!=len(observed){return fmt.Errorf("incremental touched inventory mismatch")}
 for a,n:=range staged{
  raw,ok:=observed[a];if !ok{return fmt.Errorf("missing incremental balance")}
  actual,e:=evmNativeInt(raw);if e!=nil||actual.Cmp(n)!=0{return fmt.Errorf("incremental balance mismatch")}
 }
 count:=len(x.balances)
 for a,n:=range staged{_,had:=x.balances[a];if n.Sign()==0&&had{count--};if n.Sign()>0&&!had{count++}}
 if count>100000{return fmt.Errorf("incremental inventory bound")}
 for a,n:=range staged{if n.Sign()==0{delete(x.balances,a)}else{x.balances[a]=n}}
 return nil
}

// Reconcile independently checks the entire supplied inventory and claims.
// This remains mandatory at selected checkpoints: the incremental check
// alone cannot detect changes omitted by the observer.
func(x *NativeCustodyReviewIndex) Reconcile(bank EVMNativeSnapshot,claims []NativeCustodyClaim)error{
 if x==nil||x.balances==nil||bank.Supply!=x.supply{return fmt.Errorf("incremental reconciliation scope")}
 if e:=ReviewNativeCustodyCoverage(bank,claims);e!=nil{return e}
 if len(bank.Balances)!=len(x.balances)||len(claims)!=len(x.claims){return fmt.Errorf("incremental reconciliation inventory")}
 for a,n:=range x.balances{if bank.Balances[a]!=n.String(){return fmt.Errorf("incremental reconciliation balance")}}
 for _,c:=range claims{if prior,ok:=x.claims[c.ID];!ok||prior!=c{return fmt.Errorf("incremental reconciliation claim")}}
 return nil
}
