package monetary

import (
	"fmt"
	"math/big"
	"regexp"
)

// EVMNativeSnapshot is a complete, independently observed bank inventory of
// uinpi at a quiescent transaction boundary, including every module account.
// This diagnostic neither collects state nor authorizes a transaction.
// All amounts are 18-decimal native base units, not an ERC20 supply.
type EVMNativeSnapshot struct {
	Supply   string
	Balances map[string]string
}

type EVMNativeTransfer struct{ From, To, Amount string }

var evmNativeAddress = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
var evmNativeAmount = regexp.MustCompile(`^(0|[1-9][0-9]{0,77})$`)

func evmNativeInt(s string) (*big.Int, error) {
	if !evmNativeAmount.MatchString(s) {
		return nil, fmt.Errorf("noncanonical native amount")
	}
	n, ok := new(big.Int).SetString(s, 10)
	if !ok || n.BitLen() > 256 {
		return nil, fmt.Errorf("native amount bound")
	}
	return n, nil
}

func evmNativeInventory(s EVMNativeSnapshot) (*big.Int, map[string]*big.Int, error) {
	if s.Balances == nil || len(s.Balances) > 100000 {
		return nil, nil, fmt.Errorf("native inventory bound")
	}
	supply, e := evmNativeInt(s.Supply)
	if e != nil {
		return nil, nil, e
	}
	sum := new(big.Int)
	out := map[string]*big.Int{}
	for a, v := range s.Balances {
		if !evmNativeAddress.MatchString(a) {
			return nil, nil, fmt.Errorf("native account identity")
		}
		n, e := evmNativeInt(v)
		if e != nil || n.Sign() == 0 {
			return nil, nil, fmt.Errorf("invalid native balance")
		}
		sum.Add(sum, n)
		if sum.Cmp(supply) > 0 {
			return nil, nil, fmt.Errorf("native supply inventory mismatch")
		}
		out[a] = n
	}
	if sum.Cmp(supply) != 0 {
		return nil, nil, fmt.Errorf("native supply inventory mismatch")
	}
	return supply, out, nil
}

// ReviewEVMNativeConservation requires unchanged native supply and exact
// independently expected transfers (including fee distribution). Ordered
// movements cannot debit nonexistent funds. A reverted EVM call permits
// only its separately expected fee movements. This initial profile has no
// native burns or mints. It is an offline acceptance oracle, not a runtime
// BankKeeper wrapper; it cannot detect temporary within-transaction writes.
func ReviewEVMNativeConservation(before, after EVMNativeSnapshot, expected []EVMNativeTransfer) error {
	if len(expected) > 4096 {
		return fmt.Errorf("transfer bound")
	}
	supply, balances, e := evmNativeInventory(before)
	if e != nil {
		return e
	}
	end, actual, e := evmNativeInventory(after)
	if e != nil {
		return e
	}
	if supply.Cmp(end) != 0 {
		return fmt.Errorf("native supply changed")
	}
	for _, v := range expected {
		if !evmNativeAddress.MatchString(v.From) || !evmNativeAddress.MatchString(v.To) || v.From == v.To {
			return fmt.Errorf("transfer identity")
		}
		n, e := evmNativeInt(v.Amount)
		if e != nil || n.Sign() == 0 {
			return fmt.Errorf("transfer amount")
		}
		a := balances[v.From]
		if a == nil || a.Cmp(n) < 0 {
			return fmt.Errorf("native debit exceeds balance")
		}
		a.Sub(a, n)
		if a.Sign() == 0 {
			delete(balances, v.From)
		}
		b := balances[v.To]
		if b == nil {
			b = new(big.Int)
			balances[v.To] = b
		}
		b.Add(b, n)
	}
	if len(balances) != len(actual) {
		return fmt.Errorf("unexpected native account change")
	}
	for a, n := range balances {
		if actual[a] == nil || actual[a].Cmp(n) != 0 {
			return fmt.Errorf("unexpected native balance change")
		}
	}
	return nil
}
