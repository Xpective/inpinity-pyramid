package keeper

import (
	"strings"
	"testing"
)

func TestExecutionRecoveryCheckpoint(t *testing.T) {
	source := strings.Repeat("a", 64)
	entries, e := rebuildExecutionPointRows([]Receipt{executionFixture("register", "hash1", 2, 0, 0, false), executionFixture("mint", "hash1", 2, 0, 1, true)})
	if e != nil {
		t.Fatal(e)
	}
	rows := executionPointSnapshot(entries)
	baseline, e := executionRecoveryCheckpoint("fixture-1", 8, source, rows)
	if e != nil {
		t.Fatal(e)
	}
	clone := map[string]string{}
	for k, v := range rows {
		clone[k] = v
	}
	actual, e := executionRecoveryCheckpoint("fixture-1", 8, source, clone)
	if e != nil || verifyExecutionRecovery(baseline, actual) != nil {
		t.Fatal(actual, e)
	}
	for _, change := range []func(*ExecutionRecovery){func(r *ExecutionRecovery) { r.ChainID = "other" }, func(r *ExecutionRecovery) { r.Height++ }, func(r *ExecutionRecovery) { r.SourcePin = strings.Repeat("b", 64) }, func(r *ExecutionRecovery) { r.IndexPin = strings.Repeat("c", 64) }, func(r *ExecutionRecovery) { r.Rows++ }} {
		bad := baseline
		change(&bad)
		if verifyExecutionRecovery(baseline, bad) == nil {
			t.Fatal("wrong checkpoint accepted")
		}
	}
	for k, v := range clone {
		if k == executionPointVersion {
			continue
		}
		delete(clone, k)
		bad, e := executionRecoveryCheckpoint("fixture-1", 8, source, clone)
		if e != nil || verifyExecutionRecovery(baseline, bad) == nil {
			t.Fatal("omission accepted")
		}
		clone[k] = v
	}
	delete(clone, executionPointVersion)
	if _, e = executionRecoveryCheckpoint("fixture-1", 8, source, clone); e == nil {
		t.Fatal("missing marker accepted")
	}
}
