package monetary

import (
	"fmt"
	"strings"
)

// Validate active principal identities separately from total coverage.
// Registered but inactive vaults require the owning escrow keeper.
func reviewPrincipalIsolation(rows []NativeCustodyClaim) error {
	reserved := map[string]bool{}
	for _, c := range rows {
		if c.Module != "citizen" {
			continue
		}
		if len(c.Owner) != 40 || len(c.Custody) != 64 || c.ID != "citizen/"+c.Owner || reserved[c.Custody] {
			return fmt.Errorf("invalid or reused Citizen vault")
		}
		reserved[c.Custody] = true
	}
	for _, c := range rows {
		if c.Module != "citizen" && reserved[c.Custody] {
			return fmt.Errorf("Citizen vault shared with another module")
		}
	}
	return nil
}

// VerifyEconomicCustodyRoster requires all five native reports, including
// explicit empty reports. The caller must supply a checkpoint pin from an
// independently trusted complete inventory. This does not turn a self-
// reported claim list into a proof of keeper completeness.
func VerifyEconomicCustodyRoster(bank EVMNativeSnapshot, id NativeCheckpointIdentity, sources []NativeCustodySource, moduleHash, pin string) (NativeCheckpointReview, error) {
	roster := []string{"citizen", "vault", "rarity", "liquidity", "creator"}
	claims, err := ComposeNativeCustodyReview(bank, id, roster, sources)
	if err != nil {
		return NativeCheckpointReview{}, err
	}
	for _, c := range claims {
		if !strings.HasPrefix(c.ID, c.Module+"/") || len(c.ID) == len(c.Module)+1 {
			return NativeCheckpointReview{}, fmt.Errorf("unscoped economic claim")
		}
	}
	if err = reviewPrincipalIsolation(claims); err != nil {
		return NativeCheckpointReview{}, err
	}
	// Do not retain aliases to a collector's bank map.
	copyBank := EVMNativeSnapshot{Supply: bank.Supply, Balances: make(map[string]string, len(bank.Balances))}
	for addr, units := range bank.Balances {
		copyBank.Balances[addr] = units
	}
	review := NativeCheckpointReview{id, id, NativePrecompileSnapshot{copyBank, claims, moduleHash}}
	if err = VerifyNativeCheckpoint(review, id, pin); err != nil {
		return NativeCheckpointReview{}, err
	}
	return review, nil
}

// ReviewNativePrincipalStep checks adjacent committed states for a single
// exact principal lock (+1), refund (-1), or complete rollback (0).
// Only these fee-free transitions are accepted. No payout authority.
func ReviewNativePrincipalStep(before, after NativeCheckpointReview, beforePin, afterPin string, claim NativeCustodyClaim, direction int) error {
	a, b := before.BankIdentity, after.BankIdentity
	if a.ChainID != b.ChainID || a.GenesisHash != b.GenesisHash || b.StateHeight-1 != a.StateHeight || a.AppHash == b.AppHash {
		return fmt.Errorf("principal checkpoint continuity")
	}
	if err := VerifyNativeCheckpoint(before, a, beforePin); err != nil {
		return err
	}
	if err := VerifyNativeCheckpoint(after, b, afterPin); err != nil {
		return err
	}
	for _, point := range []NativeCheckpointReview{before, after} {
		if err := reviewPrincipalIsolation(point.State.Claims); err != nil {
			return err
		}
	}
	if claim.Module != "citizen" || claim.ID != "citizen/"+claim.Owner {
		return fmt.Errorf("principal identity")
	}
	initial, final := before.State, after.State
	if direction == -1 {
		initial, final = final, initial
	} else if direction != 0 && direction != 1 {
		return fmt.Errorf("principal direction")
	}
	rows := append([]NativeCustodyClaim(nil), initial.Claims...)
	var transfers []EVMNativeTransfer
	if direction != 0 {
		rows = append(rows, claim)
		transfers = append(transfers, EVMNativeTransfer{claim.Owner, claim.Custody, claim.Units})
	} else {
		found := false
		for _, c := range rows {
			if c == claim {
				found = true
			}
		}
		if !found || before.State.ModuleStateHash != after.State.ModuleStateHash {
			return fmt.Errorf("missing retained principal")
		}
	}
	if direction == -1 {
		transfers[0].From, transfers[0].To = claim.Custody, claim.Owner
	}
	if err := ReviewEVMNativeConservation(before.State.Bank, after.State.Bank, transfers); err != nil {
		return err
	}
	index, err := NewNativeCustodyReviewIndex(final.Bank, rows)
	if err != nil {
		return err
	}
	return index.Reconcile(final.Bank, final.Claims)
}
