package store

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

// Keeper handles one ordered batch per claiming block in the isolated model.
// The host supplies the SDK context. This is not an SDK Msg or an ante handler.
type Keeper struct {
	Store Store
}

const (
	MaxClaimsPerBlock  = 16
	ClaimWindow        = 10
	MaxClaimsPerWindow = 3
)

type SignedClaim struct {
	Slot      claim.Slot
	PublicKey []byte
	Signature []byte
}

// ClaimBytes binds authorization to one network, height and Genesis slot.
// Field order and JSON encoding are part of the fixture contract.
func ClaimBytes(network string, height int64, slot claim.Slot) ([]byte, error) {
	id, err := slot.ID()
	if err != nil {
		return nil, err
	}
	if network == "" || height <= 0 {
		return nil, fmt.Errorf("invalid claim domain")
	}
	return json.Marshal(struct {
		Domain, Network string
		Height          int64
		Slot            uint64
	}{"inpinity.creator.fixture.v1", network, height, id})
}

func (k Keeper) ClaimBlock(ctx sdk.Context, batch []SignedClaim) error {
	if len(batch) == 0 || len(batch) > MaxClaimsPerBlock {
		return fmt.Errorf("invalid claim count")
	}
	height, now := ctx.BlockHeight(), ctx.BlockTime().Unix()
	g, err := k.Store.load(ctx)
	if err != nil {
		return err
	}
	seen := make(map[string]bool)
	txs := make([]registry.ClaimTx, len(batch))
	for i, item := range batch {
		msg, err := ClaimBytes(ctx.ChainID(), height, item.Slot)
		if err != nil {
			return err
		}
		if len(item.PublicKey) != 33 || (item.PublicKey[0] != 2 && item.PublicKey[0] != 3) || len(item.Signature) != 64 {
			return fmt.Errorf("invalid claim encoding at %d", i)
		}
		pub := &secp256k1.PubKey{Key: item.PublicKey}
		if !pub.VerifySignature(msg, item.Signature) {
			return fmt.Errorf("invalid claim signature at %d", i)
		}
		owner := hex.EncodeToString(pub.Address())
		if seen[owner] {
			return fmt.Errorf("one claim per account per block")
		}
		seen[owner] = true
		txs[i] = registry.ClaimTx{
			Owner: owner, Height: uint64(height), Time: now, Index: uint64(i),
			Messages: []claim.Message{{Slot: item.Slot}},
		}
		if err := checkBlock(g.Evidence.Transactions, txs[i]); err != nil {
			return err
		}
	}
	return k.Store.Apply(ctx, now, txs, nil)
}
