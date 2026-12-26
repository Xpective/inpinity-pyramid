package keeper

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)

// RarityDispositionReview authenticates one existing fund's claim flags
// and immutable admission roster. It does NOT prove the whole liability
// roster, the signed payout transaction, bank deltas, or remote finality.
type RarityDispositionReview struct {
 KeeperCycle,Owner,Units string
 Slot uint64
 Before,After monetary.NativeCheckpointIdentity
 Kind string
}

func readProvenRarityFund(id monetary.NativeCheckpointIdentity,c Config,slot uint64,row MonetaryStateValue)(RarityFund,error){
 var f RarityFund
 root,err:=hex.DecodeString(id.AppHash)
 if err!=nil||len(root)!=32||hex.EncodeToString(root)!=id.AppHash||bytes.Equal(root,make([]byte,32))||
  id.ChainID!=c.ChainID||!validBurnID(id.GenesisHash)||id.GenesisHash==fmt.Sprintf("%064d",0)||
  c.Root!=GenesisRoot||c.Denom!="uinpi"||c.StartHeight!=2||id.StateHeight<3{return f,fmt.Errorf("rarity proof checkpoint")}
 if err=monetaryMembership(root,ModuleName,rarityKey(slot),row,200000);err!=nil{return f,err}
 if err=json.Unmarshal(row.Value,&f);err!=nil{return f,err}
 raw,err:=json.Marshal(f);if err!=nil||!bytes.Equal(raw,row.Value){return f,fmt.Errorf("noncanonical rarity fund")}
 if f.Fund.Chain!=id.ChainID||f.Fund.Root!=c.Root||f.Fund.Policy!=rarity.PolicyV1||f.Fund.Slot!=slot||
  !validBurnID(f.Fund.BlockHash)||f.Fund.Height<uint64(c.StartHeight)||f.Fund.Height>=uint64(id.StateHeight)||
  f.Fund.Ordinal!=f.Fund.Height-uint64(c.StartHeight)+1{return f,fmt.Errorf("rarity proof fund identity")}
 if _,err=ValidateRarityEntitlements(f,uint64(id.StateHeight-c.StartHeight)+1);err!=nil{return f,err}
 return f,nil
}

// Immutable projection deliberately excludes mutable remaining and claimed
// flags. A global slot is reserved only once by the owning keeper.
func rarityOccurrence(genesis string,f RarityFund,owner string)(string,error){
 copyFund:=f
 copyFund.Claims=append([]RarityClaim(nil),f.Claims...)
 for i:=range copyFund.Claims{copyFund.Claims[i].Claimed=false}
 copyFund.Remaining=copyFund.Claims[0].Amount.Sub(copyFund.Claims[0].Amount)
 copyFund.Closed=false
 for _,c:=range copyFund.Claims{copyFund.Remaining=copyFund.Remaining.Add(c.Amount)}
 raw,err:=json.Marshal(struct{Genesis,Owner string;Fund RarityFund}{genesis,owner,copyFund})
 if err!=nil{return "",err}
 sum:=sha256.Sum256(append([]byte("inpinity.rarity.occurrence.review.v1\x00"),raw...))
 return hex.EncodeToString(sum[:]),nil
}

// VerifyRarityDisposition requires adjacent independently authenticated
// committed checkpoints and the original fund's expected owner. A payout
// changes exactly one claim and reduces Remaining by the exact amount.
// Expiry releases an unclaimed entitlement without claiming payment.
func VerifyRarityDisposition(c Config,before,after monetary.NativeCheckpointIdentity,slot uint64,owner,kind string,prior,next MonetaryStateValue)(RarityDispositionReview,error){
 var empty RarityDispositionReview
 if before.ChainID!=after.ChainID||before.GenesisHash!=after.GenesisHash||after.StateHeight<4||
  before.StateHeight!=after.StateHeight-1||before.AppHash==after.AppHash{return empty,fmt.Errorf("rarity disposition continuity")}
 a,err:=readProvenRarityFund(before,c,slot,prior);if err!=nil{return empty,err}
 b,err:=readProvenRarityFund(after,c,slot,next);if err!=nil{return empty,err}
 if a.Closed||len(a.Claims)!=len(b.Claims){return empty,fmt.Errorf("rarity disposition prior fund")}
 oldID,err:=rarityOccurrence(before.GenesisHash,a,owner);if err!=nil{return empty,err}
 newID,err:=rarityOccurrence(after.GenesisHash,b,owner);if err!=nil||oldID!=newID{return empty,fmt.Errorf("rarity immutable occurrence changed")}
 selected:=-1
 for i,x:=range a.Claims{
  y:=b.Claims[i]
  if x.Owner==owner{selected=i;continue}
  if x.Claimed!=y.Claimed{return empty,fmt.Errorf("unrelated rarity claim changed")}
 }
 if selected<0||a.Claims[selected].Claimed{return empty,fmt.Errorf("rarity claim not open")}
 n:=a.Claims[selected].Amount
 switch kind{
 case "settle":
  if uint64(after.StateHeight-c.StartHeight)+1>=a.Expiry||!b.Claims[selected].Claimed||
   !a.Remaining.Sub(n).Equal(b.Remaining){return empty,fmt.Errorf("rarity payout disposition")}
 case "expire":
  if uint64(after.StateHeight-c.StartHeight)+1<a.Expiry||b.Claims[selected].Claimed||!b.Closed||!b.Remaining.IsZero(){return empty,fmt.Errorf("rarity expiry disposition")}
 default:return empty,fmt.Errorf("rarity disposition kind")
 }
 return RarityDispositionReview{KeeperCycle:oldID,Owner:owner,Units:n.String(),Slot:slot,Before:before,After:after,Kind:kind},nil
}
