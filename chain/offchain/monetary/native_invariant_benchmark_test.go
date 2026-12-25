package monetary

import(
 "fmt"
 "strconv"
 "testing"
)

// Synthetic off-chain CPU/allocation comparison. No SDK gas or validator
// throughput claim. Both methods check identical two-account transfers;
// initialization and the final full reconciliation are outside timing.
func BenchmarkNativeInvariantReview(b *testing.B){
 for _,size:=range []int{1000,10000,100000}{
  before:=EVMNativeSnapshot{strconv.Itoa(size*100),make(map[string]string,size)}
  for i:=1;i<=size;i++{before.Balances[fmt.Sprintf("%040x",i)]="100"}
  a,c:=fmt.Sprintf("%040x",1),fmt.Sprintf("%040x",2)
  after:=EVMNativeSnapshot{before.Supply,make(map[string]string,size)}
  for k,v:=range before.Balances{after.Balances[k]=v};after.Balances[a]="99";after.Balances[c]="101"
  transfers:=[2][]EVMNativeTransfer{{{a,c,"1"}},{{c,a,"1"}}}
  observed:=[2]map[string]string{{a:"99",c:"101"},{a:"100",c:"100"}}
  states:=[2]EVMNativeSnapshot{before,after}
  claims:=[]NativeCustodyClaim{{"citizen/1","citizen",fmt.Sprintf("%040x",3),a,"100"}}
  b.Run(fmt.Sprintf("%d/full",size),func(b *testing.B){
   b.ReportAllocs();b.ResetTimer()
   for i:=0;i<b.N;i++{
    d:=i%2
    if e:=ReviewEVMNativeConservation(states[d],states[1-d],transfers[d]);e!=nil{b.Fatal(e)}
    if e:=ReviewNativeCustodyCoverage(states[1-d],claims);e!=nil{b.Fatal(e)}
   }
  })
  b.Run(fmt.Sprintf("%d/incremental",size),func(b *testing.B){
   x,e:=NewNativeCustodyReviewIndex(before,claims);if e!=nil{b.Fatal(e)}
   b.ReportAllocs();b.ResetTimer()
   for i:=0;i<b.N;i++{d:=i%2;if e=x.ApplyTransfers(before.Supply,transfers[d],observed[d]);e!=nil{b.Fatal(e)}}
   b.StopTimer()
   if e=x.Reconcile(states[b.N%2],claims);e!=nil{b.Fatal(e)}
  })
 }
}
