package keeper

import(
 "fmt"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// BlockSettlement is a bounded diagnostic over the authoritative SDK
// bank and monetary state. No balance or accounting state is modified.
type BlockSettlement struct{
 Height int64
 Ordinal uint64
 Gross,RegularBurned,ExternalBurned,Net,ActualSupply sdkmath.Int
 RarityHeld,RarityReserve sdkmath.Int
}

// VerifyBlockSettlement detects unbooked supply changes, issuance drift,
// an unsettled monetary account or underfunded Rarity reserve. It does
// not reconcile unknown changes into the ledger or prove completeness
// of per-operation records. A compensating unauthorized mint and burn
// can have a zero net delta; universal interception is still required.
// Callers must supply the actual committed or end-block SDK context.
func(k Keeper) VerifyBlockSettlement(ctx sdk.Context)(BlockSettlement,error){
 var out BlockSettlement
 s,err:=k.State(ctx);if err!=nil{return out,err}
 // The initial, pre-emission block is the sole zero-ordinal exception.
 initial:=s.Ordinal==0&&ctx.BlockHeight()==k.config.StartHeight-1&&ctx.BlockHeight()>=1
 if !initial&&!k.currentOrdinal(ctx,s){return out,fmt.Errorf("block settlement ordinal mismatch")}
 if err=k.invariant(ctx,s);err!=nil{return out,err}
 expected:=monetary.Project(s.Ordinal,s.Genesis.BigInt())
 regular:=amount(expected.Burned)
 if !amount(expected.Gross).Equal(s.Gross)||!regular.Add(s.ExternalBurned).Equal(s.Burned){
  return out,fmt.Errorf("block settlement issuance or burn drift")
 }
 held,err:=k.rarityHeld(ctx);if err!=nil{return out,err}
 return BlockSettlement{
  Height:ctx.BlockHeight(),Ordinal:s.Ordinal,Gross:s.Gross,RegularBurned:regular,
  ExternalBurned:s.ExternalBurned,Net:s.Gross.Sub(s.Burned),
  ActualSupply:k.bank.GetSupply(ctx,k.config.Denom).Amount,
  RarityHeld:held,RarityReserve:k.balance(ctx,ModuleName+"_rarity"),
 },nil
}
