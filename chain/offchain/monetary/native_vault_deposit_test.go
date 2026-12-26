package monetary

import (
	"strings"
	"testing"
)

func TestNativeVaultDepositReplay(t *testing.T) {
	deposit := NativeCustodyClaim{ID: "vault/example", Module: "vault", Owner: strings.Repeat("a", 40), Custody: strings.Repeat("b", 40), Units: "11"}
	start := strings.Repeat("1", 64)
	first := NativeVaultWithdrawal{strings.Repeat("2", 64), deposit.Owner, "4"}
	last := NativeVaultWithdrawal{strings.Repeat("3", 64), deposit.Owner, "7"}
	for _, tc := range []struct {
		balance string
		rows []NativeVaultWithdrawal
	}{
		{"11", []NativeVaultWithdrawal{}},
		{"7", []NativeVaultWithdrawal{first}},
		{"0", []NativeVaultWithdrawal{first, last}},
	} {
		got, err := ReplayNativeVaultDeposit(deposit, start, tc.balance, tc.rows)
		if err != nil || (tc.balance == "0" && len(got) != 0) ||
			(tc.balance != "0" && (len(got) != 1 || got[0].Units != tc.balance)) {
			t.Fatalf("balance %s: %v %v", tc.balance, got, err)
		}
	}
	reject := func(balance string, rows ...NativeVaultWithdrawal) {
		t.Helper()
		got, err := ReplayNativeVaultDeposit(deposit, start, balance, rows)
		if err == nil || got != nil {
			t.Fatalf("unexpected result for %v: %v", rows, got)
		}
	}
	reject("11")
	reject("3", first, first)
	reject("8", first)
	reject("7", NativeVaultWithdrawal{start, deposit.Owner, "4"})
	reject("7", NativeVaultWithdrawal{first.Pin, deposit.Custody, "4"})
	reject("11", NativeVaultWithdrawal{first.Pin, deposit.Owner, "0"})
	reject("0", first, NativeVaultWithdrawal{last.Pin, deposit.Owner, "8"})
	reject("0", first, last, NativeVaultWithdrawal{strings.Repeat("4", 64), deposit.Owner, "1"})
}
