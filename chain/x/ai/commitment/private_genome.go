package commitment

// Offline opening verification, never used to disclose private inputs in
// a consensus transaction. The keeper accepts only an opaque digest.
import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "regexp"
 "strconv"
)

const PrivateGenomeOpening = "inpinity.private-genome.opening.v1"

func PrivateGenomeHash(domain string,raw []byte)string{
 h:=sha256.New();h.Write([]byte(domain));h.Write([]byte{0});h.Write(raw)
 return hex.EncodeToString(h.Sum(nil))
}

var privateNetwork=regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$")
var privateActor=regexp.MustCompile("^[a-z0-9]{1,255}$")
var privateDigest=regexp.MustCompile("^[0-9a-f]{64}$")

// Opening is a fixed ordered ASCII tuple of 10 strings. Window is canonical
// decimal. The nonce must be generated from a CSPRNG and kept private.
func PrivateGenomeCommitment(fields []string)(string,error){
 if len(fields)!=10||fields[0]!=PrivateGenomeOpening||!privateNetwork.MatchString(fields[1])||
  !privateDigest.MatchString(fields[2])||!privateActor.MatchString(fields[3])||
  (fields[5]!=""&&!privateDigest.MatchString(fields[5])){
  return "",fmt.Errorf("private genome opening profile")
 }
 w,err:=strconv.ParseUint(fields[4],10,63)
 if err!=nil||w==0||w%100!=0||strconv.FormatUint(w,10)!=fields[4]{
  return "",fmt.Errorf("private genome window")
 }
 for _,field:=range fields[6:]{
  if !privateDigest.MatchString(field){return "",fmt.Errorf("private genome opening pin")}
 }
 raw,err:=json.Marshal(fields);if err!=nil{return "",err}
 return PrivateGenomeHash(PrivateGenomeOpening,raw),nil
}
