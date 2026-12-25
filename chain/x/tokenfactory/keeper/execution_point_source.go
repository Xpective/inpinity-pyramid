package keeper

import (
	"fmt"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// executionPointSource is read-only. Reconcile the installed legacy
// launch index first, then reconstruct the candidate solely from the
// validated primary receipts. Any installed derived namespace is audited;
// this read does not install or modify it.
// The source pin must be independently anchored to committed state before
// any future upgrade handler uses it.
func (k Keeper) executionPointSource(ctx sdk.Context) (string, map[string]string, error) {
	if _, err := k.auditLaunchRows(ctx); err != nil {
		return "", nil, err
	}
	kv := ctx.KVStore(k.key)
	it := kv.Iterator([]byte("receipt/"), []byte("receipt0"))
	defer it.Close()
	rows := []Receipt{}
	for ; it.Valid(); it.Next() {
		if len(rows) >= LaunchAuditLimit {
			return "", nil, fmt.Errorf("execution source fixture bound")
		}
		r, err := k.Operation(ctx, strings.TrimPrefix(string(it.Key()), "receipt/"))
		if err != nil {
			return "", nil, err
		}
		rows = append(rows, r)
	}
	if err := it.Error(); err != nil && (it.Valid() || err.Error() != "invalid cacheMergeIterator") {
		return "", nil, err
	}
	entries, err := rebuildExecutionPointRows(rows)
	if err != nil {
		return "", nil, err
	}
	pin, err := launchIndexHash("inpinity.tokenfactory.execution-point.source.v1", struct {
		ChainID  string
		Receipts []Receipt
	}{k.chainID, rows})
	return pin, executionPointSnapshot(entries), err
}

// ReviewExecutionPointSource is a detached, deterministic source pin,
// not a consensus proof or a permission to install or migrate anything.
func (k Keeper) ReviewExecutionPointSource(ctx sdk.Context) (string, error) {
	pin, _, err := k.executionPointSource(ctx)
	return pin, err
}
