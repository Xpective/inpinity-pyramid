//go:build ai_knowledge_tx

package checkpointfiles

// Offline filesystem adapter for the read-only segment transport. Never
// call from a consensus message handler, InitGenesis or block hook.
import (
 "fmt"
 "io"
 "os"
 "path/filepath"
 "regexp"

 sdk "github.com/cosmos/cosmos-sdk/types"
)

// The keeper retains its own authoritative semantic/byte bounds.
// These independent transport caps prevent oversized allocation before
// passing data to the keeper. No dependency from consensus to this package.
const maxSegmentRows=4096
const maxSegmentBytes=20*1024*1024
const maxSegmentManifestBytes=16*1024*1024

var contentPin=regexp.MustCompile("^[a-f0-9]{64}$")

type Transport interface{
 ExportCheckpointSegments(sdk.Context,int,func(string,[]byte)error)([]byte,string,error)
 VerifyCheckpointSegments([]byte,string,func(string)([]byte,error))error
 VerifySelectedCheckpointSegment([]byte,string,string,int,func(string)([]byte,error))error
 LookupCheckpointSegment([]byte,string,string,uint64,func(string)([]byte,error))([]byte,bool,error)
}

func segmentPath(dir,pin string)(string,error){
 if !contentPin.MatchString(pin){return "",fmt.Errorf("invalid segment content pin")}
 return filepath.Join(dir,pin+".json"),nil
}

func segmentWriteNew(path string,raw []byte)error{
 f,err:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
 if err!=nil{return err}
 defer f.Close()
 if n,e:=f.Write(raw);e!=nil{return e}else if n!=len(raw){return io.ErrShortWrite}
 if err=f.Sync();err!=nil{return err}
 return f.Close()
}

func segmentSyncDir(path string)error{
 f,err:=os.Open(path);if err!=nil{return err}
 defer f.Close()
 return f.Sync()
}

func segmentPrivateDir(path string)error{
 info,err:=os.Lstat(path)
 if err!=nil{return err}
 if !info.IsDir()||info.Mode().Perm()&0077!=0{return fmt.Errorf("protected segment directory required")}
 return nil
}

func segmentReadFile(path string,limit int)([]byte,error){
 info,err:=os.Lstat(path);if err!=nil{return nil,err}
 if !info.Mode().IsRegular()||info.Mode().Perm()&0077!=0||info.Size()<=0||info.Size()>int64(limit){
  return nil,fmt.Errorf("segment file profile")
 }
 f,err:=os.Open(path);if err!=nil{return nil,err}
 defer f.Close()
 actual,err:=f.Stat();if err!=nil{return nil,err}
 if !os.SameFile(info,actual)||!actual.Mode().IsRegular()||actual.Mode().Perm()&0077!=0{
  return nil,fmt.Errorf("segment file changed")
 }
 raw,err:=io.ReadAll(io.LimitReader(f,int64(limit)+1));if err!=nil{return nil,err}
 if len(raw)==0||len(raw)>limit{return nil,fmt.Errorf("segment read budget")}
 return raw,nil
}

// ExportCheckpointSegmentDirectory publishes MANIFEST.json last. A failed
// run may leave an incomplete directory. It never replaces existing work.
// A protected local filesystem and independently retained returned pin
// are required; this is not defense against malicious local writers.
func Export(k Transport,ctx sdk.Context,dir string,rows int)(string,error){
 parent:=filepath.Dir(dir)
 if err:=segmentPrivateDir(parent);err!=nil{return "",err}
 if rows<1||rows>maxSegmentRows{return "",fmt.Errorf("segment rows")}
 if err:=os.Mkdir(dir,0700);err!=nil{return "",err}
 raw,pin,err:=k.ExportCheckpointSegments(ctx,rows,func(p string,b []byte)error{
  path,err:=segmentPath(dir,p);if err!=nil{return err}
  if len(b)==0||len(b)>maxSegmentBytes{return fmt.Errorf("segment byte budget")}
  return segmentWriteNew(path,b)
 })
 if err!=nil{return "",err}
 if len(raw)==0||len(raw)>maxSegmentManifestBytes||!contentPin.MatchString(pin){return "",fmt.Errorf("manifest output profile")}
 if err=segmentWriteNew(filepath.Join(dir,"MANIFEST.json"),raw);err!=nil{return "",err}
 if err=segmentSyncDir(dir);err!=nil{return "",err}
 if err=segmentSyncDir(parent);err!=nil{return "",err}
 return pin,nil
}

