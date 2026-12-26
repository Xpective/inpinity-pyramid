package keeper

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// CitizenEconomicReview is the read-only existing escrow keeper review.
// The host supplies the actual owning keeper and a trusted committed
// context. No new bank capability or module registration is introduced.
type CitizenEconomicReview interface {
	ReviewEconomicCustody(sdk.Context, monetary.NativeCheckpointIdentity, monetary.EVMNativeSnapshot, []monetary.NativeCustodySource, string, string) (monetary.NativeCheckpointReview, error)
}

// ReviewEconomicCustodyWithRarity adds an exact Rarity keeper comparison
// to the existing Citizen/roster gate. Creator, Vault and Liquidity
// reports still require independent owning-source authentication.
// The supplied AppHash and bank snapshot must be authenticated upstream.
func (k Keeper) ReviewEconomicCustodyWithRarity(ctx sdk.Context, citizen CitizenEconomicReview, id monetary.NativeCheckpointIdentity, bank monetary.EVMNativeSnapshot, sources []monetary.NativeCustodySource, moduleHash, pin string) (monetary.NativeCheckpointReview, error) {
	var empty monetary.NativeCheckpointReview
	if citizen == nil || ctx.ChainID() != id.ChainID || ctx.BlockHeight() != id.StateHeight {
		return empty, fmt.Errorf("economic custody context")
	}
	review, err := citizen.ReviewEconomicCustody(ctx, id, bank, sources, moduleHash, pin)
	if err != nil {
		return empty, err
	}
	if err := k.VerifyRarityCustodyAt(ctx, id, review, pin); err != nil {
		return empty, err
	}
	return review, nil
}

// VerifyRarityCustodyAt compares every reported Rarity obligation with
// the actual owning store, including expired but not yet released funds.
// The host must authenticate the committed root and bank inventory;
// a valid pin alone does not establish finality or other source coverage.
func (k Keeper) VerifyRarityCustodyAt(ctx sdk.Context, id monetary.NativeCheckpointIdentity, review monetary.NativeCheckpointReview, pin string) error {
	if ctx.ChainID() != id.ChainID || ctx.BlockHeight() != id.StateHeight {
		return fmt.Errorf("Rarity custody context")
	}
	if err := monetary.VerifyNativeCheckpoint(review, id, pin); err != nil {
		return err
	}
	actual, err := k.ReviewRarityLiabilities(ctx)
	if err != nil {
		return err
	}
	reported := make(map[string]monetary.NativeCustodyClaim)
	for _, c := range review.State.Claims {
		if c.Module == "rarity" {
			reported[c.ID] = c
		}
	}
	if len(actual) != len(reported) {
		return fmt.Errorf("incomplete Rarity claim roster")
	}
	for _, c := range actual {
		if expected, ok := reported[c.ID]; !ok || expected != c {
			return fmt.Errorf("Rarity claim differs from keeper")
		}
		delete(reported, c.ID)
	}
	return nil
}

// KnownEconomicCustodyReview distinguishes checked owning stores from
// unavailable liability sources. An empty unverified report is not a
// statement of zero liabilities. Never use this as a production approval.
type KnownEconomicCustodyReview struct {
	Checkpoint monetary.NativeCheckpointReview
	VerifiedModules, UnverifiedModules []string
}

