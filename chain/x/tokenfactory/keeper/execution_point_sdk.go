package keeper

import (
	"fmt"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// A validated primary receipt produces at most four derived point rows.
// Keep the original primary audit bound, with a separate derived-key bound.
const executionPointLimit = 4*LaunchAuditLimit + 1

func executionStoreKey(relative string) []byte {
	return []byte(executionPointPrefix + "point/" + relative)
}

func (k Keeper) executionInstalled(ctx sdk.Context) (bool, error) {
	if err := k.checkContext(ctx); err != nil {
		return false, err
	}
	kv := ctx.KVStore(k.key)
	raw := kv.Get([]byte(executionPointPrefix + executionPointVersion))
	if raw != nil {
		if string(raw) != executionPointMarkerValue || string(kv.Get([]byte(launchIndexMarker))) != "1" {
			return false, fmt.Errorf("execution index version mismatch")
		}
		return true, nil
	}
	it := kv.Iterator([]byte(executionPointPrefix), []byte(executionPointEnd))
	defer it.Close()
	if it.Valid() {
		return false, fmt.Errorf("orphan execution index")
	}
	if err := it.Error(); err != nil && err.Error() != "invalid cacheMergeIterator" {
		return false, err
	}
	return false, nil
}

// Explicit disposable-fixture installation only. No production upgrade
// handler, bank mutation, new message route, or genesis change.
func (k Keeper) InstallExecutionPoints(ctx sdk.Context, height int64, expected string) error {
	if height <= 1 || ctx.BlockHeight() != height {
		return fmt.Errorf("execution index transition height")
	}
	cache, publish := ctx.CacheContext()
	installed, err := k.executionInstalled(cache)
	if err != nil {
		return err
	}
	if installed {
		return fmt.Errorf("execution index already installed")
	}
	pin, rows, err := k.executionPointSource(cache)
	if err != nil {
		return err
	}
	if expected != pin || len(rows) > executionPointLimit {
		return fmt.Errorf("execution index source mismatch or bound")
	}
	kv := cache.KVStore(k.key)
	for _, key := range orderedExecutionPointKeys(rows) {
		kv.Set([]byte(executionPointPrefix+key), []byte(rows[key]))
	}
	if err = k.AuditExecutionPoints(cache); err != nil {
		return err
	}
	publish()
	return nil
}

// Explicit installed-index audit. Unlike legacy-compatible AuditLaunchIndex,
// this also rejects removal of the entire derived namespace. Installation
// expectation and committed state still need independent authentication.
func (k Keeper) AuditExecutionPoints(ctx sdk.Context) error {
	installed, err := k.executionInstalled(ctx)
	if err != nil {
		return err
	}
	if !installed {
		return fmt.Errorf("execution index required")
	}
	return k.AuditLaunchIndex(ctx)
}

// Invoked within the same existing cache as record, receipt and bank writes.
func (k Keeper) stageExecutionPoints(ctx sdk.Context, r Receipt) error {
	installed, err := k.executionInstalled(ctx)
	if err != nil || !installed {
		return err
	}
	kv := ctx.KVStore(k.key)
	pending, err := planPersistentExecutionPoints(r, func(key string) (string, bool) {
		value := kv.Get(executionStoreKey(key))
		return string(value), value != nil
	})
	if err != nil {
		return err
	}
	for _, p := range pending {
		kv.Set(executionStoreKey(p.key), []byte(p.value))
	}
	return nil
}

// No history scan on an installed direct lookup. This is a read of trusted
// local state, not an external inclusion proof or proof of absent receipts.
func (k Keeper) reviewExecutionPoint(ctx sdk.Context, relative string) (Receipt, error) {
	installed, err := k.executionInstalled(ctx)
	if err != nil {
		return Receipt{}, err
	}
	if !installed {
		return Receipt{}, fmt.Errorf("execution index required")
	}
	kv := ctx.KVStore(k.key)
	read := func(key string) (string, bool) {
		value := kv.Get(executionStoreKey(key))
		return string(value), value != nil
	}
	id, found := read(relative)
	if !found || !operationPattern.MatchString(id) {
		return Receipt{}, fmt.Errorf("execution point unavailable")
	}
	r, err := k.Operation(ctx, id)
	if err != nil {
		return Receipt{}, err
	}
	if err = verifyExecutionReceiptPoints(r, relative, read); err != nil {
		return Receipt{}, err
	}
	return r, nil
}

func (k Keeper) ReviewExecutionByHash(ctx sdk.Context, hash string, message uint64) (Receipt, error) {
	if !operationPattern.MatchString(hash) || hash == strings.Repeat("0", 64) || message > uint64(1<<63-1) {
		return Receipt{}, fmt.Errorf("invalid execution hash or message")
	}
	return k.reviewExecutionPoint(ctx, fmt.Sprintf("message/hash/%s/%d", hash, message))
}

func (k Keeper) ReviewExecutionAt(ctx sdk.Context, height, tx, message uint64) (Receipt, error) {
	if ctx.BlockHeight() <= 0 || height == 0 || height > uint64(ctx.BlockHeight()) || tx > uint64(1<<63-1) || message > uint64(1<<63-1) {
		return Receipt{}, fmt.Errorf("invalid block execution position")
	}
	return k.reviewExecutionPoint(ctx, fmt.Sprintf("message/block/%d/%d/%d", height, tx, message))
}

// ReviewExecutionRecovery requires an installed index and reconciles every
// derived row before issuing a checkpoint. Retain it outside the database,
// at the same trusted committed height, with the authenticated chain anchor.
func (k Keeper) ReviewExecutionRecovery(ctx sdk.Context) (ExecutionRecovery, error) {
	installed, err := k.executionInstalled(ctx)
	if err != nil {
		return ExecutionRecovery{}, err
	}
	if !installed {
		return ExecutionRecovery{}, fmt.Errorf("execution index required")
	}
	source, rows, err := k.executionPointSource(ctx)
	if err != nil {
		return ExecutionRecovery{}, err
	}
	return executionRecoveryCheckpoint(k.chainID, ctx.BlockHeight(), source, rows)
}

// VerifyExecutionRecovery is read-only. The expected checkpoint must come
// from an independently trusted pre-recovery observation, not the restored DB.
func (k Keeper) VerifyExecutionRecovery(ctx sdk.Context, expected ExecutionRecovery) error {
	actual, err := k.ReviewExecutionRecovery(ctx)
	if err != nil {
		return err
	}
	return verifyExecutionRecovery(expected, actual)
}
