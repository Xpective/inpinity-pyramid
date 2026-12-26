package store

import(
 "fmt"
 "maps"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

// Read the existing canonical rows after the caller has verified their
// exact membership under a single independently authenticated AppHash.
// Reconstruct the primary and derived registry data, validate every
// payment and the funding marker. The returned payments are completed,
// not liabilities. This does not authenticate the input proof, assert
// other marker absence, authorize launch or enumerate unknown debts.
func ReviewNativeFundingPaymentRows(ctx sdk.Context,cfg DraftFundingConfig,evidence,projects,claims,fundingMarker []byte)(NativeFundingPaymentReview,error){
 var empty NativeFundingPaymentReview
 for _,raw:=range [][]byte{evidence,projects,claims}{if len(raw)==0||len(raw)>1<<20{return empty,fmt.Errorf("creator payment row bound")}}
 var g Genesis
 var p projectData
 var index map[uint64]registry.Claim
 if err:=decode(evidence,&g.Evidence);err!=nil{return empty,err}
 if err:=decode(projects,&p);err!=nil{return empty,err}
 if err:=decode(claims,&index);err!=nil{return empty,err}
 g.Registry,g.Actions,g.Drafts,g.Portfolio,g.DraftFunding=p.Snapshot,p.Actions,p.Drafts,p.Portfolio,p.DraftFunding
 g.UnifiedPortfolio=p.UnifiedPortfolio;g.PublicCharters=p.PublicCharters
 // This proof path requires the actual positive funding marker. Empty
 // histories must not be certified from absent/unproven state.
 if len(g.DraftFunding)==0||string(fundingMarker)!="1"{return empty,fmt.Errorf("creator funding marker required")}
 if err:=g.checkNetwork(ctx);err!=nil{return empty,err}
 expected,err:=g.validate();if err!=nil{return empty,err}
 if index==nil||!maps.Equal(index,expected){return empty,fmt.Errorf("creator proven claim index")}
 if err=g.validatePortfolio();err!=nil{return empty,err}
 return reviewNativeFundingPayments(ctx,cfg,g)
}
