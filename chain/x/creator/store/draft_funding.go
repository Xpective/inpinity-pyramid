package store

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "sort"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

const DraftFundingVersion = "inpinity.creator.draft-funding.fixture.v1"
const draftFundingMarker = "draft-funding-version"
const draftFundingLimit = 4096 // diagnostic bound, not an economic quota

// DraftFundingRecord captures a whole bank transfer made by the dedicated
// signed fixture handler, not a user-provided transaction or RPC event.
type DraftFundingRecord struct {
 Version, ID string
 Origin access.LaunchOrigin
 Allocation access.NativeFundingAllocation
 At int64
 TxIndex uint64
}

type DraftFundingBank interface {
 GetBalance(context.Context,sdk.AccAddress,string)sdk.Coin
 GetSupply(context.Context,string)sdk.Coin
 SendCoins(context.Context,sdk.AccAddress,sdk.AccAddress,sdk.Coins)error
}

// DraftFundingConfig is trusted host fixture configuration, never a
// transaction field. No production fee, recipient or minimum is set here.
type DraftFundingConfig struct {
 ChainID, GenesisHash, Minimum string
 Destination sdk.AccAddress
}

func fundingUnits(s string)(sdkmath.Int,error){
 if len(s)==0||len(s)>78{return sdkmath.Int{},fmt.Errorf("invalid funding amount")}
 n,ok:=sdkmath.NewIntFromString(s)
 if !ok||!n.IsPositive()||n.String()!=s{return sdkmath.Int{},fmt.Errorf("invalid funding amount")}
 return n,nil
}

func(g Genesis) validateDraftFunding()error{
 if len(g.DraftFunding)>draftFundingLimit{return fmt.Errorf("draft funding capacity")}
 drafts:=make(map[string]ProjectDraft,len(g.Drafts))
 for _,d:=range g.Drafts{drafts[draftKey(d)]=d}
 for i,row:=range g.DraftFunding{
  a,o:=row.Allocation,row.Origin
  id,e:=access.FundingAllocationID(a)
  if e!=nil||row.Version!=DraftFundingVersion||row.ID!=id||(i>0&&g.DraftFunding[i-1].ID>=row.ID){
   return fmt.Errorf("invalid or duplicate draft funding")
  }
  if _,e=access.LaunchOriginPin(o);e!=nil{return e}
  d,ok:=drafts[o.Owner+"/"+o.Project]
  if !ok||o.Kind!=access.OriginPublic||d.ChainID!=o.ChainID||d.CreatedAt!=o.At||uint64(d.Height)!=o.Height||
   d.TxIndex!=o.TxIndex||d.MsgIndex!=o.MsgIndex||a.ChainID!=o.ChainID||a.GenesisHash!=o.GenesisHash||
   a.Source!=o.Owner||a.Source==a.Destination||!account.MatchString(a.Destination)||a.Destination=="0000000000000000000000000000000000000000"||
   a.Denom!=lock.NativeDenom||a.TransferIndex!=0||a.Height<o.Height||row.At<o.At||row.At>g.Evidence.Now{
   return fmt.Errorf("draft funding origin mismatch")
  }
  if a.Height==o.Height&&(row.TxIndex<o.TxIndex||(row.TxIndex==o.TxIndex&&a.MsgIndex<=o.MsgIndex)){
   return fmt.Errorf("funding must follow draft creation")
  }
  if _,e=fundingUnits(a.Units);e!=nil{return e}
 }
 return nil
}

