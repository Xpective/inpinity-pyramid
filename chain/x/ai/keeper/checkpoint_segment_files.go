//go:build ai_knowledge_tx

package keeper

// Offline filesystem adapter for the read-only segment transport. Never
// call from a consensus message handler, InitGenesis or block hook.
import (
 "encoding/json"
 "io"
 "os"
 "path/filepath"
 "sort"

 sdk "github.com/cosmos/cosmos-sdk/types"
)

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
 if !info.IsDir()||info.Mode().Perm()&0077!=0{return badGenesis("protected segment directory required")}
 return nil
}

func segmentReadFile(path string,limit int)([]byte,error){
 info,err:=os.Lstat(path);if err!=nil{return nil,err}
 if !info.Mode().IsRegular()||info.Mode().Perm()&0077!=0||info.Size()<=0||info.Size()>int64(limit){
  return nil,badGenesis("segment file profile")
 }
 f,err:=os.Open(path);if err!=nil{return nil,err}
 defer f.Close()
 actual,err:=f.Stat();if err!=nil{return nil,err}
 if !os.SameFile(info,actual)||!actual.Mode().IsRegular()||actual.Mode().Perm()&0077!=0{
  return nil,badGenesis("segment file changed")
 }
 raw,err:=io.ReadAll(io.LimitReader(f,int64(limit)+1));if err!=nil{return nil,err}
 if len(raw)==0||len(raw)>limit{return nil,badGenesis("segment read budget")}
 return raw,nil
}

// ExportCheckpointSegmentDirectory publishes MANIFEST.json last. A failed
// run may leave an incomplete directory. It never replaces existing work.
// A protected local filesystem and independently retained returned pin
// are required; this is not defense against malicious local writers.
func(k Keeper) ExportCheckpointSegmentDirectory(ctx sdk.Context,dir string,rows int)(string,error){
 parent:=filepath.Dir(dir)
 if err:=segmentPrivateDir(parent);err!=nil{return "",err}
 if rows<1||rows>MaxSegmentRows{return "",badGenesis("segment rows")}
 if err:=os.Mkdir(dir,0700);err!=nil{return "",err}
 raw,pin,err:=k.ExportCheckpointSegments(ctx,rows,func(p string,b []byte)error{
  return segmentWriteNew(filepath.Join(dir,p+".json"),b)
 })
 if err!=nil{return "",err}
 if err=segmentWriteNew(filepath.Join(dir,"MANIFEST.json"),raw);err!=nil{return "",err}
 if err=segmentSyncDir(dir);err!=nil{return "",err}
 if err=segmentSyncDir(parent);err!=nil{return "",err}
 return pin,nil
}

func(k Keeper) VerifyCheckpointSegmentDirectory(dir,expected string)error{
 if err:=segmentPrivateDir(dir);err!=nil{return err}
 raw,err:=segmentReadFile(filepath.Join(dir,"MANIFEST.json"),maxSegmentManifestBytes);if err!=nil{return err}
 return k.VerifyCheckpointSegments(raw,expected,func(p string)([]byte,error){
  return segmentReadFile(filepath.Join(dir,p+".json"),maxSegmentBytes)
 })
}

func(k Keeper) segmentDirectoryManifest(dir,expected,kind string)(SegmentManifest,[]SegmentDescriptor,error){
 var empty SegmentManifest
 if err:=segmentPrivateDir(dir);err!=nil{return empty,nil,err}
 raw,err:=segmentReadFile(filepath.Join(dir,"MANIFEST.json"),maxSegmentManifestBytes);if err!=nil{return empty,nil,err}
 m,err:=k.readSegmentManifest(raw,expected);if err!=nil{return empty,nil,err}
 entries:=m.Public
 if kind=="private"{entries=m.Private}else if kind!="public"{return empty,nil,badGenesis("segment namespace")}
 return m,entries,nil
}

// VerifySelectedCheckpointSegmentDirectory reads only the pinned manifest
// and one selected content-addressed file.
func(k Keeper) VerifySelectedCheckpointSegmentDirectory(dir,expected,kind string,index int)error{
 m,entries,err:=k.segmentDirectoryManifest(dir,expected,kind);if err!=nil{return err}
 if index<0||index>=len(entries){return badGenesis("segment index")}
 b,err:=segmentReadFile(filepath.Join(dir,entries[index].SHA256+".json"),maxSegmentBytes)
 if err!=nil{return err}
 return k.verifySegment(m,kind,index,b)
}

// LookupCheckpointSegmentDirectory returns exact historical record bytes
// from the selected transport. A false result means no record in the pinned
// manifest/selected segment, NOT a proof of absence from blockchain state.
// Missing or invalid needed files are errors, never silently "not found".
func(k Keeper) LookupCheckpointSegmentDirectory(dir,expected,kind string,window uint64)([]byte,bool,error){
 if window==0||window%100!=0{return nil,false,badGenesis("lookup window")}
 m,entries,err:=k.segmentDirectoryManifest(dir,expected,kind)
 if err!=nil{return nil,false,err}
 index:=sort.Search(len(entries),func(i int)bool{return entries[i].Last.Window>=window})
 if index==len(entries)||window<entries[index].FirstWindow{return nil,false,nil}
 raw,err:=segmentReadFile(filepath.Join(dir,entries[index].SHA256+".json"),maxSegmentBytes)
 if err!=nil{return nil,false,err}
 if err=k.verifySegment(m,kind,index,raw);err!=nil{return nil,false,err}
 var s checkpointSegment
 if err=json.Unmarshal(raw,&s);err!=nil{return nil,false,err}
 for _,record:=range s.Records{
  var row struct{WindowEnd uint64}
  if err=json.Unmarshal(record,&row);err!=nil{return nil,false,err}
  if row.WindowEnd==window{return append([]byte(nil),record...),true,nil}
 }
 return nil,false,nil
}
