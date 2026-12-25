package keeper

import(
 "encoding/hex"
 "fmt"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// VerifyNativeSupplyJournalSettlement ties one bounded diagnostic journal
// to the existing monetary membership verifiers at two adjacent committed
// roots. The caller authenticates both roots, complete bank/claim snapshots,
// source pins and active claim cycles. No consensus hook or mint authority.
// Both monetary proof versions are selected by the caller, not the archive.
func VerifyNativeSupplyJournalSettlement(c Config,j monetary.NativeInvariantJournal,end monetary.NativeCheckpointReview,startPin,head,endPin string,startVersion,endVersion uint64,startProof,endProof MonetaryStateProof,seed map[string]string)error{
 a,b:=j.Initial.BankIdentity,end.BankIdentity
 if a.ChainID!=c.ChainID||b.ChainID!=a.ChainID||a.GenesisHash!=b.GenesisHash||b.StateHeight<2||a.StateHeight!=b.StateHeight-1||a.AppHash==b.AppHash{
  return fmt.Errorf("supply journal checkpoint continuity")
 }
 if err:=monetary.VerifyNativeCheckpoint(end,b,endPin);err!=nil{return err}
 index,_,err:=monetary.ReplayNativeInvariantJournalWithCycles(j,a,startPin,head,seed);if err!=nil{return err}
 if err=index.Reconcile(end.State.Bank,end.State.Claims);err!=nil{return err}
 ar,err:=hex.DecodeString(a.AppHash);if err!=nil{return err}
 br,err:=hex.DecodeString(b.AppHash);if err!=nil{return err}
 start,err:=VerifyNativeMonetaryMembershipsVersion(ar,c,a.StateHeight,startVersion,startProof);if err!=nil{return err}
 finish,err:=VerifyNativeMonetaryMembershipsVersion(br,c,b.StateHeight,endVersion,endProof);if err!=nil{return err}
 if start.Ordinal==^uint64(0)||finish.Ordinal!=start.Ordinal+1||start.ActualSupply.String()!=j.Initial.State.Bank.Supply||finish.ActualSupply.String()!=end.State.Bank.Supply{
  return fmt.Errorf("supply journal monetary identity")
 }
 counters:=func(s BlockSettlement)monetary.NativeSupplyCounters{return monetary.NativeSupplyCounters{Gross:s.Gross.String(),RegularBurned:s.RegularBurned.String(),ExternalBurned:s.ExternalBurned.String()}}
 return monetary.ReviewNativeSupplyJournalTotals(j,counters(start),counters(finish),end.State.Bank.Supply)
}
