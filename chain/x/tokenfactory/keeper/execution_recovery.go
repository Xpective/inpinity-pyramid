package keeper

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// ExecutionRecovery is a read-only checkpoint of an independently reconciled
// fixture namespace. It must be retained outside the recovered database.
// This is not a consensus state root or a light-client proof.
type ExecutionRecovery struct {
	ChainID             string
	Height              int64
	SourcePin, IndexPin string
	Rows                int
}

func executionRecoveryHash(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(append([]byte("inpinity.tokenfactory.execution.recovery.v1\x00"), raw...))
	return hex.EncodeToString(h[:]), nil
}

func executionRecoveryCheckpoint(chain string, height int64, source string, rows map[string]string) (ExecutionRecovery, error) {
	empty := ExecutionRecovery{}
	raw, err := hex.DecodeString(source)
	if chain == "" || len(chain) > 128 || height < 1 || err != nil || len(raw) != 32 || hex.EncodeToString(raw) != source || source == fmt.Sprintf("%064x", 0) || rows[executionPointVersion] != executionPointMarkerValue {
		return empty, fmt.Errorf("invalid execution recovery identity")
	}
	type point struct{ Key, Value string }
	ordered := make([]point, 0, len(rows))
	for _, key := range orderedExecutionPointKeys(rows) {
		ordered = append(ordered, point{key, rows[key]})
	}
	pin, err := executionRecoveryHash(ordered)
	if err != nil {
		return empty, err
	}
	return ExecutionRecovery{chain, height, source, pin, len(rows)}, nil
}

func verifyExecutionRecovery(expected, actual ExecutionRecovery) error {
	if expected != actual {
		return fmt.Errorf("execution recovery checkpoint mismatch")
	}
	return nil
}
