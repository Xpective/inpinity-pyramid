package keeper

import (
	"bytes"
	"context"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/merkle"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

// ReadSlotSnapshot reads one SDK query context. No network, cache, or writes.
func (k Keeper) ReadSlotSnapshot(ctx context.Context) (types.SlotSnapshot, error) {
	var out types.SlotSnapshot
	ok, err := k.isInitialized(ctx)
	if err != nil {
		return out, err
	}
	if !ok {
		return out, ErrGenesisNotInitialized
	}
	out.Rows, err = k.CompleteRows.Get(ctx)
	if err != nil {
		return out, err
	}
	out.Count, err = k.SlotCount.Get(ctx)
	if err != nil {
		return out, err
	}
	if out.Count == 0 || out.Count > merkle.MaxProofSlots {
		return out, fmt.Errorf("unsupported proof profile")
	}
	root, err := k.GenesisSlotRoot.Get(ctx)
	if err != nil {
		return out, err
	}
	if len(root) != len(out.Root) {
		return out, fmt.Errorf("invalid canonical root length")
	}
	copy(out.Root[:], root)
	out.Pi, err = k.PiDigits.Get(ctx)
	if err != nil {
		return out, err
	}
	out.Phi, err = k.PhiDigits.Get(ctx)
	if err != nil {
		return out, err
	}
	out.Pi, out.Phi = bytes.Clone(out.Pi), bytes.Clone(out.Phi)
	return out, nil
}
