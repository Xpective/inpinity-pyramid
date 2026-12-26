package keeper

import (
	"strings"
	"testing"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

func TestBoundVaultIsolation(t *testing.T) {
	addr := func(s string) string { return strings.Repeat(s, 40) }
	pin := func(s string) string { return strings.Repeat(s, 64) }
	first := monetary.NativeCustodyClaim{ID: "vault/a", Module: "vault", Owner: addr("1"), Custody: addr("2"), Units: "11"}
	second := monetary.NativeCustodyClaim{ID: "vault/b", Module: "vault", Owner: addr("3"), Custody: addr("4"), Units: "13"}
	paid := monetary.NativeVaultWithdrawal{Pin: pin("c"), Recipient: first.Owner, Units: "4"}
	entry := NativeDepositEntry{Deposit: second, Opening: pin("b"), Withdrawals: []monetary.NativeVaultWithdrawal{}}
	check := func(extra NativeDepositEntry, left, right string, valid bool) {
		t.Helper()
		b := NativeCustodyBindings{CreatorCustody: addr("5"), Deposit: first, Opening: pin("a"),
			Additional: []NativeDepositBinding{{Deposit: extra.Deposit, Opening: extra.Opening}}}
		j := NativeDepositJournal{Deposit: first, Opening: b.Opening, Withdrawals: []monetary.NativeVaultWithdrawal{paid},
			Additional: []NativeDepositEntry{extra}}
		amounts := map[string]string{first.Custody: left, extra.Deposit.Custody: right}
		got, err := replayBoundDeposits(b, j, map[string]bool{addr("6"): true}, func(a string) string { return amounts[a] })
		if !valid {
			if err == nil || got != nil {
				t.Fatalf("invalid vault roster returned %v, %v", got, err)
			}
			return
		}
		if err != nil || len(got) != 2 || got[0].Units != left || got[1].Units != right ||
			got[0].Owner != first.Owner || got[1].Owner != extra.Deposit.Owner {
			t.Fatalf("unexpected claims %v, %v", got, err)
		}
	}
	check(entry, "7", "13", true)
	check(entry, "6", "14", false)
	for _, account := range []string{first.Custody, addr("5"), addr("6")} {
		bad := entry
		bad.Deposit.Custody = account
		check(bad, "7", "13", false)
	}
	bad := entry
	bad.Deposit.ID = first.ID
	check(bad, "7", "13", false)
	bad = entry
	bad.Opening = pin("a")
	check(bad, "7", "13", false)
	bad.Opening = paid.Pin
	check(bad, "7", "13", false)
	bad = entry
	bad.Withdrawals = []monetary.NativeVaultWithdrawal{{Pin: paid.Pin, Recipient: second.Owner, Units: "2"}}
	check(bad, "7", "11", false)
	bad.Withdrawals[0].Pin = pin("d")
	check(bad, "7", "11", true)
}