// FundDraftFromSDK is only for the test-only authenticated SDK handler.
// The host supplies the ante-authenticated signer, fixed destination and
// trusted BankKeeper. The entire transfer and original observation share
// one cache; failure of a subsequent SDK message discards both.
// No transfer is inferred from balance differences alone: this method
// makes the exact single native SendCoins call itself. No mint permission.
func(k Keeper) FundDraftFromSDK(ctx sdk.Context,bank DraftFundingBank,cfg DraftFundingConfig,owner sdk.AccAddress,name,units string)(DraftFundingRecord,error){
 var empty DraftFundingRecord
 if k.Store.Key==nil||k.Store.Key.Name()!=ModuleName||bank==nil||ctx.ExecMode()!=sdk.ExecModeFinalize||
  ctx.ChainID()!=cfg.ChainID||ctx.BlockHeight()<=0||ctx.BlockTime().Unix()<=0||ctx.TxIndex()<0||ctx.MsgIndex()<0||
  len(ctx.TxBytes())==0||len(owner)!=20||len(cfg.Destination)!=20||owner.Equals(cfg.Destination)||
  !validLaunchEvidenceDigest(cfg.GenesisHash)||!handle.MatchString(name){
  return empty,fmt.Errorf("invalid draft funding context")
 }
 n,e:=fundingUnits(units);if e!=nil{return empty,e}
 min,e:=fundingUnits(cfg.Minimum);if e!=nil{return empty,e}
 if n.LT(min){return empty,fmt.Errorf("insufficient draft funding amount")}
 cache,publish:=ctx.CacheContext()
 g,e:=k.Store.load(cache);if e!=nil{return empty,e}
 if cache.BlockTime().Unix()<g.Evidence.Now||len(g.DraftFunding)>=draftFundingLimit{return empty,fmt.Errorf("draft funding time or capacity")}
 origin,e:=k.Store.ReviewProjectOrigin(cache,owner,name,access.OriginPublic,cfg.GenesisHash);if e!=nil{return empty,e}
 tx:=sha256.Sum256(cache.TxBytes())
 allocation:=access.NativeFundingAllocation{ChainID:cfg.ChainID,GenesisHash:cfg.GenesisHash,TxHash:hex.EncodeToString(tx[:]),
  MsgIndex:uint64(cache.MsgIndex()),TransferIndex:0,Source:origin.Owner,Destination:hex.EncodeToString(cfg.Destination),
  Denom:lock.NativeDenom,Units:units,Height:uint64(cache.BlockHeight())}
 id,e:=access.FundingAllocationID(allocation);if e!=nil{return empty,e}
 row:=DraftFundingRecord{Version:DraftFundingVersion,ID:id,Origin:origin,Allocation:allocation,At:cache.BlockTime().Unix(),TxIndex:uint64(cache.TxIndex())}
 i:=sort.Search(len(g.DraftFunding),func(i int)bool{return g.DraftFunding[i].ID>=id})
 if i<len(g.DraftFunding)&&g.DraftFunding[i].ID==id{return empty,fmt.Errorf("draft funding replay")}
 g.DraftFunding=append(g.DraftFunding,DraftFundingRecord{})
 copy(g.DraftFunding[i+1:],g.DraftFunding[i:])
 g.DraftFunding[i]=row;g.Evidence.Now=row.At
 if e=g.validateDraftFunding();e!=nil{return empty,e}
 before:=bank.GetBalance(cache,owner,lock.NativeDenom).Amount
 destBefore:=bank.GetBalance(cache,cfg.Destination,lock.NativeDenom).Amount
 supply:=bank.GetSupply(cache,lock.NativeDenom).Amount
 if before.LT(n){return empty,fmt.Errorf("insufficient native balance")}
 if e=bank.SendCoins(cache,owner,cfg.Destination,sdk.NewCoins(sdk.NewCoin(lock.NativeDenom,n)));e!=nil{return empty,e}
 after:=bank.GetBalance(cache,owner,lock.NativeDenom).Amount
 destAfter:=bank.GetBalance(cache,cfg.Destination,lock.NativeDenom).Amount
 if !after.Equal(before.Sub(n))||destAfter.LT(destBefore)||!destAfter.Sub(destBefore).Equal(n)||
  !bank.GetSupply(cache,lock.NativeDenom).Amount.Equal(supply){
  return empty,fmt.Errorf("draft funding bank delta mismatch")
 }
 if e=k.Store.save(cache,g);e!=nil{return empty,e}
 publish()
 return row,nil
}

