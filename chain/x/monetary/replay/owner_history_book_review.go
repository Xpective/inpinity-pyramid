package replay

import(
 "bytes"
 "crypto/sha256"
 "sort"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// ExportHybridOwnerHistory validates the retained book against its
// separately supplied policy, budget and actual balance. Open rows are
// NEVER exported as closed. No row or operation is removed here. Caller
// must authenticate the owning state and retain canonical full row data.
func ExportHybridOwnerHistory(scope OwnerHistoryScope,book monetary.HybridOwnerBook,policyPin string,policy monetary.LiquidityBudgetPolicy,budget monetary.LiquidityBudgetState,actualBalance string)([]Record,error){
 if !ownerHistoryScope(scope)||hex.EncodeToString(scope.Custody)!=book.Custody{return nil,fmt.Errorf("owner history custody mismatch")}
 if _,err:=monetary.ReviewHybridOwnerBook(book,policyPin,book.Custody,policy,budget,actualBalance);err!=nil{return nil,err}
 records:=make([]Record,0,len(book.Rows)+len(book.Operations))
 for _,row:=range book.Rows{
  if row.Status=="open"{continue}
  raw,err:=json.Marshal(row);if err!=nil{return nil,err}
  record,err:=OwnerClosedRecord(scope,row.Original.ID,sha256.Sum256(raw));if err!=nil{return nil,err}
  records=append(records,record)
 }
 for _,op:=range book.Operations{
  id,err:=parseSourceHash(op);if err!=nil{return nil,err}
  record,err:=OwnerOperationRecord(scope,id);if err!=nil{return nil,err}
  records=append(records,record)
 }
 return records,nil
}


// ExportHybridOwnerPayloads retains complete canonical closed rows and
// the matching identity records. Open rows stay in the active book.
func ExportHybridOwnerPayloads(scope OwnerHistoryScope,book monetary.HybridOwnerBook,policyPin string,policy monetary.LiquidityBudgetPolicy,budget monetary.LiquidityBudgetState,actualBalance string)([]Record,[]OwnerPayload,error){
 records,err:=ExportHybridOwnerHistory(scope,book,policyPin,policy,budget,actualBalance);if err!=nil{return nil,nil,err}
 rows:=[]OwnerPayload{}
 for _,row:=range book.Rows{
  if row.Status=="open"{continue}
  raw,err:=json.Marshal(row);if err!=nil{return nil,nil,err}
  rows=append(rows,OwnerPayload{ClaimID:row.Original.ID,Row:raw})
 }
 return records,rows,nil
}

// RestoreClosedHybridOwnerHistory reconstructs ONLY historical closed rows
// and operation tombstones. It is not a full owning book recovery when
// open rows exist. Reuse the original accounting verifier; no pruning,
// balance change or admission authority is introduced.
func RestoreClosedHybridOwnerHistory(scope OwnerHistoryScope,archive *CompactArchive,root Hash,rows []OwnerPayload,policyPin string,policy monetary.LiquidityBudgetPolicy,budget monetary.LiquidityBudgetState,actualBalance string)(monetary.HybridOwnerBook,error){
 var empty monetary.HybridOwnerBook
 if err:=VerifyOwnerPayloads(scope,archive,root,rows);err!=nil{return empty,err}
 out:=monetary.NewHybridOwnerBook(policyPin,hex.EncodeToString(scope.Custody))
 for _,payload:=range rows{
  var row monetary.HybridOwnerRow
  if err:=json.Unmarshal(payload.Row,&row);err!=nil{return empty,err}
  raw,err:=json.Marshal(row)
  if err!=nil||!bytes.Equal(raw,payload.Row)||row.Original.ID!=payload.ClaimID||row.Status=="open"{return empty,fmt.Errorf("closed owner row payload")}
  out.Rows=append(out.Rows,row)
 }
 for _,leaf:=range archive.leaves{
  if leaf.record.Kind=="hybrid-owner-operation"{
   if len(out.Operations)>=monetary.HybridOwnerOperationLimit{return empty,fmt.Errorf("owner operation recovery bound")}
   out.Operations=append(out.Operations,hex.EncodeToString(leaf.record.Evidence[:]))
  }
 }
 sort.Strings(out.Operations)
 claims,err:=monetary.ReviewHybridOwnerBook(out,policyPin,out.Custody,policy,budget,actualBalance)
 if err!=nil{return empty,err}
 if len(claims)!=0{return empty,fmt.Errorf("historical recovery contains active claim")}
 return out,nil
}
