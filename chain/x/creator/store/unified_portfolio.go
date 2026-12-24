package store

import (
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 "github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

// PreviewPublicPortfolio reconstructs the existing validated portfolio,
// then computes the hypothetical V4 shape for the reviewed public launch.
// It is called by the existing factory admission review. No new index
// is persisted, no state reserved, and no launch or mint is authorized.
func(s Store) PreviewPublicPortfolio(ctx sdk.Context,review PublicCharterReview,intent access.LaunchIntent)(registry.UnifiedPortfolioIndex,error){
 var empty registry.UnifiedPortfolioIndex
 if ctx.BlockHeight()<=0||review.Version!=PublicCharterReviewVersion||review.Height!=ctx.BlockHeight()||
  review.Origin!=intent.Terms.Origin||review.Funding.ID!=intent.FundingRef{
  return empty,fmt.Errorf("public portfolio review mismatch")
 }
 pin,e:=access.LaunchIntentPin(intent);if e!=nil{return empty,e}
 if pin!=review.IntentPin{return empty,fmt.Errorf("public portfolio intent mismatch")}
 g,e:=s.load(ctx);if e!=nil{return empty,e}
 if e=publicNamespaceAvailable(g,intent.Terms.Origin.Project,intent.Terms.Denom);e!=nil{return empty,e}
 if ctx.BlockTime().Unix()<g.Evidence.Now{return empty,fmt.Errorf("stale portfolio context")}
 legacy,e:=g.buildPortfolio();if e!=nil{return empty,e}
 now:=ctx.BlockTime().Unix()
 source,e:=registry.UnifiedPortfolioSourcePin(legacy,now);if e!=nil{return empty,e}
 candidate:=registry.PublicPortfolioSource{Intent:intent,OpenedAt:now,RegisteredHeight:uint64(ctx.BlockHeight()),Controller:review.Origin.Owner,Status:"active"}
 rows:=append(append([]registry.PublicPortfolioSource{},g.PublicCharters...),candidate)
 out,e:=registry.PreviewUnifiedPortfolio(legacy,source,rows,now,uint64(ctx.BlockHeight()));if e!=nil{return empty,e}
 row:=out.Rows[out.ByDenom[intent.Terms.Denom]]
 if row.Charter!=review.Record{return empty,fmt.Errorf("public portfolio charter mismatch")}
 return out,nil
}
