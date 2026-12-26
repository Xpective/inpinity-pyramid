package replay

import (
 "bytes"
 "errors"
 "strings"
)

// OwnerHistoryScope is independent of the current policy hash so that a
// policy change cannot reopen old identities. A custody-address migration
// needs a separate proven continuity mapping. No grant or payout authority.
type OwnerHistoryScope struct {
 Chain string
 Genesis Hash
 Custody []byte
}

func ownerHistoryScope(s OwnerHistoryScope) bool {
 return len(s.Chain)>0&&len(s.Chain)<=128&&s.Genesis!=(Hash{})&&(len(s.Custody)==20||len(s.Custody)==32)&&!bytes.Equal(s.Custody,make([]byte,len(s.Custody)))
}

// The caller authenticates the closed owner row and its canonical digest.
// This records only identity and evidence digest, not recoverable row data.
func OwnerClosedRecord(s OwnerHistoryScope,claimID string,evidence Hash)(Record,error){
 if !ownerHistoryScope(s)||len(claimID)>256||!strings.HasPrefix(claimID,"liquidity/")||claimID=="liquidity/"||evidence==(Hash{}){return Record{},errors.New("owner closure scope")}
 return Record{Kind:"hybrid-owner-close",ID:digest(9,[]byte(s.Chain),s.Genesis[:],s.Custody,[]byte(claimID)),Evidence:evidence},nil
}

// Operations are already stable signed-intent digests. Scope them to the
// same chain and custody without making the identity depend on new evidence.
func OwnerOperationRecord(s OwnerHistoryScope,operation Hash)(Record,error){
 if !ownerHistoryScope(s)||operation==(Hash{}){return Record{},errors.New("owner operation scope")}
 return Record{Kind:"hybrid-owner-operation",ID:digest(10,[]byte(s.Chain),s.Genesis[:],s.Custody,operation[:]),Evidence:operation},nil
}

// A pruned owner book may only reuse a claim ID or operation after proving
// absence in the independently authenticated permanent history root.
// This checks both identities, but does NOT authorize pruning or admission.
func VerifyOwnerHistoryAbsence(root Hash,scope OwnerHistoryScope,claimID string,operation Hash,claimProof,operationProof Proof)error{
 c,err:=OwnerClosedRecord(scope,claimID,operation);if err!=nil{return err}
 o,err:=OwnerOperationRecord(scope,operation);if err!=nil{return err}
 for _,item:=range []struct{record Record;proof Proof}{{c,claimProof},{o,operationProof}}{
  k,err:=key(item.record);if err!=nil{return err}
  if ascend(k,empty[256],item.proof)!=root{return errors.New("owner history occupied or wrong root")}
 }
 return nil
}
