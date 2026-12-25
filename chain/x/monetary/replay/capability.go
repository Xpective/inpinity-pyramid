package replay

import (
	"errors"
	"fmt"
)

// authority is a process-local composition-root identity, never persisted.
// A capability is deliberately not a user signature, governance decision,
// or proof that the supplied source evidence is authentic.
type authority struct{ scope string }

type Capability struct {
	authority    *authority
	module, kind string
}

type Grant struct{ Module, Kind string }

func validGrant(g Grant) bool {
	switch g.Kind {
	case "burn":
		return g.Module == "monetary"
	case "creator-funding":
		return g.Module == "creator"
	case "claim-keeper-close", "claim-journal-close":
		return g.Module == "citizen" || g.Module == "rarity"
	default:
		return false
	}
}

// issueCapabilities is intentionally private. The host composition root
// explicitly selects the allowed pairs once. Unsupported modules, including
// Vault and Liquidity, remain denied until actual owning adapters exist.
func issueCapabilities(scope string, grants []Grant) (*authority, map[Grant]Capability, error) {
	if scope == "" || len(scope) > 128 || len(grants) == 0 || len(grants) > 6 {
		return nil, nil, errors.New("economic capability scope")
	}
	a := &authority{scope: scope}
	out := make(map[Grant]Capability, len(grants))
	for _, g := range grants {
		if !validGrant(g) {
			return nil, nil, fmt.Errorf("unapproved economic capability: %s/%s", g.Module, g.Kind)
		}
		if _, ok := out[g]; ok {
			return nil, nil, errors.New("duplicate economic capability")
		}
		out[g] = Capability{a, g.Module, g.Kind}
	}
	return a, out, nil
}
func verifyCapability(a *authority, cap Capability, module string, record Record) error {
	if a == nil || cap.authority != a || cap.module != module || cap.kind != record.Kind || !validGrant(Grant{module, record.Kind}) {
		return errors.New("economic capability denied")
	}
	_, err := key(record)
	return err
}
