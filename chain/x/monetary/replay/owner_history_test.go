package replay

import (
 "crypto/sha256"
 "fmt"
 "os"
 "testing"
)

func TestOwnerHistoryArchiveBoundaries(t *testing.T){
 h:=func(s string)Hash{return sha256.Sum256([]byte(s))}
 scope:=OwnerHistoryScope{Chain:"owner-history-review",Genesis:h("genesis"),Custody:make([]byte,20)};scope.Custody[0]=1
 const closed=4096
 records:=make([]Record,0,3*closed+2)
 for i:=0;i<closed;i++{
  id:=fmt.Sprintf("liquidity/%d",i)
  r,e:=OwnerClosedRecord(scope,id,h("row/"+id));if e!=nil{t.Fatal(e)};records=append(records,r)
  for j:=0;j<2;j++{o,e:=OwnerOperationRecord(scope,h(fmt.Sprintf("operation/%d/%d",i,j)));if e!=nil{t.Fatal(e)};records=append(records,o)}
 }
 old,e:=BuildCompactArchive(records);if e!=nil{t.Fatal(e)}
 dir:=t.TempDir();if e=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 pin,e:=SavePagedArchive(dir,old,Hash{},nil);if e!=nil{t.Fatal(e)}
 recovered,manifest,e:=OpenPagedArchive(dir,pin,old.Root(),uint64(len(records)));if e!=nil{t.Fatal(e)}
 check:=func(id string,op Hash,want bool){
  t.Helper();r,e:=OwnerClosedRecord(scope,id,op);if e!=nil{t.Fatal(e)};o,e:=OwnerOperationRecord(scope,op);if e!=nil{t.Fatal(e)}
  cp,e:=recovered.Prove(r);if e!=nil{t.Fatal(e)};opProof,e:=recovered.Prove(o);if e!=nil{t.Fatal(e)}
  if (VerifyOwnerHistoryAbsence(recovered.Root(),scope,id,op,cp,opProof)==nil)!=want{t.Fatal("absence",id,want)}
 }
 fresh:=h("new operation")
 check("liquidity/new",fresh,true)
 check("liquidity/0",fresh,false)
 check("liquidity/new",h("operation/0/0"),false)
 r,e:=OwnerClosedRecord(scope,"liquidity/new",h("new row"));if e!=nil{t.Fatal(e)}
 o,e:=OwnerOperationRecord(scope,fresh);if e!=nil{t.Fatal(e)}
 records=append(records,r,o)
 next,e:=BuildCompactArchive(records);if e!=nil{t.Fatal(e)}
 nextManifest,e:=next.Manifest(pin);if e!=nil{t.Fatal(e)}
 if e=ReviewArchiveExtension(recovered,next,pin,nextManifest);e!=nil{t.Fatal(e)}
 newPin,e:=SavePagedArchive(dir,next,pin,nil);if e!=nil{t.Fatal(e)}
 recovered,_,e=OpenPagedArchive(dir,newPin,next.Root(),uint64(len(records)));if e!=nil{t.Fatal(e)}
 check("liquidity/new",fresh,false)
 check("liquidity/0",h("later"),false)
 check("liquidity/another",h("later"),true)
 if _,_,e=OpenPagedArchive(dir,pin,next.Root(),uint64(len(records)));e==nil{t.Fatal("stale archive accepted")}
 changed:=append([]Record(nil),records...);changed[0].Evidence=h("rewritten")
 corrupt,e:=BuildCompactArchive(changed);if e!=nil{t.Fatal(e)};cm,e:=corrupt.Manifest(pin);if e!=nil{t.Fatal(e)}
 if e=ReviewArchiveExtension(old,corrupt,pin,cm);e==nil{t.Fatal("rewritten closure evidence")}
 if validGrant(Grant{Module:"liquidity",Kind:r.Kind})||validGrant(Grant{Module:"liquidity",Kind:o.Kind}){t.Fatal("unexpected grant")}
 t.Logf("old=%d identities, pages=%d; new=%d identities, pages=%d",manifest.Count,len(manifest.Pages),len(records),next.PageCount())
}
