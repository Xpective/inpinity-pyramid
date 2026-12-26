package monetary

import(
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
)

// SaveNativeInvariantJournal persists a new immutable review segment only.
// The independently supplied final observation must match reconstructed
// state. No file IO is used by consensus; no existing archive is replaced.
func SaveNativeInvariantJournal(path string,j NativeInvariantJournal,identity NativeCheckpointIdentity,initialPin,head string,final EVMNativeSnapshot,claims []NativeCustodyClaim)error{
 x,e:=ReplayNativeInvariantJournal(j,identity,initialPin,head);if e!=nil{return e}
 if e=x.Reconcile(final,claims);e!=nil{return e}
 return persistNativeInvariantJournal(path,j)
}

// SaveNativeInvariantJournalWithCycles uses an independently retained
// active cycle seed. The seed is deliberately not trusted from the file.
// Archive encoding and immutable publication are unchanged.
func SaveNativeInvariantJournalWithCycles(path string,j NativeInvariantJournal,identity NativeCheckpointIdentity,initialPin,head string,final EVMNativeSnapshot,claims []NativeCustodyClaim,seed map[string]string)(map[string]string,error){
 x,cycles,e:=ReplayNativeInvariantJournalWithCycles(j,identity,initialPin,head,seed);if e!=nil{return nil,e}
 if e=x.Reconcile(final,claims);e!=nil{return nil,e}
 if e=persistNativeInvariantJournal(path,j);e!=nil{return nil,e}
 return cycles,nil
}

func persistNativeInvariantJournal(path string,j NativeInvariantJournal)error{
 raw,e:=json.Marshal(j);if e!=nil{return e}
 return persistNativeReviewBytes(path,raw)
}

func persistNativeReviewBytes(path string,raw []byte)error{
 if len(raw)==0||len(raw)>NativeInvariantJournalBytes{return fmt.Errorf("invariant archive size")}
 dir:=filepath.Dir(path)
 info,e:=os.Lstat(dir);if e!=nil{return e}
 if !info.IsDir()||info.Mode().Perm()&0077!=0{return fmt.Errorf("private invariant directory required")}
 f,e:=os.CreateTemp(dir,".invariant-");if e!=nil{return e}
 tmp:=f.Name();defer os.Remove(tmp);defer f.Close()
 if n,e:=f.Write(raw);e!=nil{return e}else if n!=len(raw){return io.ErrShortWrite}
 if e=f.Sync();e!=nil{return e};if e=f.Close();e!=nil{return e}
 if e=os.Link(tmp,path);e!=nil{return e}
 d,e:=os.Open(dir);if e!=nil{return e};defer d.Close()
 return d.Sync()
}

// OpenNativeInvariantJournal rejects noncanonical, oversized, substituted
// or incomplete segments. Protected local directory and external pins are
// required; this is not protection against a malicious local administrator.
func OpenNativeInvariantJournal(path string,identity NativeCheckpointIdentity,initialPin,head string)(*NativeCustodyReviewIndex,error){
 j,e:=readNativeInvariantJournal(path);if e!=nil{return nil,e}
 return ReplayNativeInvariantJournal(*j,identity,initialPin,head)
}

func OpenNativeInvariantJournalWithCycles(path string,identity NativeCheckpointIdentity,initialPin,head string,seed map[string]string)(*NativeCustodyReviewIndex,map[string]string,error){
 j,e:=readNativeInvariantJournal(path);if e!=nil{return nil,nil,e}
 return ReplayNativeInvariantJournalWithCycles(*j,identity,initialPin,head,seed)
}

func readNativeInvariantJournal(path string)(*NativeInvariantJournal,error){
 raw,e:=readNativeReviewBytes(path);if e!=nil{return nil,e}
 var j NativeInvariantJournal
 if e=json.Unmarshal(raw,&j);e!=nil{return nil,e}
 canonical,e:=json.Marshal(j);if e!=nil||!bytes.Equal(raw,canonical){return nil,fmt.Errorf("noncanonical invariant archive")}
 return &j,nil
}

func readNativeReviewBytes(path string)([]byte,error){
 return readNativeReviewBytesLimited(path,NativeInvariantJournalBytes)
}

func readNativeReviewBytesLimited(path string,limit int64)([]byte,error){
 if limit<1||limit>NativeInvariantJournalBytes{return nil,fmt.Errorf("invalid invariant read limit")}
 dir,e:=os.Lstat(filepath.Dir(path));if e!=nil{return nil,e}
 if !dir.IsDir()||dir.Mode().Perm()&0077!=0{return nil,fmt.Errorf("private invariant directory required")}
 info,e:=os.Lstat(path);if e!=nil{return nil,e}
 if !info.Mode().IsRegular()||info.Mode().Perm()&0077!=0||info.Size()<1||info.Size()>limit{return nil,fmt.Errorf("invariant archive profile")}
 f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close()
 actual,e:=f.Stat();if e!=nil{return nil,e}
 if !os.SameFile(info,actual)||!actual.Mode().IsRegular()||actual.Mode().Perm()&0077!=0{return nil,fmt.Errorf("invariant archive changed")}
 raw,e:=io.ReadAll(io.LimitReader(f,limit+1));if e!=nil{return nil,e}
 if int64(len(raw))>limit||int64(len(raw))!=info.Size(){return nil,fmt.Errorf("invariant archive size")}
 return raw,nil
}
