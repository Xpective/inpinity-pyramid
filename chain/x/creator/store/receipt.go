package store

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
)

// Receipt is an owner attestation, not a consensus or inclusion proof.
// The caller supplies the independently validated Pyramid root.
type Receipt struct {
	Domain, ChainID, Root, Owner string
	SlotID, Row, Position       uint64
	Height, TxIndex, MsgIndex   uint64
}

// ReceiptFor must be called on a committed view. No private key enters the keeper.
func (k Keeper) ReceiptFor(ctx sdk.Context, root []byte, id uint64) (Receipt, error) {
	if len(root) != 32 || ctx.ChainID() == "" || ctx.BlockHeight() <= 0 || id == 0 || id > 1_000_000 {
		return Receipt{}, fmt.Errorf("invalid receipt context")
	}
	g, err := k.Store.load(ctx)
	if err != nil {
		return Receipt{}, err
	}
	for _, tx := range g.Evidence.Transactions {
		if tx.Failed || tx.Height > uint64(ctx.BlockHeight()) {
			continue
		}
		for _, m := range tx.Messages {
			if got, err := m.ID(); err == nil && got == id {
				return Receipt{"inpinity.claim.receipt.v1", ctx.ChainID(), hex.EncodeToString(root), tx.Owner,
					id, m.Row, m.Position, tx.Height, tx.Index, m.Index}, nil
			}
		}
	}
	return Receipt{}, fmt.Errorf("claim absent")
}

func (r Receipt) SignBytes() ([]byte, error) {
	id, err := (claim.Slot{Row: r.Row, Position: r.Position}).ID()
	if err != nil || id != r.SlotID || r.Height == 0 || r.ChainID == "" || r.Domain != "inpinity.claim.receipt.v1" {
		return nil, fmt.Errorf("invalid receipt")
	}
	for _, field := range []struct{ value string; length int }{{r.Root, 32}, {r.Owner, 20}} {
		val, size := field.value, field.length
		raw, err := hex.DecodeString(val)
		if err != nil || len(raw) != size || hex.EncodeToString(raw) != val {
			return nil, fmt.Errorf("invalid receipt encoding")
		}
	}
	return json.Marshal(r)
}

// Verify compares against the expected receipt reconstructed from local state.
func (r Receipt) Verify(expected Receipt, key, sig []byte) bool {
	if r != expected || len(key) != 33 || (key[0] != 2 && key[0] != 3) || len(sig) != 64 {
		return false
	}
	pub := &secp256k1.PubKey{Key: key}
	raw, err := r.SignBytes()
	return err == nil && hex.EncodeToString(pub.Address()) == r.Owner && pub.VerifySignature(raw, sig)
}
