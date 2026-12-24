package policy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
)

const (
	LaunchOriginVersion = "inpinity.creator.launch-origin.v1"
	OriginPublic = "public"
	OriginPyramid = "pyramid"
)

var (
	originChainPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
	originOwnerPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)
	originProjectPattern = regexp.MustCompile(`^[a-z][a-z0-9]{2,23}$`)
)

// LaunchOrigin is a proposed identity envelope, not a stored charter or
// proof. The host must reconstruct it from authenticated draft/claim state
// and trusted network identity. At and transaction position refer to the
// original draft (public) or claim (pyramid), not the later launch.
type LaunchOrigin struct {
	Kind, ChainID, GenesisHash, Owner, Project string
	At int64
	Height, TxIndex, MsgIndex uint64
	PyramidRoot string `json:",omitempty"`
	Slot uint64 `json:",omitempty"`
}

func originDigest(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == 32 && hex.EncodeToString(b) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}

// LaunchOriginPin binds a typed origin to a network, original owner,
// project and exact provenance position. A public draft has no Pyramid
// fields. A hash alone does not establish a claim, approval or funding.
func LaunchOriginPin(o LaunchOrigin) (string, error) {
	if !originChainPattern.MatchString(o.ChainID) || !originDigest(o.GenesisHash) ||
		!originOwnerPattern.MatchString(o.Owner) || !originProjectPattern.MatchString(o.Project) ||
		o.At <= 0 || o.Height == 0 {
		return "", fmt.Errorf("invalid launch origin identity")
	}
	switch o.Kind {
	case OriginPublic:
		if o.PyramidRoot != "" || o.Slot != 0 {
			return "", fmt.Errorf("public origin cannot carry a pyramid claim")
		}
	case OriginPyramid:
		if !originDigest(o.PyramidRoot) || o.Slot == 0 || o.Slot > 1000000 {
			return "", fmt.Errorf("invalid pyramid origin reference")
		}
	default:
		return "", fmt.Errorf("unknown launch origin")
	}
	raw, err := json.Marshal(o)
	if err != nil { return "", err }
	h := sha256.Sum256(append([]byte(LaunchOriginVersion+"\x00"), raw...))
	return hex.EncodeToString(h[:]), nil
}

// MatchLaunchOrigin compares a candidate against an independently rebuilt
// origin. The caller must additionally authenticate evidence and admission,
// check current block context, and consume launch authority atomically.
func MatchLaunchOrigin(expected, candidate LaunchOrigin) error {
	a, err := LaunchOriginPin(expected)
	if err != nil { return err }
	b, err := LaunchOriginPin(candidate)
	if err != nil { return err }
	if a != b { return fmt.Errorf("launch origin mismatch") }
	return nil
}