func manifest(dir string)([]byte,error){
 if err:=segmentPrivateDir(dir);err!=nil{return nil,err}
 return segmentReadFile(filepath.Join(dir,"MANIFEST.json"),maxSegmentManifestBytes)
}

func fetch(dir string)func(string)([]byte,error){
 return func(p string)([]byte,error){
  path,err:=segmentPath(dir,p);if err!=nil{return nil,err}
  return segmentReadFile(path,maxSegmentBytes)
 }
}

func Verify(k Transport,dir,expected string)error{
 raw,err:=manifest(dir);if err!=nil{return err}
 return k.VerifyCheckpointSegments(raw,expected,fetch(dir))
}

func VerifySelected(k Transport,dir,expected,kind string,index int)error{
 raw,err:=manifest(dir);if err!=nil{return err}
 return k.VerifySelectedCheckpointSegment(raw,expected,kind,index,fetch(dir))
}

func Lookup(k Transport,dir,expected,kind string,window uint64)([]byte,bool,error){
 raw,err:=manifest(dir);if err!=nil{return nil,false,err}
 return k.LookupCheckpointSegment(raw,expected,kind,window,fetch(dir))
}



// SegmentedGenesisTransport is deliberately separate from read-only lookup.
type SegmentedGenesisTransport interface {
 ExportSegmentedKnowledgeGenesis(sdk.Context,int,func(string,[]byte)error)([]byte,string,error)
 InitSegmentedKnowledgeGenesis(sdk.Context,[]byte,string,func(string)([]byte,error))error
}

const maxSegmentedGenesisBytes=104*1024*1024

// ExportGenesis publishes GENESIS.json last, in a new protected directory.
// No existing files are replaced; retain the returned pin independently.
func ExportGenesis(k SegmentedGenesisTransport,ctx sdk.Context,dir string,rows int)(string,error){
 parent:=filepath.Dir(dir)
 if err:=segmentPrivateDir(parent);err!=nil{return "",err}
 if rows<1||rows>maxSegmentRows{return "",fmt.Errorf("segment rows")}
 if err:=os.Mkdir(dir,0700);err!=nil{return "",err}
 raw,pin,err:=k.ExportSegmentedKnowledgeGenesis(ctx,rows,func(p string,b []byte)error{
  path,e:=segmentPath(dir,p);if e!=nil{return e}
  if len(b)==0||len(b)>maxSegmentBytes{return fmt.Errorf("segment byte budget")}
  return segmentWriteNew(path,b)
 })
 if err!=nil{return "",err}
 if len(raw)==0||len(raw)>maxSegmentedGenesisBytes||!contentPin.MatchString(pin){return "",fmt.Errorf("genesis output profile")}
 if err=segmentWriteNew(filepath.Join(dir,"GENESIS.json"),raw);err!=nil{return "",err}
 if err=segmentSyncDir(dir);err!=nil{return "",err}
 if err=segmentSyncDir(parent);err!=nil{return "",err}
 return pin,nil
}

// RestoreGenesis must be called only on an empty isolated candidate store.
// The keeper performs all semantic verification and atomic cache handling.
func RestoreGenesis(k SegmentedGenesisTransport,ctx sdk.Context,dir,expected string)error{
 if err:=segmentPrivateDir(dir);err!=nil{return err}
 raw,err:=segmentReadFile(filepath.Join(dir,"GENESIS.json"),maxSegmentedGenesisBytes)
 if err!=nil{return err}
 return k.InitSegmentedKnowledgeGenesis(ctx,raw,expected,fetch(dir))
}
