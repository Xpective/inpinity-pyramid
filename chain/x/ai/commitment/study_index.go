package commitment

import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "math/bits"
 "strconv"
)

const StudyIndex = "inpinity.knowledge-continuity.index.v1"
const StudyIndexRow = "inpinity.knowledge-continuity.index-row.v1"

func indexNumber(m map[string]any,k string)(uint64,error){
 v,ok:=m[k].(json.Number);if !ok{return 0,fmt.Errorf("index number")}
 return strconv.ParseUint(v.String(),10,64)
}

func indexHashes(values ...string)bool{
 for _,v:=range values{if _,ok:=digest(v);!ok{return false}}
 return true
}

// VerifyStudyIndexProof checks membership relative to a separately
// retained manifest pin. It does not authenticate the manifest's builder,
// replay research, or prove that the claimed window was on chain.
func VerifyStudyIndexProof(r io.Reader,expected,window string)(map[string]any,error){
 fail:=func(s string)(map[string]any,error){return nil,fmt.Errorf("%s",s)}
 if !indexHashes(expected){return fail("index pin")}
 end,err:=studyHeight(window);if err!=nil{return nil,err}
 raw,err:=io.ReadAll(io.LimitReader(r,65537));if err!=nil{return nil,err}
 if len(raw)==0||len(raw)>65536{return fail("index proof size")}
 var compact bytes.Buffer
 if err=json.Compact(&compact,raw);err!=nil{return nil,err}
 b,err:=studyDecode(compact.Bytes());if err!=nil{return nil,err}
 m,ok:=b["manifest"].(map[string]any);p,valid:=b["proof"].(map[string]any)
 if len(b)!=2||!ok||!valid||len(m)!=11||len(p)!=5{return fail("index proof shape")}
 encoded,err:=studyJSON(m);if err!=nil{return nil,err}
 if studyHash(StudyIndex,encoded)!=expected{return fail("index manifest pin")}
 count,err:=indexNumber(m,"count")
 last,e:=studyHeight(studyString(m,"last_window"))
 root,tail,tip:=studyString(m,"root"),studyString(m,"tail_page_sha256"),studyString(m,"tip_passport_sha256")
 if err!=nil||e!=nil||count==0||count>128000000||last/100<count||
  m["schema"]!=StudyIndex||m["algorithm"]!="sha256-ordered-v1"||
  m["stored_on_chain"]!=false||m["active_knowledge"]!=false||
  !studyID.MatchString(studyString(m,"chain_id"))||
  !indexHashes(root,tail,tip,studyString(m,"genesis_root")){return fail("index manifest fields")}
 n,err:=indexNumber(p,"count");i,e:=indexNumber(p,"index")
 rows,ok:=p["record"].([]any);siblings,valid:=p["siblings"].([]any)
 if err!=nil||e!=nil||n!=count||i>=n||p["root"]!=root||!ok||len(rows)!=5||!valid||len(siblings)>32{return fail("index proof fields")}
 var row [5]string
 for j,v:=range rows{var yes bool;row[j],yes=v.(string);if !yes{return fail("index row type")}}
 if row[0]!=StudyIndexRow||row[1]!=window||!indexHashes(row[2],row[3],row[4])||
  end>last||end/100<i+1||(i==n-1&&(end!=last||row[2]!=tip)){return fail("index row fields")}
 var sides []string
 for k,c:=i,n;c>1;{
  split:=uint64(1)<<(bits.Len64(c-1)-1)
  if k<split{sides=append(sides,"right");c=split}else{sides=append(sides,"left");k-=split;c-=split}
 }
 if len(sides)!=len(siblings){return fail("index path length")}
 encoded,err=studyJSON(rows);if err!=nil{return nil,err}
 node:=sha256.Sum256(append([]byte{0},encoded...))
 for j,s:=range siblings{
  pair,ok:=s.([]any);if !ok||len(pair)!=2||pair[0]!=sides[len(sides)-1-j]{return fail("index path direction")}
  h,ok:=pair[1].(string);if !ok{return fail("index sibling type")}
  other,ok:=digest(h);if !ok{return fail("index sibling hash")}
  left,right:=node[:],other;if pair[0]=="left"{left,right=right,left}
  var data [65]byte;data[0]=1;copy(data[1:33],left);copy(data[33:],right)
  node=sha256.Sum256(data[:])
 }
 if fmt.Sprintf("%x",node)!=root{return fail("index inclusion mismatch")}
 return map[string]any{"index_sha256":expected,"tail_page_sha256":tail,
  "window_end":window,"passport_sha256":row[2],"content_sha256":row[3],
  "page_sha256":row[4],"siblings":len(siblings),"membership_verified":true,
  "semantic_replay_verified":false,"chain_anchor_verified":false,"stored_on_chain":false},nil
}
