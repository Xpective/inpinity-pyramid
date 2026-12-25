package monetary

import(
 "fmt"
 "math/big"
)

// NativeSupplyCounters are independently observed cumulative monetary
// counters at a committed checkpoint. Never infer them from journal rows.
type NativeSupplyCounters struct{ Gross,RegularBurned,ExternalBurned string }

// ReviewNativeSupplyJournalTotals checks gross issuance and combined
// regular/external burn deltas separately, not merely their net effect.
// The caller authenticates the counters and must ALSO replay the journal
// against the full independent bank and claim checkpoints. This does not
// prove which individual burn was a scheduled burn or a passport event.
func ReviewNativeSupplyJournalTotals(j NativeInvariantJournal,before,after NativeSupplyCounters,finalSupply string)error{
 if len(j.Entries)>NativeInvariantJournalLimit{return fmt.Errorf("supply journal count")}
 decode:=func(c NativeSupplyCounters,supply string)([3]*big.Int,error){
  var out [3]*big.Int
  for i,s:=range []string{c.Gross,c.RegularBurned,c.ExternalBurned}{n,e:=evmNativeInt(s);if e!=nil{return out,e};out[i]=n}
  net:=new(big.Int).Sub(out[0],new(big.Int).Add(out[1],out[2]))
  if net.Sign()<0||net.String()!=supply{return out,fmt.Errorf("monetary counter supply mismatch")}
  return out,nil
 }
 a,err:=decode(before,j.Initial.State.Bank.Supply);if err!=nil{return err}
 b,err:=decode(after,finalSupply);if err!=nil{return err}
 delta:=[3]*big.Int{}
 for i:=range delta{delta[i]=new(big.Int).Sub(b[i],a[i]);if delta[i].Sign()<0{return fmt.Errorf("monetary counters regressed")}}
 minted,burned:=new(big.Int),new(big.Int)
 seen:=map[string]bool{}
 for _,entry:=range j.Entries{
  if _,err:=NativeInvariantEntryPin(entry);err!=nil{return err}
  c:=entry.SupplyChange
  if c==nil{continue}
  if seen[c.SourcePin]{return fmt.Errorf("duplicate supply evidence")};seen[c.SourcePin]=true
  n,_:=evmNativeInt(c.Units)
  if c.Kind=="mint"{minted.Add(minted,n)}else{burned.Add(burned,n)}
 }
 if minted.Cmp(delta[0])!=0||burned.Cmp(new(big.Int).Add(delta[1],delta[2]))!=0{return fmt.Errorf("monetary gross issuance or burn delta mismatch")}
 return nil
}
