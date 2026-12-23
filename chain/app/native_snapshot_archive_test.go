//go:build native_snapshot_review

package app

import(
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"

 abci "github.com/cometbft/cometbft/abci/types"
)

// A transport manifest is externally pinned. Recovery never reads
// signing keys, executes code from replicas or accepts unlisted chunks.
// The SDK still verifies the actual restored AppHash independently.
func recoverNativeSnapshot(paths []string,pin string,descriptor *abci.Snapshot,point nativeDaemonPoint,genesis string)([][]byte,[]int,error){
 if len(paths)<2||len(paths)>8||!localPinPattern.MatchString(pin)||descriptor==nil{return nil,nil,fmt.Errorf("snapshot replica inventory")}
 seen:=map[string]bool{}
 var manifest nativeSnapshotManifest
 found:=false
 for _,p:=range paths{
  resolved,err:=filepath.EvalSymlinks(p);if err!=nil||resolved!=p||seen[p]{return nil,nil,fmt.Errorf("snapshot replica directory")}
  info,err:=os.Lstat(p);if err!=nil||!info.IsDir(){return nil,nil,fmt.Errorf("snapshot replica directory")}
  seen[p]=true
  raw,err:=readNativeReplica(p,"manifest.json",65536);if err!=nil{continue}
  var candidate nativeSnapshotManifest
  if json.Unmarshal(raw,&candidate)!=nil{continue}
  canonical,err:=json.Marshal(candidate);if err!=nil||string(canonical)!=string(raw){continue}
  got,err:=nativeSnapshotPin(candidate);if err!=nil||got!=pin{continue}
  manifest=candidate;found=true
 }
 if !found||len(manifest.Chunks)==0||len(manifest.Chunks)>64||len(manifest.Chunks)!=int(descriptor.Chunks){
  return nil,nil,fmt.Errorf("pinned snapshot manifest unavailable")
 }
 chunks:=[][]byte{};selected:=[]int{};total:=0
 for i,spec:=range manifest.Chunks{
  if spec.Index!=uint32(i)||spec.Bytes<=0||spec.Bytes>16*1024*1024||!localPinPattern.MatchString(spec.SHA256){
   return nil,nil,fmt.Errorf("snapshot fragment descriptor")
  }
  total+=spec.Bytes;if total>64*1024*1024{return nil,nil,fmt.Errorf("snapshot byte budget")}
  got:=false
  for k,p:=range paths{
   raw,err:=readNativeReplica(p,fmt.Sprintf("%04d.part",i),int64(spec.Bytes))
   if err!=nil||len(raw)!=spec.Bytes||reviewSHA(raw)!=spec.SHA256{continue}
   chunks=append(chunks,raw);selected=append(selected,k);got=true;break
  }
  if !got{return nil,nil,fmt.Errorf("snapshot fragment %d unavailable",i)}
 }
 rebuilt,err:=nativeSnapshotInventory(descriptor,chunks,point,genesis);if err!=nil{return nil,nil,err}
 got,err:=nativeSnapshotPin(rebuilt);if err!=nil||got!=pin{return nil,nil,fmt.Errorf("snapshot reconstruction identity mismatch")}
 return chunks,selected,nil
}
func readNativeReplica(dir,name string,limit int64)([]byte,error){
 p:=filepath.Join(dir,name)
 info,err:=os.Lstat(p);if err!=nil{return nil,err}
 if !info.Mode().IsRegular(){return nil,fmt.Errorf("snapshot fragment must be regular")}
 return boundedReviewRead(p,limit)
}
