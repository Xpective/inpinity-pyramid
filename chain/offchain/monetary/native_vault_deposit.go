package monetary

import (
	"fmt"
	"strings"
)

// NativeVaultWithdrawal records a committed return of principal to the
// original depositor. Authorization and actual transfers belong to the host.
type NativeVaultWithdrawal struct {
	Pin, Recipient, Units string
}

// ReplayNativeVaultDeposit covers one dedicated deposit account. The caller
// independently pins the original deposit, authenticates the journal prefix
// and verifies recipient credits. Protected allocations and shared pools
// must never be supplied as dedicated accounts. A closed journal is retained.
func ReplayNativeVaultDeposit(deposit NativeCustodyClaim, openingPin, balance string, withdrawals []NativeVaultWithdrawal) ([]NativeCustodyClaim, error) {
	remaining, err := nativeCustodyClaimAmount(deposit)
	if err != nil || deposit.Module != "vault" || !strings.HasPrefix(deposit.ID, "vault/") ||
		deposit.ID == "vault/" || deposit.Owner == deposit.Custody ||
		!validCheckpointHash(openingPin) || withdrawals == nil || len(withdrawals) > 4096 {
		return nil, fmt.Errorf("invalid vault deposit")
	}
	seen := map[string]bool{openingPin: true}
	for i, w := range withdrawals {
		n, err := budgetInt(w.Units)
		if err != nil || n.Sign() <= 0 || n.Cmp(remaining) > 0 ||
			w.Recipient != deposit.Owner || !validCheckpointHash(w.Pin) || seen[w.Pin] {
			return nil, fmt.Errorf("invalid vault withdrawal at %d", i)
		}
		seen[w.Pin] = true
		remaining = budgetSub(remaining, n)
	}
	if remaining.String() != balance {
		return nil, fmt.Errorf("vault principal differs from dedicated balance")
	}
	if remaining.Sign() == 0 {
		return []NativeCustodyClaim{}, nil
	}
	deposit.Units = remaining.String()
	return []NativeCustodyClaim{deposit}, nil
}
