package monetary

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
)

// CreatorClaimEvent belongs to a dedicated, prefunded review account.
// The host authenticates the funding, operation pins and committed journal.
// Historical draft payments are never a source of opening entitlements.
type CreatorClaimEvent struct {
	Kind, Pin, Units string
	Claim NativeCustodyClaim // exact outstanding claim before payment or release
}

// ReplayCreatorClaims reconstructs the complete open roster from a bounded
// journal. A release cancels only the unpaid remainder, leaving funds in
// custody. A settlement requires a separate atomic transfer to Claim.Owner.
// The host must verify transfer destinations and retain the committed prefix.
func ReplayCreatorClaims(custody, funded, balance string, events []CreatorClaimEvent) ([]NativeCustodyClaim, error) {
	cash, err := budgetInt(funded)
	if err != nil || cash.Sign() <= 0 || !evmNativeAddress.MatchString(custody) ||
		custody == strings.Repeat("0", len(custody)) || events == nil || len(events) > 4096 {
		return nil, fmt.Errorf("creator journal scope")
	}
	owed := new(big.Int)
	used := make(map[string]bool)
	opened := make(map[string]bool)
	active := make(map[string]NativeCustodyClaim)
	for i, event := range events {
		c := event.Claim
		amount, err := nativeCustodyClaimAmount(c)
		if err != nil || c.Module != "creator" || c.Custody != custody || c.Owner == custody ||
			!strings.HasPrefix(c.ID, "creator/") || c.ID == "creator/" ||
			!validCheckpointHash(event.Pin) || used[event.Pin] {
			return nil, fmt.Errorf("creator event identity at %d", i)
		}
		used[event.Pin] = true
		n, err := budgetInt(event.Units)
		if err != nil || n.Sign() <= 0 || n.Cmp(amount) > 0 {
			return nil, fmt.Errorf("creator amount at %d", i)
		}
		switch event.Kind {
		case "open":
			if opened[c.ID] || event.Units != c.Units || owed.Add(owed, n).Cmp(cash) > 0 {
				return nil, fmt.Errorf("creator duplicate or uncovered claim at %d", i)
			}
			opened[c.ID] = true
			active[c.ID] = c
		case "settle", "release":
			if prior, ok := active[c.ID]; !ok || prior != c ||
				(event.Kind == "release" && event.Units != c.Units) {
				return nil, fmt.Errorf("creator prior claim at %d", i)
			}
			if event.Kind == "settle" {
				cash.Sub(cash, n)
			}
			owed.Sub(owed, n)
			delete(active, c.ID)
			if n.Cmp(amount) < 0 {
				c.Units = new(big.Int).Sub(amount, n).String()
				active[c.ID] = c
			}
		default:
			return nil, fmt.Errorf("creator event kind at %d", i)
		}
	}
	if cash.String() != balance {
		return nil, fmt.Errorf("creator bank mismatch")
	}
	out := make([]NativeCustodyClaim, 0, len(active))
	for _, c := range active {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
