package replay

import "testing"

func TestEVMReceiptKindCompatibility(t *testing.T){
 for i,kind:=range []string{"burn","creator-funding","claim-keeper-close","claim-journal-close","evm-receipt"}{
  r:=rec(1);r.Kind=kind
  raw,err:=recordBytes(r);if err!=nil||len(raw)!=65||int(raw[0])!=i{t.Fatal("kind index",kind,err)}
  got,err:=decodeRecord(raw);if err!=nil||got!=r{t.Fatal("kind round trip",kind,err)}
 }
 // EVM receipts may be staged in the dedicated test fixture; they are
 // deliberately absent from the existing economic capability grants.
 if validGrant(Grant{Module:"monetary",Kind:"evm-receipt"}){t.Fatal("unexpected monetary authority")}
 r:=rec(1);r.Kind="evm-receipt"
 old:=rec(1)
 a:=New();if err:=a.Add(old);err!=nil{t.Fatal(err)}
 if err:=a.Add(r);err!=nil{t.Fatal("namespace collision",err)}
 archive,err:=BuildCompactArchive([]Record{old,r});if err!=nil||archive.Root()!=a.Root{t.Fatal("root compatibility",err)}
}