// ReviewKnownEconomicCustody is deliberately narrower than the generic
// five-source composition. The three remaining sources may not assert
// native claims until real owning-source readers exist. Settled Creator
// funding is a past payment, Vault earmarks are not owner entitlements,
// and LP voucher balances are not native liabilities.
func (k Keeper) ReviewKnownEconomicCustody(ctx sdk.Context, citizen CitizenEconomicReview, id monetary.NativeCheckpointIdentity, bank monetary.EVMNativeSnapshot, sources []monetary.NativeCustodySource, moduleHash, pin string) (KnownEconomicCustodyReview, error) {
	var empty KnownEconomicCustodyReview
	if len(sources) != 5 {
		return empty, fmt.Errorf("known custody roster scope")
	}
	for _, source := range sources {
		switch source.Module {
		case "citizen", "rarity":
		case "creator", "vault", "liquidity":
			if len(source.Claims) != 0 {
				return empty, fmt.Errorf("unverified native liability source: %s", source.Module)
			}
		default:
			return empty, fmt.Errorf("unknown economic liability source")
		}
	}
	review, err := k.ReviewEconomicCustodyWithRarity(ctx, citizen, id, bank, sources, moduleHash, pin)
	if err != nil {
		return empty, err
	}
	return KnownEconomicCustodyReview{Checkpoint: review,
		VerifiedModules: []string{"citizen", "rarity"},
		UnverifiedModules: []string{"creator", "liquidity", "vault"}}, nil
}


// NativeOwningSourceReader must be supplied by the actual owning module,
// not an RPC collector or a stub that returns an empty list. The trusted
// composition root is responsible for binding each owning keeper.
type NativeOwningSourceReader interface {
 ReviewNativeOwningSource(sdk.Context, monetary.NativeCheckpointIdentity) (monetary.NativeCustodySource,error)
}

type AdditionalNativeOwningSources struct{
 Creator,Vault,Liquidity NativeOwningSourceReader
}

// ReviewAllNativeOwningCustody is a fail-closed composition boundary.
// The additional three owning readers must exist and independently
// enumerate exactly the claims in the pinned report. This API does not
// install those readers, authenticate arbitrary implementations, infer
// claims from historical funding, or grant any bank permissions.
func(k Keeper) ReviewAllNativeOwningCustody(ctx sdk.Context,citizen CitizenEconomicReview,id monetary.NativeCheckpointIdentity,bank monetary.EVMNativeSnapshot,sources []monetary.NativeCustodySource,moduleHash,pin string,owners AdditionalNativeOwningSources)(monetary.NativeCheckpointReview,error){
 var empty monetary.NativeCheckpointReview
 if len(sources)!=5||ctx.ChainID()!=id.ChainID||ctx.BlockHeight()!=id.StateHeight{return empty,fmt.Errorf("full custody scope")}
 expected:=[]struct{name string;reader NativeOwningSourceReader}{
  {"creator",owners.Creator},{"vault",owners.Vault},{"liquidity",owners.Liquidity},
 }
 // Reject missing modules before performing any expensive reads.
 for _,source:=range expected{if source.reader==nil{return empty,fmt.Errorf("missing owning liability reader: %s",source.name)}}
 review,err:=k.ReviewEconomicCustodyWithRarity(ctx,citizen,id,bank,sources,moduleHash,pin);if err!=nil{return empty,err}
 for _,source:=range expected{
  actual,err:=source.reader.ReviewNativeOwningSource(ctx,id);if err!=nil{return empty,err}
  if err:=matchNativeOwningClaims(review,id,source.name,actual);err!=nil{return empty,err}
 }
 return review,nil
}

func matchNativeOwningClaims(review monetary.NativeCheckpointReview, id monetary.NativeCheckpointIdentity, name string, actual monetary.NativeCustodySource) error {
	if actual.Identity != id || actual.Module != name || len(actual.Claims) > 100000 {
		return fmt.Errorf("owning liability scope: %s", name)
	}
	reported := make(map[string]monetary.NativeCustodyClaim)
	for _, c := range review.State.Claims {
		if c.Module == name {
			reported[c.ID] = c
		}
	}
	if len(actual.Claims) != len(reported) {
		return fmt.Errorf("incomplete owning liability roster: %s", name)
	}
	for _, c := range actual.Claims {
		if v, ok := reported[c.ID]; !ok || v != c {
			return fmt.Errorf("owning liability mismatch: %s", name)
		}
		delete(reported, c.ID)
	}
	return nil
}

