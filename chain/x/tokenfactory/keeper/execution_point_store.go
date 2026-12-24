package keeper

import (
	"fmt"
	"sort"
)

// Same point derivation as the existing full historical audit. Only this
// narrow derived namespace is proposed for the native fixture. The detached
// upgrade/journal study is not installed by this implementation.
const executionPointPrefix = "execution-index/v1/"
const executionPointEnd = "execution-index/v10"
const executionPointVersion = "version"
const executionPointMarkerValue = "1"

// Full rebuild never trusts existing point keys. Callers must supply every
// validated primary receipt, including explicitly unpositioned legacy rows.
func rebuildExecutionPointRows(receipts []Receipt) (map[string]string, error) {
	g := newGlobalExecutionPositions()
	seen := map[string]bool{}
	for _, r := range receipts {
		if r.Operation == "" || seen[r.Operation] {
			return nil, fmt.Errorf("invalid or duplicate primary operation")
		}
		seen[r.Operation] = true
		if err := g.observe(r); err != nil {
			return nil, err
		}
	}
	return g.entries, nil
}

func executionPointSnapshot(entries map[string]string) map[string]string {
	out := map[string]string{executionPointVersion: executionPointMarkerValue}
	for k, v := range entries {
		out["point/"+k] = v
	}
	return out
}

func verifyExecutionPointRows(expected, actual map[string]string) error {
	if len(expected) != len(actual) {
		return fmt.Errorf("execution index key count mismatch")
	}
	for k, v := range expected {
		if got, ok := actual[k]; !ok || got != v {
			return fmt.Errorf("execution index value mismatch")
		}
	}
	return nil
}

func orderedExecutionPointKeys(rows map[string]string) []string {
	keys := make([]string, 0, len(rows))
	for k := range rows {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
