package commitment

import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "regexp"
 "strconv"
)

const StudySchema = "inpinity.knowledge-continuity.study.v1"
const StudyContent = "inpinity.knowledge-continuity.content.v1"
const StudyPage = "inpinity.knowledge-continuity.page.v1"

var studyID = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$")
var studyInteger = regexp.MustCompile("^(0|-?[1-9][0-9]*)$")

func studyHash(domain string, raw []byte) string {
 h:=sha256.New()
 h.Write([]byte(domain+"\x00"))
 h.Write(raw)
 return fmt.Sprintf("%x",h.Sum(nil))
}

func studyJSON(v any)([]byte,error){
 var b bytes.Buffer
 e:=json.NewEncoder(&b)
 e.SetEscapeHTML(false)
 if err:=e.Encode(v);err!=nil{return nil,err}
 return bytes.TrimSuffix(b.Bytes(),[]byte{10}),nil
}

// The current study adapter emits ASCII strings and integer JSON numbers.
// Reject other profiles rather than silently reinterpret Python JSON.
func studyValue(v any,depth int)bool{
 if depth>64{return false}
 switch x:=v.(type){
 case nil,bool:return true
 case string:
  for _,r:=range x{if r<32||r>126{return false}}
  return true
 case json.Number:return len(x.String())<=24&&studyInteger.MatchString(x.String())
 case []any:
  for _,y:=range x{if !studyValue(y,depth+1){return false}}
  return true
 case map[string]any:
  for k,y:=range x{if !studyValue(k,depth+1)||!studyValue(y,depth+1){return false}}
  return true
 }
 return false
}

func studyDecode(raw []byte)(map[string]any,error){
 var obj map[string]any
 d:=json.NewDecoder(bytes.NewReader(raw));d.UseNumber()
 if err:=d.Decode(&obj);err!=nil{return nil,err}
 if obj==nil||!studyValue(obj,0){return nil,fmt.Errorf("unsupported study encoding")}
 canonical,err:=studyJSON(obj)
 if err!=nil||!bytes.Equal(canonical,raw){return nil,fmt.Errorf("noncanonical study bytes")}
 return obj,nil
}

func studyRead(root,kind,pin string,limit int64)(map[string]any,error){
 if _,ok:=digest(pin);!ok{return nil,fmt.Errorf("object pin")}
 dir:=filepath.Join(root,kind)
 for _,p:=range []string{root,dir}{
  info,err:=os.Lstat(p);if err!=nil{return nil,err}
  if !info.IsDir()||info.Mode()&os.ModeSymlink!=0{return nil,fmt.Errorf("archive directory")}
 }
 path:=filepath.Join(dir,pin+".json")
 info,err:=os.Lstat(path);if err!=nil{return nil,err}
 if !info.Mode().IsRegular()||info.Size()<1||info.Size()>limit{return nil,fmt.Errorf("object file or size")}
 f,err:=os.Open(path);if err!=nil{return nil,err};defer f.Close()
 raw,err:=io.ReadAll(io.LimitReader(f,limit+1))
 if err!=nil{return nil,err}
 domain:=StudyPage;if kind=="content"{domain=StudyContent}
 if int64(len(raw))>limit||studyHash(domain,raw)!=pin{return nil,fmt.Errorf("object hash or size")}
 return studyDecode(raw)
}

func studyString(m map[string]any,k string)string{s,_:=m[k].(string);return s}
func studyHeight(s string)(uint64,error){
 n,err:=strconv.ParseUint(s,10,64)
 if err!=nil||n==0||n%100!=0||strconv.FormatUint(n,10)!=s{return 0,fmt.Errorf("invalid study window")}
 return n,nil
}