// ReviewDraftFunding reads a recorded dedicated transfer from the existing
// store. Host must supply a trusted committed view and independently pinned
// genesis/config. Later height prevents same-block use but alone is not
// a cryptographic commitment proof. This is not launch approval or spend
// authorization; durable single-use consumption remains in TokenFactory.
func(s Store) ReviewDraftFunding(ctx sdk.Context,cfg DraftFundingConfig,owner sdk.AccAddress,name,id string)(DraftFundingRecord,error){
 var empty DraftFundingRecord
 if ctx.ChainID()!=cfg.ChainID||ctx.BlockHeight()<=0||len(owner)!=20||len(cfg.Destination)!=20{return empty,fmt.Errorf("funding review context")}
 g,e:=s.load(ctx);if e!=nil{return empty,e}
 i:=sort.Search(len(g.DraftFunding),func(i int)bool{return g.DraftFunding[i].ID>=id})
 if i==len(g.DraftFunding)||g.DraftFunding[i].ID!=id{return empty,fmt.Errorf("unknown draft funding")}
 row:=g.DraftFunding[i]
 origin,e:=s.ReviewProjectOrigin(ctx,owner,name,access.OriginPublic,cfg.GenesisHash);if e!=nil{return empty,e}
 if row.Origin!=origin||row.Allocation.Height>=uint64(ctx.BlockHeight())||
  row.Allocation.Destination!=hex.EncodeToString(cfg.Destination){return empty,fmt.Errorf("funding review identity or height")}
 n,e:=fundingUnits(row.Allocation.Units);if e!=nil{return empty,e}
 min,e:=fundingUnits(cfg.Minimum);if e!=nil{return empty,e}
 if n.LT(min){return empty,fmt.Errorf("insufficient funding under current fixture policy")}
 return row,nil
}

// NativeFundingPaymentReview classifies only the existing dedicated
// completed payments. These are historical receipts, not an outstanding
// claim roster, refundable balance or launch authorization.
type NativeFundingPaymentReview struct {
 IDs []string
 TotalPaid string
}

// ReviewNativeFundingPayments derives a bounded roster directly from
// the validated owning store. The host authenticates the committed
// context and matches the actual bank movement evidence separately.
// A zero count is not evidence that Creator has no other liabilities.
func(s Store) ReviewNativeFundingPayments(ctx sdk.Context,cfg DraftFundingConfig)(NativeFundingPaymentReview,error){
 var empty NativeFundingPaymentReview
 if s.Key==nil||s.Key.Name()!=ModuleName||ctx.ChainID()!=cfg.ChainID||ctx.BlockHeight()<1||
  len(cfg.Destination)!=20||!validLaunchEvidenceDigest(cfg.GenesisHash){return empty,fmt.Errorf("funding roster context")}
 g,err:=s.load(ctx);if err!=nil{return empty,err}
 return reviewNativeFundingPayments(ctx,cfg,g)
}

func reviewNativeFundingPayments(ctx sdk.Context,cfg DraftFundingConfig,g Genesis)(NativeFundingPaymentReview,error){
 var empty NativeFundingPaymentReview
 if ctx.ChainID()!=cfg.ChainID||ctx.BlockHeight()<1||len(cfg.Destination)!=20||!validLaunchEvidenceDigest(cfg.GenesisHash){return empty,fmt.Errorf("funding roster context")}
 min,err:=fundingUnits(cfg.Minimum);if err!=nil{return empty,err}
 total:=sdkmath.ZeroInt()
 out:=NativeFundingPaymentReview{IDs:[]string{}}
 for _,row:=range g.DraftFunding{
  a:=row.Allocation
  if a.ChainID!=cfg.ChainID||a.GenesisHash!=cfg.GenesisHash||a.Height>=uint64(ctx.BlockHeight())||a.Destination!=hex.EncodeToString(cfg.Destination){return empty,fmt.Errorf("funding roster identity or height")}
  n,err:=fundingUnits(a.Units);if err!=nil||n.LT(min){return empty,fmt.Errorf("funding roster amount")}
  total,err=total.SafeAdd(n);if err!=nil{return empty,err}
  out.IDs=append(out.IDs,row.ID)
 }
 out.TotalPaid=total.String()
 return out,nil
}
