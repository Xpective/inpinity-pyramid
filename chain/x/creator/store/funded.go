package store

import (
	"encoding/hex"
	"fmt"
	"slices"

	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
 factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

// ClaimFundedBlock joins the two fixture stores in a single SDK cache.
// Recheck the bank on every batch, including previously seen signers.
func (k Keeper) ClaimFundedBlock(ctx sdk.Context, deposits escrow.Keeper, batch []SignedClaim) error {
	if len(batch) == 0 || len(batch) > MaxClaimsPerBlock {
		return fmt.Errorf("invalid funded claim count")
	}
	cache, publish := ctx.CacheContext()
	g, err := k.Store.load(cache)
	if err != nil {
		return err
	}
	if g.Evidence.Locks == nil {
		g.Evidence.Locks = make(map[string]lock.History)
	}
	for _, item := range batch {
		if len(item.PublicKey) != 33 {
			return fmt.Errorf("invalid public key length")
		}
		pub := &secp256k1.PubKey{Key: item.PublicKey}
		h, err := deposits.Eligible(cache, sdk.AccAddress(pub.Address()))
		if err != nil {
			return err
		}
		if old, found := g.Evidence.Locks[h.Owner]; found && !extends(old, h) {
			return fmt.Errorf("conflicting citizen history")
		}
		g.Evidence.Locks[h.Owner] = h
		g.Evidence.Now = max(g.Evidence.Now, h.Events[len(h.Events)-1].At)
	}
	// The deposit can be newer than the previous creator snapshot.
	if ctx.BlockTime().Unix() <= g.Evidence.Now {
		return fmt.Errorf("non-increasing claim time")
	}
	if err := k.Store.save(cache, g); err != nil {
		return err
	}
	if err := k.ClaimBlock(cache, batch); err != nil {
		return err
	}
	publish()
	return nil
}

func extends(old, h lock.History) bool {
	return old.Budget == h.Budget && old.Owner == h.Owner && len(old.Events) <= len(h.Events) &&
		slices.Equal(old.Events, h.Events[:len(old.Events)])
}

// ClaimFromSDK uses the owner authenticated by the SDK ante handler.
// Preserve absolute transaction and message positions, including gaps.
func (k Keeper) ClaimFromSDK(ctx sdk.Context, deposits escrow.Keeper, owner sdk.AccAddress, slot claim.Slot) error {
	if ctx.BlockHeight() <= 0 || ctx.TxIndex() < 0 || ctx.MsgIndex() < 0 {
		return fmt.Errorf("invalid claim height")
	}
	h, err := deposits.Eligible(ctx, owner)
	if err != nil {
		return err
	}
	cache, publish := ctx.CacheContext()
	g, err := k.Store.load(cache)
	if err != nil {
		return err
	}
	if g.Evidence.Locks == nil {
		g.Evidence.Locks = make(map[string]lock.History)
	}
	if old, ok := g.Evidence.Locks[h.Owner]; ok && !extends(old, h) {
		return fmt.Errorf("conflicting citizen history")
	}
	g.Evidence.Locks[h.Owner] = h
	tx := registry.ClaimTx{Owner: h.Owner, Time: ctx.BlockTime().Unix(), Height: uint64(ctx.BlockHeight()),
		Index: uint64(ctx.TxIndex()), Messages: []claim.Message{{Slot: slot, Index: uint64(ctx.MsgIndex())}}}
	if tx.Time < g.Evidence.Now {
		return fmt.Errorf("retroactive claim")
	}
	if err := checkBlock(g.Evidence.Transactions, tx); err != nil {
		return err
	}
	g.Evidence.Now = tx.Time
	g.Evidence.Transactions = append(g.Evidence.Transactions, tx)
	if err := k.Store.save(cache, g); err != nil {
		return err
	}
	publish()
	return nil
}

// Only successful claims consume capacity. SDK rollback discards staged entries.
func checkBlock(history []registry.ClaimTx, next registry.ClaimTx) error {
	count, recent := 0, 0
	for i := len(history) - 1; i >= 0; i-- {
		tx := history[i]
		if tx.Height > next.Height {
			return fmt.Errorf("retroactive block")
		}
		if next.Height-tx.Height >= ClaimWindow {
			break
		}
		if tx.Failed || len(tx.Messages) == 0 {
			continue
		}
		if tx.Owner == next.Owner {
			if tx.Height == next.Height {
				return fmt.Errorf("one claim per account per block")
			}
			recent += len(tx.Messages)
			if recent >= MaxClaimsPerWindow {
				return fmt.Errorf("account claim window limit")
			}
		}
		if tx.Height != next.Height {
			continue
		}
		count += len(tx.Messages)
		if count >= MaxClaimsPerBlock {
			return fmt.Errorf("claim limit reached")
		}
	}
	return nil
}

// ReleaseFromSDK prevents a later withdrawal in the same second from
// invalidating an earlier claim during timestamp-based lock replay.
func (k Keeper) ReleaseFromSDK(ctx sdk.Context, deposits escrow.Keeper, owner sdk.AccAddress) error {
	g, err := k.Store.load(ctx)
	if err != nil {
		return err
	}
	id := hex.EncodeToString(owner)
	for _, tx := range g.Evidence.Transactions {
		if tx.Owner == id && !tx.Failed && len(tx.Messages) > 0 && tx.Time >= ctx.BlockTime().Unix() {
			return fmt.Errorf("release must follow claim second")
		}
	}
	// HistoricalContext evaluates all lock events at a timestamp before
	// project openings. A refund at that same timestamp would invalidate
	// the original charter on the next history refresh.
	for _, p := range g.Registry.Projects {
		if p.Charter.Creator == id && p.OpenedAt >= ctx.BlockTime().Unix() {
			return fmt.Errorf("release must follow project opening second")
		}
	}
	for _, event := range g.Actions {
		if event.Bound != nil && event.Bound.Charter.Creator == id && event.Bound.OpenedAt >= ctx.BlockTime().Unix() {
			return fmt.Errorf("release must follow project opening second")
		}
	}
	return deposits.Release(ctx, owner)
}

// OpenProjectRequest contains no caller-provided lock evidence, owner or
// timestamp. The host MUST supply an SDK-authenticated owner. The root
// is an explicit client commitment to the immutable fixture asset root.
type OpenProjectRequest struct {
 Root, Name, Creator, Cap string
 Slot uint64
 Decimals uint8
}

// OpenProjectFromSDK joins the existing charter reservation and binding
// in one cache. The existing registry remains the sole state owner.
// This is an isolated fixture bridge, not a production Msg or bank mint.
// Actual denomination availability is checked by the later TokenFactory.
func(k Keeper) OpenProjectFromSDK(ctx sdk.Context,deposits escrow.Keeper,owner sdk.AccAddress,req OpenProjectRequest)error{
 if len(owner)!=20||ctx.ChainID()==""||ctx.BlockHeight()<=0||ctx.TxIndex()<0||ctx.MsgIndex()<0||req.Root!=AssetRoot||!handle.MatchString(req.Name)||!handle.MatchString(req.Creator){
  return fmt.Errorf("invalid funded project request")
 }
 cache,publish:=ctx.CacheContext()
 h,e:=deposits.Eligible(cache,owner);if e!=nil{return e}
 id:=hex.EncodeToString(owner)
 if h.Owner!=id{return fmt.Errorf("funded project owner mismatch")}
 g,e:=k.Store.load(cache);if e!=nil{return e}
 at:=cache.BlockTime().Unix()
 if at<g.Evidence.Now{return fmt.Errorf("retroactive project opening")}
 old,ok:=g.Evidence.Locks[id]
 if !ok||!extends(old,h){return fmt.Errorf("missing or conflicting claim lock history")}
 g.Evidence.Locks[id]=h
 g.Evidence.Now=at
 g.Registry,e=registry.OpenFromHistory(g.Evidence,g.Registry,[]registry.Request{{Caller:id,Slot:req.Slot,Name:req.Name,Cap:req.Cap,Decimals:req.Decimals}})
 if e!=nil{return e}
 if e=k.Store.save(cache,g);e!=nil{return e}
 denom,e:=factory.Denom(id,req.Name);if e!=nil{return e}
 if e=k.Store.Manage(cache,owner,ProjectAction{Kind:"bind",Project:req.Name,Creator:req.Creator,Denom:denom});e!=nil{return e}
 publish();return nil
}


// ManageFundedProjectFromSDK is the narrow signed lifecycle fixture bridge.
// The host authenticates the actor. Opening/resuming economic activity
// requires current native Citizen coverage and the original controller.
// Protective pause/archive remain available even after refund.
// This does not grant mint permission or approve a public token launch.
func(k Keeper) ManageFundedProjectFromSDK(ctx sdk.Context,deposits escrow.Keeper,actor sdk.AccAddress,project,kind string)error{
 if len(actor)!=20||ctx.ChainID()==""||ctx.BlockHeight()<=0||ctx.TxIndex()<0||ctx.MsgIndex()<0||!handle.MatchString(project){return fmt.Errorf("invalid project lifecycle context")}
 cache,publish:=ctx.CacheContext()
 switch kind{
 case "activate","resume":
  if deposits.Key==nil||deposits.Key.Name()!=escrow.NativeFixtureStore{return fmt.Errorf("native citizen fixture required")}
  h,e:=deposits.Eligible(cache,actor);if e!=nil{return e}
  v,e:=k.Store.Project(cache,project);if e!=nil{return e}
  id:=hex.EncodeToString(actor)
  if h.Owner!=id||v.Controller!=id||v.Project.Charter.Creator!=id||v.Nominee!=""{return fmt.Errorf("original funded controller required")}
  g,e:=k.Store.load(cache);if e!=nil{return e}
  old,ok:=g.Evidence.Locks[id];if !ok||!extends(old,h)||cache.BlockTime().Unix()<g.Evidence.Now{return fmt.Errorf("conflicting lifecycle evidence")}
  g.Evidence.Locks[id]=h;g.Evidence.Now=cache.BlockTime().Unix()
  if e=k.Store.save(cache,g);e!=nil{return e}
 case "pause","archive":
 default:return fmt.Errorf("unsupported signed lifecycle action")
 }
 if e:=k.Store.Manage(cache,actor,ProjectAction{Kind:kind,Project:project});e!=nil{return e}
 publish();return nil
}
