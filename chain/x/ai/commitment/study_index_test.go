package commitment

import (
 "bytes"
 "os"
 "path/filepath"
 "testing"
)

func TestStudyIndexPython(t *testing.T){
 dir:=os.Getenv("INPINITY_STUDY_VECTOR_DIR");if dir==""{t.Skip("Python vector required")}
 meta,err:=os.ReadFile(filepath.Join(dir,"index_expected.json"));if err!=nil{t.Fatal(err)}
 want,err:=studyDecode(meta);if err!=nil{t.Fatal(err)}
 raw,err:=os.ReadFile(filepath.Join(dir,"index_proof.json"));if err!=nil{t.Fatal(err)}
 pin:=studyString(want,"index_sha256")
 result,err:=VerifyStudyIndexProof(bytes.NewReader(raw),pin,"400");if err!=nil{t.Fatal(err)}
 a,_:=studyJSON(result);b,_:=studyJSON(want);if !bytes.Equal(a,b){t.Fatalf("Go/Python result differs: %s vs %s",a,b)}
 for _,window:=range []string{"300","500","0400"}{
  if _,err=VerifyStudyIndexProof(bytes.NewReader(raw),pin,window);err==nil{t.Fatal("wrong window")}
 }
 if _,err=VerifyStudyIndexProof(bytes.NewReader(raw),"bad","400");err==nil{t.Fatal("wrong pin")}
 obj,err:=studyDecode(raw);if err!=nil{t.Fatal(err)}
 obj["proof"].(map[string]any)["record"].([]any)[3]=string(bytes.Repeat([]byte{'0'},64))
 forged,err:=studyJSON(obj);if err!=nil{t.Fatal(err)}
 if _,err=VerifyStudyIndexProof(bytes.NewReader(forged),pin,"400");err==nil{t.Fatal("forged record")}
}