func verifyStudyPassport(p,previous map[string]any)error{
 chain,root,h:=studyString(p,"chain_id"),studyString(p,"genesis_root"),studyString(p,"content_sha256")
 if !studyID.MatchString(chain){return fmt.Errorf("chain identity")}
 if _,ok:=digest(root);!ok{return fmt.Errorf("genesis root")}
 if _,ok:=digest(h);!ok{return fmt.Errorf("content pin")}
 n,err:=studyHeight(studyString(p,"window_end"));if err!=nil{return err}
 var before uint64
 pred,change:="","initial"
 if previous!=nil{
  before,err=studyHeight(studyString(previous,"window_end"));if err!=nil{return err}
  if chain!=studyString(previous,"chain_id")||root!=studyString(previous,"genesis_root"){return fmt.Errorf("chain lineage")}
  pred=studyString(previous,"passport_sha256")
  if _,ok:=digest(pred);!ok{return fmt.Errorf("previous passport pin")}
  change="changed";if h==studyString(previous,"content_sha256"){change="unchanged"}
 }
 if n<=before{return fmt.Errorf("window replay")}
 u:=func(x uint64)string{return strconv.FormatUint(x,10)}
 body:=map[string]any{
  "schema":StudySchema,"chain_id":chain,"genesis_root":root,"window_start":u(n-99),
  "window_end":u(n),"missing_windows_before":u((n-before)/100-1),
  "previous_sha256":pred,"content_sha256":h,"change":change,"status":"offline-study-only",
  "chain_anchor_verified":false,"stored_on_chain":false,"active_knowledge":false,"learning_mutated":false,
 }
 raw,err:=studyJSON(body);if err!=nil{return err}
 body["passport_sha256"]=studyHash(StudySchema,raw)
 want,err:=studyJSON(body);if err!=nil{return err}
 got,err:=studyJSON(p);if err!=nil||!bytes.Equal(want,got){return fmt.Errorf("passport lineage mismatch")}
 return nil
}

// StudyHistoryResult attests envelope integrity relative to an external
// page pin only. It deliberately does not claim semantic replay or truth.
type StudyHistoryResult struct {
 TailPageSHA256 string `json:"tail_page_sha256"`
 Pages uint64 `json:"pages"`
 Passports uint64 `json:"passports"`
 Tip map[string]any `json:"tip"`
 ContentIntegrityVerified bool `json:"content_integrity_verified"`
 SemanticReplayVerified bool `json:"semantic_replay_verified"`
 ChainAnchorVerified bool `json:"chain_anchor_verified"`
 StoredOnChain bool `json:"stored_on_chain"`
}

// VerifyStudyPages checks the existing Python page chain in bounded
// memory. It never executes archived code or calls the network.
func VerifyStudyPages(root,tail string,scanLimit uint64)(StudyHistoryResult,error){
 fail:=func(err error)(StudyHistoryResult,error){return StudyHistoryResult{},err}
 if scanLimit==0||scanLimit>1000000{return fail(fmt.Errorf("scan limit"))}
 if _,ok:=digest(tail);!ok{return fail(fmt.Errorf("external tail pin"))}
 result:=StudyHistoryResult{TailPageSHA256:tail}
 var later map[string]any
 var expected uint64
 cached:=""
 for next:=tail;next!="";{
  if result.Pages>=scanLimit{return fail(fmt.Errorf("scan budget exhausted"))}
  p,err:=studyRead(root,"pages",next,256*1024);if err!=nil{return fail(err)}
  idx,ok:=p["index"].(json.Number);if !ok{return fail(fmt.Errorf("page index"))}
  index,err:=strconv.ParseUint(idx.String(),10,64)
  rows,valid:=p["passports"].([]any)
  previous,prevOK:=p["previous_page_sha256"].(string)
  if err!=nil||index==0||len(p)!=4||p["schema"]!=StudyPage||!valid||len(rows)==0||len(rows)>128||!prevOK{return fail(fmt.Errorf("page envelope"))}
  if index==1{if previous!=""{return fail(fmt.Errorf("first page predecessor"))}}else if _,ok:=digest(previous);!ok{return fail(fmt.Errorf("page predecessor"))}
  if result.Pages==0{expected=index}
  if index!=expected{return fail(fmt.Errorf("page sequence"))}
  for i:=len(rows)-1;i>=0;i--{
   r,ok:=rows[i].(map[string]any);if !ok{return fail(fmt.Errorf("passport shape"))}
   if result.Passports==0{result.Tip=r}
   if later!=nil{if err:=verifyStudyPassport(later,r);err!=nil{return fail(err)}}
   h:=studyString(r,"content_sha256")
   if h!=cached||cached==""{
    content,err:=studyRead(root,"content",h,8*1024*1024);if err!=nil{return fail(err)}
    if content["schema"]!=StudyContent||content["classification"]!="public-study-candidate"||content["active_knowledge"]!=false{return fail(fmt.Errorf("content classification"))}
    cached=h
   }
   later=r;result.Passports++
  }
  result.Pages++;expected--;next=previous
 }
 if expected!=0||later==nil{return fail(fmt.Errorf("truncated study history"))}
 if err:=verifyStudyPassport(later,nil);err!=nil{return fail(err)}
 result.ContentIntegrityVerified=true
 return result,nil
}
