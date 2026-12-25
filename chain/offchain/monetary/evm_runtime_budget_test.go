package monetary

import "testing"

func TestEVMReviewRuntimeBudget(t *testing.T) {
 if err := ReviewEVMRuntimeAdmission(EVMReviewMaxEnvelopeBytes,EVMReviewMaxTxBytes,EVMReviewMaxTxGas,EVMReviewMaxTxGas); err != nil { t.Fatal(err) }
 for _, row := range [][4]uint64{{0,1,1,1},{65537,1,1,1},{1,0,1,1},{1,4097,1,1},{1,1,0,1},{1,1,500001,500001},{1,1,100,99},{1,1,^uint64(0),^uint64(0)}} {
  if ReviewEVMRuntimeAdmission(row[0],row[1],row[2],row[3]) == nil { t.Fatal("admitted",row) }
 }
 var b EVMReviewStoreBudget
 if err:=b.Observe(1,EVMReviewMaxStateBytes-1);err!=nil { t.Fatal(err) }
 if b.Observe(1,0)==nil || b.Observe(1,0)==nil { t.Fatal("byte budget not sticky") }
 b=EVMReviewStoreBudget{}
 for i:=0;i<EVMReviewMaxStateRows;i++ { if err:=b.Observe(1,1);err!=nil { t.Fatal(i,err) } }
 if b.Observe(1,1)==nil { t.Fatal("row overflow") }
 b=EVMReviewStoreBudget{}
 if b.Observe(1,^uint64(0))==nil || b.Rows!=0 || b.Bytes!=0 { t.Fatal("arithmetic overflow") }
}
