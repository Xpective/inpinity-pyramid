package keeper

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

var (
	ErrGenesisAlreadyInitialized = errors.New("pyramid genesis already initialized")
	ErrGenesisNotInitialized     = errors.New("pyramid genesis is not initialized")
	ErrIncompleteGenesisState    = errors.New("pyramid genesis state is incomplete")
)

// InitGenesis validates the complete input before writing canonical data.
// Compressed gzip data is transport-only and is never stored in the keeper.
func (k Keeper) InitGenesis(
	ctx context.Context,
	genState *types.GenesisState,
) error {
	validated, err := types.ValidateGenesisState(genState)
	if err != nil {
		return fmt.Errorf("validate pyramid genesis: %w", err)
	}

	initialized, err := k.isInitialized(ctx)
	if err != nil {
		return err
	}
	if initialized {
		return ErrGenesisAlreadyInitialized
	}

	// All input validation happens before the first write.
	if err := k.PiDigits.Set(ctx, validated.PiDigits); err != nil {
		return fmt.Errorf("store Pi digits: %w", err)
	}
	if err := k.PhiDigits.Set(ctx, validated.PhiDigits); err != nil {
		return fmt.Errorf("store Phi digits: %w", err)
	}
	if err := k.GenesisSlotRoot.Set(ctx, validated.GenesisSlotRoot[:]); err != nil {
		return fmt.Errorf("store genesis slot root: %w", err)
	}
	if err := k.CompleteRows.Set(ctx, validated.CompleteRows); err != nil {
		return fmt.Errorf("store complete rows: %w", err)
	}
	if err := k.SlotCount.Set(ctx, validated.SlotCount); err != nil {
		return fmt.Errorf("store slot count: %w", err)
	}

	return nil
}

// ExportGenesis reconstructs the transport representation from canonical state.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	initialized, err := k.isInitialized(ctx)
	if err != nil {
		return nil, err
	}
	if !initialized {
		return nil, ErrGenesisNotInitialized
	}

	piDigits, err := k.PiDigits.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load Pi digits: %w", err)
	}

	phiDigits, err := k.PhiDigits.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load Phi digits: %w", err)
	}

	root, err := k.GenesisSlotRoot.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load genesis slot root: %w", err)
	}

	rows, err := k.CompleteRows.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load complete rows: %w", err)
	}

	slots, err := k.SlotCount.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load slot count: %w", err)
	}

	piGzip, err := compressDigits(piDigits)
	if err != nil {
		return nil, fmt.Errorf("compress Pi digits: %w", err)
	}

	phiGzip, err := compressDigits(phiDigits)
	if err != nil {
		return nil, fmt.Errorf("compress Phi digits: %w", err)
	}

	piHash := sha256.Sum256(piDigits)
	phiHash := sha256.Sum256(phiDigits)

	genesis := &types.GenesisState{
		SchemaVersion:               1,
		PiIntegerPart:               "3",
		PhiIntegerPart:              "1",
		GenesisCompleteRows:         rows,
		GenesisSlotCount:            slots,
		PiDigitsGzip:                piGzip,
		PhiDigitsGzip:               phiGzip,
		PiDigitsUncompressedLength:  uint64(len(piDigits)),
		PhiDigitsUncompressedLength: uint64(len(phiDigits)),
		PiDigitsSha256:              piHash[:],
		PhiDigitsSha256:             phiHash[:],
		GenesisSlotRoot:             root,
	}

	if _, err := types.ValidateGenesisState(genesis); err != nil {
		return nil, fmt.Errorf("stored pyramid genesis failed validation: %w", err)
	}

	return genesis, nil
}

// isInitialized distinguishes an empty store from a partially written state.
// A partially populated genesis is corruption, not a valid initialized state.
func (k Keeper) isInitialized(ctx context.Context) (bool, error) {
	checks := []struct {
		name string
		has  func(context.Context) (bool, error)
	}{
		{name: "Pi digits", has: k.PiDigits.Has},
		{name: "Phi digits", has: k.PhiDigits.Has},
		{name: "genesis slot root", has: k.GenesisSlotRoot.Has},
		{name: "complete rows", has: k.CompleteRows.Has},
		{name: "slot count", has: k.SlotCount.Has},
	}

	present := 0
	for _, check := range checks {
		exists, err := check.has(ctx)
		if err != nil {
			return false, fmt.Errorf("check Pyramid %s: %w", check.name, err)
		}
		if exists {
			present++
		}
	}

	switch {
	case present == 0:
		return false, nil
	case present == len(checks):
		return true, nil
	default:
		return false, fmt.Errorf(
			"%w: found %d of %d required state entries",
			ErrIncompleteGenesisState,
			present,
			len(checks),
		)
	}
}

func compressDigits(digits []byte) ([]byte, error) {
	var buffer bytes.Buffer

	writer := gzip.NewWriter(&buffer)
	if _, err := writer.Write(digits); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}
