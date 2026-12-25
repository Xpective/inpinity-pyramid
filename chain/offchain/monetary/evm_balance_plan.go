package monetary

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
)

// EVMNativeBalanceChange is a trusted snapshot of one touched account and
// its proposed final TOTAL bank balance (including locked funds). This is not
// an authorization: a caller must independently verify the VM effects and
// read all before/locked/protected fields from the authoritative bank state.
type EVMNativeBalanceChange struct {
	Address, Before, After, Locked string
	Protected                      bool
}

// PlanEVMNativeBalanceChanges is a deterministic, no-mint/no-burn test
// profile. It converts the final net deltas into ordinary bank transfers.
// This does not reproduce EVM call order, events, fees or precompile effects.
// Apply only in one unpublished SDK cache, verify all actual final balances
// and supply, and discard that cache on any failure. No runtime is wired here.
func PlanEVMNativeBalanceChanges(changes []EVMNativeBalanceChange) ([]EVMNativeTransfer, error) {
	if len(changes) > 256 {
		return nil, fmt.Errorf("native balance plan bound")
	}
	type delta struct {
		address string
		amount  *big.Int
	}
	var debit, credit []delta
	seen := map[string]bool{}
	debits, credits := new(big.Int), new(big.Int)
	for _, r := range changes {
		if !evmNativeAddress.MatchString(r.Address) || r.Address == strings.Repeat("0", len(r.Address)) || seen[r.Address] {
			return nil, fmt.Errorf("native balance plan identity")
		}
		seen[r.Address] = true
		before, e := evmNativeInt(r.Before)
		if e != nil {
			return nil, e
		}
		after, e := evmNativeInt(r.After)
		if e != nil {
			return nil, e
		}
		locked, e := evmNativeInt(r.Locked)
		if e != nil {
			return nil, e
		}
		if before.Cmp(locked) < 0 || after.Cmp(locked) < 0 {
			return nil, fmt.Errorf("locked balance violation")
		}
		diff := new(big.Int).Sub(after, before)
		if diff.Sign() == 0 {
			continue
		}
		if r.Protected || len(r.Address) != 40 {
			return nil, fmt.Errorf("protected native account change")
		}
		if diff.Sign() < 0 {
			diff.Neg(diff)
			debits.Add(debits, diff)
			debit = append(debit, delta{r.Address, diff})
		} else {
			credits.Add(credits, diff)
			credit = append(credit, delta{r.Address, diff})
		}
	}
	if debits.Cmp(credits) != 0 || debits.BitLen() > 256 {
		return nil, fmt.Errorf("native balance plan not conserved")
	}
	sort.Slice(debit, func(i, j int) bool { return debit[i].address < debit[j].address })
	sort.Slice(credit, func(i, j int) bool { return credit[i].address < credit[j].address })
	out := make([]EVMNativeTransfer, 0, len(debit)+len(credit))
	for i, j := 0, 0; i < len(debit) && j < len(credit); {
		d, c := debit[i], credit[j]
		n := new(big.Int).Set(d.amount)
		if n.Cmp(c.amount) > 0 {
			n.Set(c.amount)
		}
		out = append(out, EVMNativeTransfer{d.address, c.address, n.String()})
		d.amount.Sub(d.amount, n)
		c.amount.Sub(c.amount, n)
		if d.amount.Sign() == 0 {
			i++
		}
		if c.amount.Sign() == 0 {
			j++
		}
	}
	return out, nil
}
