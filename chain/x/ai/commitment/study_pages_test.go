package commitment

import (
 "bytes"
 "encoding/json"
 "os"
 "path/filepath"
 "testing"
)

func TestStudyCanonical(t *testing.T){
 for _,raw:=range []string{`{"a":1,"a":1}`,`{"a":1.0}`,`{"a":-0}`,`{"a":1} `,`{"b":1,"a":2}`,`{"a":"\u0041"}`}{
  if _,err:=studyDecode([]byte(raw));err==nil{t.Fatalf("accepted %s",raw)}
 }
 if _,err:=studyDecode([]byte(`{"a":"<>&","b":1}`));err!=nil{t.Fatal(err)}
}

func TestStudyPythonPages(t *testing.T){
 dir:=os.Getenv("INPINITY_STUDY_VECTOR_DIR")
 if dir==""{t.Skip("run Python vector generator for cross-check")}
 raw,err:=os.ReadFile(filepath.Join(dir,"expected.json"));if err!=nil{t.Fatal(err)}
 want,err:=studyDecode(raw);if err!=nil{t.Fatal(err)}
 tail:=studyString(want,"tail_page_sha256")
 root:=filepath.Join(dir,"archive")
 got,err:=VerifyStudyPages(root,tail,3);if err!=nil{t.Fatal(err)}
 a,_:=studyJSON(got.Tip);b,_:=studyJSON(want["tip"])
 if got.Pages!=3||got.Passports!=4||!bytes.Equal(a,b)||!got.ContentIntegrityVerified||got.SemanticReplayVerified||got.ChainAnchorVerified||got.StoredOnChain{t.Fatalf("unexpected result %+v",got)}
 if _,err=VerifyStudyPages(root,tail,2);err==nil{t.Fatal("scan budget bypass")}
 if _,err=VerifyStudyPages(root,"bad",3);err==nil{t.Fatal("invalid pin")}
 // Copy fixture before corrupting, so CI can reuse original Python vector.
 dst:=t.TempDir()
 for _,kind:=range []string{"pages","content"}{
  if err=os.Mkdir(filepath.Join(dst,kind),0700);err!=nil{t.Fatal(err)}
  files,e:=os.ReadDir(filepath.Join(root,kind));if e!=nil{t.Fatal(e)}
  for _,f:=range files{
   raw,e:=os.ReadFile(filepath.Join(root,kind,f.Name()));if e!=nil{t.Fatal(e)}
   if e=os.WriteFile(filepath.Join(dst,kind,f.Name()),raw,0600);e!=nil{t.Fatal(e)}
  }
 }
 path:=filepath.Join(dst,"pages",tail+".json")
 raw,err=os.ReadFile(path);if err!=nil{t.Fatal(err)}
 if err=os.WriteFile(path,append(raw,' '),0600);err!=nil{t.Fatal(err)}
 if _,err=VerifyStudyPages(dst,tail,3);err==nil{t.Fatal("corrupt page accepted")}
 if err=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}
 var p map[string]any
 if err=json.Unmarshal(raw,&p);err!=nil{t.Fatal(err)}
 previous:=p["previous_page_sha256"].(string)
 if err=os.Remove(filepath.Join(dst,"pages",previous+".json"));err!=nil{t.Fatal(err)}
 if _,err=VerifyStudyPages(dst,tail,3);err==nil{t.Fatal("missing predecessor accepted")}
 // Rehashed forged passport: envelope hash alone must not suffice.
 p,err=studyDecode(raw);if err!=nil{t.Fatal(err)}
 p["passports"].([]any)[0].(map[string]any)["change"]="forged"
 changed,err:=studyJSON(p);if err!=nil{t.Fatal(err)}
 forged:=studyHash(StudyPage,changed)
 if err=os.WriteFile(filepath.Join(root,"pages",forged+".json"),changed,0600);err!=nil{t.Fatal(err)}
 defer os.Remove(filepath.Join(root,"pages",forged+".json"))
 if _,err=VerifyStudyPages(root,forged,3);err==nil{t.Fatal("rehashed forged passport accepted")}
}
