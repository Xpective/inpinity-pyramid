package replay

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/big"

 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

func canonicalPositiveSourceAmount(s string)(*big.Int,bool){
 if len(s)==0||len(s)>78{return nil,false}
 n,ok:=new(big.Int).SetString(s,10)
 return n,ok&&n.Sign()>0&&n.BitLen()<=256&&n.String()==s
}

// VerifyCreatorFundingRecord admits only a completed historical Creator
// payment record selected by the trusted host. The actual projects key
// is fixed; a proof cannot select its own store, root, or expected ID.
// The host independently authenticates the checkpoint, expected owning
// record and signed bank movement, and retains the replay head. This
// method does not authorize another payment, launch, mint, or claim.
func VerifyCreatorFundingRecord(c SourceCheckpoint,cfg creator.DraftFundingConfig,expected creator.DraftFundingRecord,row money.MonetaryStateValue)(Record,error){
 fail:=func(reason string)(Record,error){return Record{},fmt.Errorf("Creator source: %s",reason)}
 if !c.valid()||c.Chain!=cfg.ChainID||hex.EncodeToString(c.Genesis[:])!=cfg.GenesisHash||
  len(cfg.Destination)!=20||bytes.Equal(cfg.Destination,make([]byte,20)){return fail("checkpoint or destination")}
 if err:=money.VerifyReviewMembership(c.AppHash[:],creator.ModuleName,[]byte("projects"),row);err!=nil{return Record{},err}
 var projects struct{DraftFunding []creator.DraftFundingRecord}
 if err:=json.Unmarshal(row.Value,&projects);err!=nil{return Record{},err}
 if len(projects.DraftFunding)==0||len(projects.DraftFunding)>4096{return fail("roster bound")}
 var selected *creator.DraftFundingRecord
 for i:=range projects.DraftFunding{
  item:=&projects.DraftFunding[i]
  if i>0&&projects.DraftFunding[i-1].ID>=item.ID{return fail("noncanonical or duplicate roster")}
  if item.ID==expected.ID{selected=item}
 }
 if selected==nil{return fail("record absent")}
 raw,err:=json.Marshal(selected);if err!=nil{return Record{},err}
 wanted,err:=json.Marshal(expected);if err!=nil||!bytes.Equal(raw,wanted){return fail("owning record mismatch")}
 a,o:=selected.Allocation,selected.Origin
 id,err:=access.FundingAllocationID(a)
 if err!=nil||id!=expected.ID{return fail("allocation identity")}
 idBytes,err:=hex.DecodeString(id)
 if err!=nil||len(idBytes)!=32||hex.EncodeToString(idBytes)!=id{return fail("allocation digest")}
 var stable Hash;copy(stable[:],idBytes)
 if _,err=access.LaunchOriginPin(o);err!=nil{return Record{},err}
 if selected.Version!=creator.DraftFundingVersion||o.Kind!=access.OriginPublic||
  a.ChainID!=cfg.ChainID||o.ChainID!=cfg.ChainID||a.GenesisHash!=cfg.GenesisHash||o.GenesisHash!=cfg.GenesisHash||
  a.Source!=o.Owner||a.Source==a.Destination||a.Destination!=hex.EncodeToString(cfg.Destination)||
  a.Denom!="uinpi"||a.TransferIndex!=0||a.Height<o.Height||a.Height>=uint64(c.Height)||selected.At<o.At||
  (a.Height==o.Height&&(selected.TxIndex<o.TxIndex||(selected.TxIndex==o.TxIndex&&a.MsgIndex<=o.MsgIndex))){
  return fail("payment scope or order")
 }
 min,ok:=canonicalPositiveSourceAmount(cfg.Minimum);if !ok{return fail("minimum")}
 n,ok:=canonicalPositiveSourceAmount(a.Units);if !ok||n.Cmp(min)<0{return fail("amount")}
 return sourceRecord(c,"creator-funding",stable,sha256.Sum256(raw))
}
