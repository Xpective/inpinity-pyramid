package lock

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// NativeClaimCycleProvenance identifies an opening in the existing Citizen
// history by its exact prefix, not by a mutable journal segment or timestamp
// alone. opening is the one-based odd event number of the deposit. A caller
// must authenticate the complete history and genesis against trusted state.
// This read-only identity grants no refund, maturity or consensus authority.
func NativeClaimCycleProvenance(chainID, genesisHash, owner string, raw []byte, now int64, opening int) (string, error) {
	if len(chainID) == 0 || len(chainID) > 128 || len(genesisHash) != 64 || genesisHash == strings.Repeat("0", 64) || owner == strings.Repeat("0", 40) {
		return "", fmt.Errorf("claim provenance identity")
	}
	genesis, err := hex.DecodeString(genesisHash)
	if err != nil || hex.EncodeToString(genesis) != genesisHash {
		return "", fmt.Errorf("claim provenance genesis")
	}
	h, _, err := NativeHistory(owner, raw, now)
	if err != nil || opening < 1 || opening > len(h.Events) || opening%2 != 1 {
		return "", fmt.Errorf("claim provenance opening")
	}
	encoded, err := json.Marshal(struct {
		ChainID, GenesisHash, Owner string
		Prefix []byte
	}{chainID, genesisHash, owner, raw[:opening*8]})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(append([]byte("inpinity.citizen.claim-provenance.v1\x00"), encoded...))
	return hex.EncodeToString(sum[:]), nil
}
