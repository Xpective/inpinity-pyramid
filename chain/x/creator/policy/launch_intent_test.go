package policy

import (
	"strings"
	"testing"
)

func TestLaunchIntentExactTermsAndEvidence(t *testing.T) {
	o := LaunchOrigin{Kind: OriginPublic, ChainID: "fixture-1", GenesisHash: strings.Repeat("a", 64),
		Owner: strings.Repeat("1", 40), Project: "pitrone", At: 10, Height: 2}
	i := LaunchIntent{Terms: LaunchTerms{Origin: o, Subdenom: "pitrone", Denom: "factory/"+o.Owner+"/pitrone",
		Cap: "1000000", Decimals: 6, Operation: strings.Repeat("b", 64), ValidUntilHeight: 20},
		FundingRef: strings.Repeat("c", 64), ApprovalRef: strings.Repeat("d", 64)}
	pin, err := LaunchIntentPin(i)
	if err != nil || len(pin) != 64 { t.Fatalf("valid intent: %q %v", pin, err) }
	for _, height := range []uint64{2, 10, 20} {
		if err := MatchLaunchIntent(i, i, height); err != nil { t.Fatal(err) }
	}
	for _, height := range []uint64{0, 1, 21} {
		if MatchLaunchIntent(i, i, height) == nil { t.Fatalf("accepted height %d", height) }
	}
	for _, change := range []func(*LaunchIntent){
		func(x *LaunchIntent) { x.Terms.Origin.Project = "nova" },
		func(x *LaunchIntent) { x.Terms.Origin.ChainID = "other-1" },
		func(x *LaunchIntent) { x.Terms.Origin.Height++ },
		func(x *LaunchIntent) { x.Terms.Cap = "1000001" },
		func(x *LaunchIntent) { x.Terms.Decimals++ },
		func(x *LaunchIntent) { x.Terms.Subdenom = "nova"; x.Terms.Denom = "factory/"+o.Owner+"/nova" },
		func(x *LaunchIntent) { x.Terms.Operation = strings.Repeat("e", 64) },
		func(x *LaunchIntent) { x.Terms.ValidUntilHeight++ },
		func(x *LaunchIntent) { x.FundingRef = strings.Repeat("e", 64) },
		func(x *LaunchIntent) { x.ApprovalRef = strings.Repeat("f", 64) },
	} {
		bad := i; change(&bad)
		if MatchLaunchIntent(i, bad, 10) == nil { t.Fatalf("accepted changed intent: %+v", bad) }
	}
	for _, change := range []func(*LaunchIntent){
		func(x *LaunchIntent) { x.Terms.Denom = "uinpi" },
		func(x *LaunchIntent) { x.Terms.Subdenom = "inpi"; x.Terms.Denom = "factory/"+o.Owner+"/inpi" },
		func(x *LaunchIntent) { x.Terms.Cap = "0" },
		func(x *LaunchIntent) { x.Terms.Cap = "01" },
		func(x *LaunchIntent) { x.Terms.Cap = strings.Repeat("9", 78) },
		func(x *LaunchIntent) { x.Terms.Decimals = 19 },
		func(x *LaunchIntent) { x.Terms.Operation = "" },
		func(x *LaunchIntent) { x.Terms.ValidUntilHeight = 1 },
		func(x *LaunchIntent) { x.FundingRef = "" },
		func(x *LaunchIntent) { x.ApprovalRef = strings.Repeat("0", 64) },
	} {
		bad := i; change(&bad)
		if _, err := LaunchIntentPin(bad); err == nil { t.Fatalf("accepted invalid intent: %+v", bad) }
	}
	// Approval references are intentionally not part of terms; an
	// independent approval can sign the terms digest without a hash cycle.
	a, err := LaunchTermsPin(i.Terms)
	if err != nil { t.Fatal(err) }
	i.ApprovalRef = strings.Repeat("e", 64)
	b, err := LaunchTermsPin(i.Terms)
	if err != nil || a != b { t.Fatal("terms changed when evidence changed") }
	q, err := LaunchIntentPin(i)
	if err != nil || q == pin { t.Fatal("evidence was not bound") }
}
