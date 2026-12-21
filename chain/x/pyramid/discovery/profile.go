// Package discovery is a read-only candidate for Rarity Fund evidence.
// Model A is hypothetical; inputs are not authenticated consensus observations.
package discovery

import (
 "fmt"
 "encoding/hex"
 "sort"
 "regexp"

 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/reference"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

const Threshold uint32 = 190
var groupID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
type Profile struct { scores map[uint64]uint32 }

// NewProfile verifies all digits against the pinned production root, because
// a single-slot Merkle proof is insufficient for neighbor/mirror rarity.
func NewProfile(pi,phi []byte, root merkle.Hash)(Profile,error) {
 if len(pi)!=999999||len(phi)!=999999||hex.EncodeToString(root[:])!=types.ProductionSlotRoot {
  return Profile{},fmt.Errorf("wrong production profile")
 }
 actual,err:=merkle.GenesisRoot(pi,phi,1000000)
 if err!=nil||actual!=root {return Profile{},fmt.Errorf("Genesis proof mismatch")}
 p:=Profile{scores:make(map[uint64]uint32)}
 for i:=uint64(0);i<1000000;i++ {
  d,err:=rarity.AnalyzeV1(i,pi,phi)
  if err!=nil{return Profile{},err}
  if d.Score>Threshold {p.scores[i+1]=d.Score}
 }
 return p,nil
}
func(p Profile)Count()int{return len(p.scores)}
// Score returns the score for a qualifying slot; zero otherwise.
func(p Profile)Score(slotID uint64)uint32{return p.scores[slotID]}

type Tx struct {
 Index uint64
 Hash [32]byte
 Group string
 Success,FeePaid bool
}
type Block struct {
 Height uint64
 Hash [32]byte
 Txs []Tx
}
type Observation struct {
 SlotID uint64
 BlockHash [32]byte
 Score uint32
 Qualifies bool
 Groups []string
 Status string
}

// Observe consumes a complete ordered synthetic block-result list. Authenticating
// the commit, tx data/results, signers, fee payment and identity groups is an
// upstream responsibility. No reward, replay store or MEV protection is active.
func(p Profile)Observe(b Block, initial uint64)(Observation,error){
 if p.scores==nil||b.Hash==([32]byte{})||len(b.Txs)>10000{return Observation{},fmt.Errorf("invalid evidence profile")}
 slot,status,err:=reference.ModelA(b.Height,initial)
 if err!=nil{return Observation{},err}
 out:=Observation{BlockHash:b.Hash,Status:"HYPOTHETICAL_MODEL_A",Groups:[]string{}}
 hashes:=map[[32]byte]bool{}
 groups:=map[string]bool{}
 for i,tx:=range b.Txs {
  if tx.Index!=uint64(i)||tx.Hash==([32]byte{})||hashes[tx.Hash]||!groupID.MatchString(tx.Group){
   return Observation{},fmt.Errorf("invalid or duplicate tx observation")
  }
  hashes[tx.Hash]=true
  if tx.Success&&tx.FeePaid{groups[tx.Group]=true}
 }
 if status!=reference.Reference{return out,nil}
 out.SlotID=slot.Index
 out.Score=p.Score(slot.Index)
 out.Qualifies=out.Score>Threshold
 if out.Qualifies{
  for g:=range groups{out.Groups=append(out.Groups,g)}
  sort.Strings(out.Groups)
 }
 return out,nil
}