// NativeHybridOwningReader re-derives the complete private liquidity book
// and bank inventory at the caller's independently authenticated root.
// It cannot attest LP locks, Creator rights or Vault entitlements.
type NativeHybridOwningReader struct {
	Bank NativeBankEvidence
	Row MonetaryStateValue
	Policy monetary.LiquidityPolicyManifest
	PolicyPin string
	Accounts monetary.NativeVaultAccounts
	Ordinal uint64
}

func (r NativeHybridOwningReader) read(ctx sdk.Context, id monetary.NativeCheckpointIdentity) (NativeHybridMembershipReview, error) {
	if ctx.ChainID() != id.ChainID || ctx.BlockHeight() != id.StateHeight {
		return NativeHybridMembershipReview{}, fmt.Errorf("liquidity owning context")
	}
	return VerifyNativeHybridOwnerMembership(id, r.Bank, r.Row, r.Policy, r.PolicyPin, r.Accounts, r.Ordinal)
}

func (r NativeHybridOwningReader) ReviewNativeOwningSource(ctx sdk.Context, id monetary.NativeCheckpointIdentity) (monetary.NativeCustodySource, error) {
	review, err := r.read(ctx, id)
	if err != nil {
		return monetary.NativeCustodySource{}, err
	}
	return review.Liquidity, nil
}

var _ NativeOwningSourceReader = NativeHybridOwningReader{}

// ReviewEconomicCustodyWithLiquidity uses the proven bank snapshot directly.
// The host must supply Citizen and Rarity keepers from that same committed
// SDK view. Unknown sources remain explicit even with empty placeholders.
func (k Keeper) ReviewEconomicCustodyWithLiquidity(ctx sdk.Context, citizen CitizenEconomicReview,
	id monetary.NativeCheckpointIdentity, sources []monetary.NativeCustodySource,
	moduleHash, pin string, reader NativeHybridOwningReader) (KnownEconomicCustodyReview, error) {
	var empty KnownEconomicCustodyReview
	if len(sources) != 5 {
		return empty, fmt.Errorf("liquidity custody roster")
	}
	for _, source := range sources {
		if (source.Module == "creator" || source.Module == "vault") && len(source.Claims) != 0 {
			return empty, fmt.Errorf("unverified native liability source: %s", source.Module)
		}
	}
	owned, err := reader.read(ctx, id)
	if err != nil {
		return empty, err
	}
	bank := owned.Checkpoint.State.Bank
	rows, err := monetary.ComposeNativeCustodyReview(bank, id,
		[]string{"citizen", "rarity", "creator", "liquidity", "vault"}, sources)
	if err != nil {
		return empty, err
	}
	claims := make(map[string]monetary.NativeCustodyClaim)
	for _, c := range rows {
		if c.Module == "liquidity" {
			claims[c.ID] = c
		}
	}
	if len(claims) != len(owned.Liquidity.Claims) {
		return empty, fmt.Errorf("incomplete liquidity claim roster")
	}
	for _, c := range owned.Liquidity.Claims {
		if got, ok := claims[c.ID]; !ok || got != c {
			return empty, fmt.Errorf("liquidity claim mismatch")
		}
		delete(claims, c.ID)
	}
	full := owned.Checkpoint
	full.State.Claims, full.State.ModuleStateHash = rows, moduleHash
	if _, err := monetary.ReviewNativeVaultCustody(full, pin, reader.Policy, reader.PolicyPin,
		reader.Accounts, owned.State.Funding, reader.Ordinal); err != nil {
		return empty, err
	}
	review, err := k.ReviewEconomicCustodyWithRarity(ctx, citizen, id, bank, sources, moduleHash, pin)
	if err != nil {
		return empty, err
	}
	return KnownEconomicCustodyReview{Checkpoint: review,
		VerifiedModules: []string{"citizen", "rarity", "liquidity"},
		UnverifiedModules: []string{"creator", "vault"}}, nil
}
