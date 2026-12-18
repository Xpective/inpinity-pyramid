package keeper

import (
	"bytes"
	"context"
	"encoding/binary"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// KnowledgeRecord represents one reviewed receipt and its registration metadata.
type KnowledgeRecord struct {
	Version       uint64
	Height        int64
	Authority     string
	Receipt       string
	ReceiptSHA256 string
}

const maxReceipt = 1024

// registerKnowledge is intentionally internal. A future message server must
// independently authenticate the SDK signer before entering this transition.
func (k Keeper) registerKnowledge(ctx sdk.Context, signer string, expected uint64, receipt []byte) error {
	actor, err := k.checkAuthority(signer)
	if err != nil {
		return err
	}
	if expected != 0 {
		return types.ErrVersionConflict
	}
	if ctx.BlockHeight() < 0 || len(actor) == 0 || len(actor) > 255 || len(receipt) > maxReceipt {
		return types.ErrInvalidInput
	}
	if _, err := commitment.VerifyReceipt(bytes.NewReader(receipt)); err != nil {
		return types.ErrInvalidInput
	}
	cache, write := ctx.CacheContext()
	exists, err := k.knowledge.Has(cache, 1)
	if err != nil {
		return err
	}
	if exists {
		return types.ErrDuplicate
	}
	// Height (big endian), canonical address length, address and exact receipt.
	value := make([]byte, 9, 9+len(actor)+len(receipt))
	binary.BigEndian.PutUint64(value[:8], uint64(ctx.BlockHeight()))
	value[8] = byte(len(actor))
	value = append(value, actor...)
	value = append(value, receipt...)
	if err := k.knowledge.Set(cache, 1, value); err != nil {
		return err
	}
	write()
	return nil
}

// KnowledgeReceipt checks stored bytes again before returning immutable strings.
func (k Keeper) KnowledgeReceipt(ctx context.Context, version uint64) (KnowledgeRecord, error) {
	if version != 1 {
		return KnowledgeRecord{}, types.ErrNotFound
	}
	value, err := k.knowledge.Get(ctx, version)
	if err != nil {
		return KnowledgeRecord{}, err
	}
	if len(value) < 9 || value[8] == 0 {
		return KnowledgeRecord{}, types.ErrInvalidInput
	}
	start := 9 + int(value[8])
	height := int64(binary.BigEndian.Uint64(value[:8]))
	if height < 0 || start >= len(value) || len(value)-start > maxReceipt {
		return KnowledgeRecord{}, types.ErrInvalidInput
	}
	actor := string(value[9:start])
	address, err := k.addressCodec.StringToBytes(actor)
	if err != nil {
		return KnowledgeRecord{}, types.ErrInvalidInput
	}
	canonical, err := k.addressCodec.BytesToString(address)
	if err != nil || actor != canonical {
		return KnowledgeRecord{}, types.ErrInvalidInput
	}
	digest, err := commitment.VerifyReceipt(bytes.NewReader(value[start:]))
	if err != nil {
		return KnowledgeRecord{}, types.ErrInvalidInput
	}
	return KnowledgeRecord{
		Version: version, Height: height, Authority: actor,
		Receipt: string(value[start:]), ReceiptSHA256: digest,
	}, nil
}
