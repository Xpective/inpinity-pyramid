package monetary

import (
	"strings"
	"testing"
)

func TestCreatorClaimJournal(t *testing.T) {
	vault := strings.Repeat("a", 40)
	c := NativeCustodyClaim{ID: "creator/demo", Module: "creator", Custody: vault, Owner: strings.Repeat("b", 40), Units: "12"}
	open := CreatorClaimEvent{Kind: "open", Pin: strings.Repeat("1", 64), Claim: c, Units: "12"}
	part := CreatorClaimEvent{Kind: "settle", Pin: strings.Repeat("2", 64), Claim: c, Units: "5"}
	c.Units = "7"
	closeEvent := CreatorClaimEvent{Kind: "settle", Pin: strings.Repeat("3", 64), Claim: c, Units: "7"}
	release := closeEvent
	release.Kind = "release"
	check := func(balance string, expected int, events ...CreatorClaimEvent) {
		t.Helper()
		got, err := ReplayCreatorClaims(vault, "20", balance, events)
		if expected < 0 {
			if err == nil || got != nil {
				t.Fatalf("invalid journal returned %v, %v", got, err)
			}
			return
		}
		if err != nil || len(got) != expected || (expected == 1 && got[0] != c) {
			t.Fatalf("unexpected roster %v, %v", got, err)
		}
	}
	check("15", 1, open, part)
	check("8", 0, open, part, closeEvent)
	check("15", 0, open, part, release)
	check("20", -1, open, part)
	check("15", -1, open, part, part)
	check("8", -1, open, closeEvent)
	reopen := open
	reopen.Pin = strings.Repeat("4", 64)
	check("15", -1, open, part, release, reopen)
	second := reopen
	second.Claim.ID = "creator/other"
	check("20", -1, open, second)
	bad := closeEvent
	bad.Claim.Owner = strings.Repeat("c", 40)
	check("8", -1, open, part, bad)
	bad = closeEvent
	bad.Pin = open.Pin
	check("8", -1, open, part, bad)
	bad = release
	bad.Units = "1"
	check("15", -1, open, part, bad)
	bad = closeEvent
	bad.Units = "8"
	check("7", -1, open, part, bad)
	check("8", -1, open, part, release, closeEvent)
}
