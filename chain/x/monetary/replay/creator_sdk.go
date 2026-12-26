package replay

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/big"

 sdk "github.com/cosmos/cosmos-sdk/types"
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


// CreatorPaymentProofs contains all four fixed Creator rows required to
// reconstruct historical draft payments at one trusted checkpoint.
type CreatorPaymentProofs struct {
	Evidence, Projects, Claims, Version money.MonetaryStateValue
}

// VerifyCreatorPaymentRoster checks membership before decoding any row.
// The caller authenticates c independently and reconciles the result with
// bank movements. Even an empty payment history says nothing about open debt.
func VerifyCreatorPaymentRoster(ctx sdk.Context, c SourceCheckpoint, cfg creator.DraftFundingConfig, proofs CreatorPaymentProofs) (creator.NativeFundingPaymentReview, error) {
	var empty creator.NativeFundingPaymentReview
	if !c.valid() || ctx.ChainID() != c.Chain || ctx.BlockHeight() != c.Height ||
		cfg.ChainID != c.Chain || cfg.GenesisHash != hex.EncodeToString(c.Genesis[:]) ||
		len(cfg.Destination) != 20 || bytes.Equal(cfg.Destination, make([]byte, 20)) {
		return empty, fmt.Errorf("creator payment checkpoint mismatch")
	}
	for _, entry := range []struct {
		key string
		row money.MonetaryStateValue
	}{
		{"evidence", proofs.Evidence},
		{"projects", proofs.Projects},
		{"claims", proofs.Claims},
		{"draft-funding-version", proofs.Version},
	} {
		if err := money.VerifyReviewMembership(c.AppHash[:], creator.ModuleName, []byte(entry.key), entry.row); err != nil {
			return empty, fmt.Errorf("creator payment membership %s: %w", entry.key, err)
		}
	}
	review, err := creator.ReviewNativeFundingPaymentRows(ctx, cfg, proofs.Evidence.Value,
		proofs.Projects.Value, proofs.Claims.Value, proofs.Version.Value)
	if err != nil {
		return empty, err
	}
	return review, nil
}
