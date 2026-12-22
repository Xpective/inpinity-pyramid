package keeper

import(
 "fmt"
 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
)

// CompleteRarityReceipts uses the keeper's own committed execution store.
// The candidate recorder currently covers successful single-signer bank
// sends only; this does not assert completeness over unsupported Msg types.
func(k Keeper) CompleteRarityReceipts(ctx sdk.Context,f eligibility.Fund,minimum sdkmath.Int)([]eligibility.Receipt,error){
 if err:=k.checkContext(ctx);err!=nil{return nil,err}
 if f.Root!=k.config.Root{return nil,fmt.Errorf("fund root")}
 return (eligibility.CommittedResolver{Context:ctx,Key:k.key}).CompleteReceipts(f,k.config.Denom,minimum)
}

// ReserveCompleteRarity is the strict batch admission entry point.
// Every canonical eligible owner must submit a detached signed receipt.
// Missing signatures block settlement, never grant a larger share to a
// subset. Collection-window liveness and final budget policy remain open.
func(k Keeper) ReserveCompleteRarity(ctx sdk.Context,score func(sdk.Context,eligibility.Fund)(uint32,error),
 f eligibility.Fund,minimum,budget sdkmath.Int,expiry uint64,claims []eligibility.Signed)error{
 cache,write:=ctx.CacheContext()
 roster,err:=k.CompleteRarityReceipts(cache,f,minimum);if err!=nil{return err}
 if err=eligibility.RequireCompleteClaims(roster,claims);err!=nil{return err}
 resolver:=eligibility.CommittedResolver{Context:cache,Key:k.key,ScoreOf:score}
 if err=k.ReserveRarity(cache,resolver,f,minimum,budget,expiry,claims);err!=nil{return err}
 write();return nil
}
