package policy

import (
	"strings"
	"testing"
)

func TestLaunchOriginSeparation(t *testing.T) {
	public := LaunchOrigin{Kind: OriginPublic, ChainID: "fixture-1", GenesisHash: strings.Repeat("a", 64), Owner: strings.Repeat("1", 40), Project: "pitrone", At: 10, Height: 2}
	pin, err := LaunchOriginPin(public)
	if err != nil || len(pin) != 64 { t.Fatalf("public origin: %q %v", pin, err) }
	if err := MatchLaunchOrigin(public, public); err != nil { t.Fatal(err) }
	pyramid := public
	pyramid.Kind, pyramid.PyramidRoot, pyramid.Slot = OriginPyramid, strings.Repeat("b", 64), 2
	other, err := LaunchOriginPin(pyramid)
	if err != nil || pin == other { t.Fatalf("pyramid origin: %q %v", other, err) }
	if MatchLaunchOrigin(public, pyramid) == nil { t.Fatal("origin type substitution") }
	for _, change := range []func(*LaunchOrigin){
		func(o *LaunchOrigin) { o.ChainID = "other-1" },
		func(o *LaunchOrigin) { o.GenesisHash = strings.Repeat("c", 64) },
		func(o *LaunchOrigin) { o.Owner = strings.Repeat("2", 40) },
		func(o *LaunchOrigin) { o.Project = "nova" },
		func(o *LaunchOrigin) { o.At++ },
		func(o *LaunchOrigin) { o.Height++ },
		func(o *LaunchOrigin) { o.TxIndex++ },
		func(o *LaunchOrigin) { o.MsgIndex++ },
	} {
		bad := public
		change(&bad)
		if MatchLaunchOrigin(public, bad) == nil { t.Fatalf("accepted substituted origin: %+v", bad) }
	}
	for _, change := range []func(*LaunchOrigin){
		func(o *LaunchOrigin) { o.Slot = 2 },
		func(o *LaunchOrigin) { o.PyramidRoot = strings.Repeat("b", 64) },
		func(o *LaunchOrigin) { o.Kind = OriginPyramid },
		func(o *LaunchOrigin) { o.Kind = "unknown" },
		func(o *LaunchOrigin) { o.ChainID = "" },
		func(o *LaunchOrigin) { o.GenesisHash = strings.Repeat("0", 64) },
		func(o *LaunchOrigin) { o.GenesisHash = strings.Repeat("A", 64) },
		func(o *LaunchOrigin) { o.Owner = "wrong" },
		func(o *LaunchOrigin) { o.Project = "in/valid" },
		func(o *LaunchOrigin) { o.At = 0 },
		func(o *LaunchOrigin) { o.Height = 0 },
	} {
		bad := public
		change(&bad)
		if _, err := LaunchOriginPin(bad); err == nil { t.Fatalf("accepted invalid origin: %+v", bad) }
	}
	for _, slot := range []uint64{0, 1000001} {
		bad := pyramid
		bad.Slot = slot
		if _, err := LaunchOriginPin(bad); err == nil { t.Fatalf("accepted slot %d", slot) }
	}
	bad := pyramid
	bad.PyramidRoot = ""
	if _, err := LaunchOriginPin(bad); err == nil { t.Fatal("missing pyramid root") }
}
