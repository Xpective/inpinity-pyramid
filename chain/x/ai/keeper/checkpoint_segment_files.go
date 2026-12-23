//go:build ai_knowledge_tx

package keeper

import (
 "encoding/json"
 "sort"
)

// Selection remains deterministic. Filesystem access belongs to the
// offchain adapter; these methods accept a caller-supplied bounded reader.
func(k Keeper) selectedManifest(raw []byte,expected,kind string)(SegmentManifest,[]SegmentDescriptor,error){
 m,err:=k.readSegmentManifest(raw,expected)
 if err!=nil{return m,nil,err}
 switch kind{
 case "public":return m,m.Public,nil
 case "private":return m,m.Private,nil
 default:return m,nil,badGenesis("segment namespace")
 }
}

// VerifySelectedCheckpointSegment loads only the selected content-addressed
// bytes from the supplied transport, after validating the external pin.
func(k Keeper) VerifySelectedCheckpointSegment(raw []byte,expected,kind string,index int,fetch func(string)([]byte,error))error{
 if fetch==nil{return badGenesis("missing segment reader")}
 m,entries,err:=k.selectedManifest(raw,expected,kind);if err!=nil{return err}
 if index<0||index>=len(entries){return badGenesis("segment index")}
 b,err:=fetch(entries[index].SHA256);if err!=nil{return err}
 return k.verifySegment(m,kind,index,b)
}

// LookupCheckpointSegment returns exact historical record bytes. A false
// result means absent from the pinned transport, not from blockchain state.
func(k Keeper) LookupCheckpointSegment(manifest []byte,expected,kind string,window uint64,fetch func(string)([]byte,error))([]byte,bool,error){
 if window==0||window%100!=0{return nil,false,badGenesis("lookup window")}
 if fetch==nil{return nil,false,badGenesis("missing segment reader")}
 m,entries,err:=k.selectedManifest(manifest,expected,kind)
 if err!=nil{return nil,false,err}
 index:=sort.Search(len(entries),func(i int)bool{return entries[i].Last.Window>=window})
 if index==len(entries)||window<entries[index].FirstWindow{return nil,false,nil}
 raw,err:=fetch(entries[index].SHA256)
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
