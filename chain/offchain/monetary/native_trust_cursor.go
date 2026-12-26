package monetary

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
)

// NativeTrustCursor is an externally pinned offline review record, never
// a consensus clock or an IBC client state. Its header is at state H+1.
// A frozen record requires explicit out-of-band resolution; no unfreeze API.
type NativeTrustCursor struct{
 Identity NativeCheckpointIdentity
 HeaderHash,PreviousPin string
 Sequence uint64
 ObservedUnixNano int64
 Frozen bool
 ConflictHeight int64
 ConflictHashes [2]string
}

func NativeTrustCursorPin(c NativeTrustCursor)(string,error){
 id:=c.Identity
 if id.ChainID==""||len(id.ChainID)>50||id.StateHeight<1||id.StateHeight>=int64(1<<63-1)-256||
  !validCheckpointHash(id.GenesisHash)||!validCheckpointHash(id.AppHash)||!validCheckpointHash(c.HeaderHash)||
  c.ObservedUnixNano<=0||c.Sequence==^uint64(0)||
  (c.Sequence==0&&c.PreviousPin!="")||(c.Sequence>0&&!validCheckpointHash(c.PreviousPin)){
  return "",fmt.Errorf("trust cursor identity")
 }
 if c.Frozen{
  if c.Sequence==0||c.ConflictHeight<=id.StateHeight+1||!validCheckpointHash(c.ConflictHashes[0])||
   !validCheckpointHash(c.ConflictHashes[1])||c.ConflictHashes[0]>=c.ConflictHashes[1]{return "",fmt.Errorf("trust cursor conflict")}
 }else if c.ConflictHeight!=0||c.ConflictHashes!=([2]string{}){return "",fmt.Errorf("unexpected trust conflict")}
 raw,err:=json.Marshal(c);if err!=nil{return "",err}
 h:=sha256.Sum256(append([]byte("inpinity.native-trust.cursor.v1\x00"),raw...))
 return hex.EncodeToString(h[:]),nil
}

func VerifyNativeTrustCursor(c NativeTrustCursor,expectedPin string)error{
 pin,err:=NativeTrustCursorPin(c)
 if err!=nil{return err}
 if pin!=expectedPin{return fmt.Errorf("trust cursor pin mismatch")}
 return nil
}

// Immutable private file, using existing archive IO and external pins.
// Save does not authenticate signatures or choose the latest cursor.
// The coordinator must retain the latest pin independently and never
// select a cursor solely from file timestamps or peer input.
func SaveNativeTrustCursor(path string,c NativeTrustCursor,expectedPin string)error{
 if err:=VerifyNativeTrustCursor(c,expectedPin);err!=nil{return err}
 raw,err:=json.Marshal(c);if err!=nil{return err}
 return persistNativeReviewBytes(path,raw)
}

func OpenNativeTrustCursor(path,expectedPin string)(NativeTrustCursor,error){
 var empty,c NativeTrustCursor
 raw,err:=readNativeReviewBytes(path);if err!=nil{return empty,err}
 if len(raw)>4096{return empty,fmt.Errorf("trust cursor file bound")}
 if err=json.Unmarshal(raw,&c);err!=nil{return empty,err}
 canonical,err:=json.Marshal(c);if err!=nil||!bytes.Equal(raw,canonical){return empty,fmt.Errorf("noncanonical trust cursor")}
 if err=VerifyNativeTrustCursor(c,expectedPin);err!=nil{return empty,err}
 return c,nil
}
