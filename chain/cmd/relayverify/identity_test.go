package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "strings"
 "testing"

 "github.com/cometbft/cometbft/crypto/ed25519"
 cmt "github.com/cometbft/cometbft/types"
)

func TestFixtureAnchorIdentity(t *testing.T) {
 a:=anchorDoc{Schema:"inpinity.relay-fixture-anchor.v1"}
 // Use the fixture producer's current literal identities, not the
 // verifier constants, so a stale constant fails this regression.
 for i,network:=range []string{"inpinity-native-release-review","inpinity-ibc-review-destination-1"}{
  pub:=ed25519.PubKey(bytes.Repeat([]byte{byte(i+1)},32))
  set:=cmt.NewValidatorSet([]*cmt.Validator{cmt.NewValidator(pub,1)})
  a.Networks=append(a.Networks,anchorEntry{Network:network,Genesis:hash([]byte(network)),PubKey:hex.EncodeToString(pub),SetHash:hex.EncodeToString(set.Hash())})
 }
 raw,err:=json.Marshal(a);if err!=nil{t.Fatal(err)}
 _,sets,err:=anchors(raw);if err!=nil||len(sets)!=2{t.Fatal(err)}
 a.Networks[0].Network="inpinity-pyramid-1"
 raw,err=json.Marshal(a);if err!=nil{t.Fatal(err)}
 if _,_,err=anchors(raw);err==nil{t.Fatal("obsolete network accepted")}
}

func TestFixtureTimeoutRevisionBothDirections(t *testing.T){
 data:=[]byte("synthetic transfer")
 for _,row:=range []struct{side,network string;revision uint64}{
  {"a","inpinity-native-release-review",1},
  {"b","inpinity-ibc-review-destination-1",0},
 }{
  makeArtifact:=func(revision uint64)artifact{
   raw:=make([]byte,24);binary.BigEndian.PutUint64(raw[8:],revision);binary.BigEndian.PutUint64(raw[16:],100)
   dh:=sha256.Sum256(data);ch:=sha256.Sum256(append(raw,dh[:]...))
   return artifact{Action:"send",Data:hex.EncodeToString(data),Packet:packet{Source:row.side,Sequence:1,DataHash:hash(data),Revision:revision,Height:100,Commitment:hex.EncodeToString(ch[:])}}
  }
  want,err:=expected(makeArtifact(row.revision))
  if err!=nil||len(want)!=1||want[0].network!=row.network{t.Fatal(row,err)}
  if _,err=expected(makeArtifact(1-row.revision));err==nil||!strings.Contains(err.Error(),"timeout"){t.Fatal("wrong destination revision accepted",row,err)}
 }
}
