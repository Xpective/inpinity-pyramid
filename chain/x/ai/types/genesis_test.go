package types

import "testing"

func TestDefaultGenesis(t *testing.T) {
	if err := ValidateGenesis(DefaultGenesis()); err != nil {
		t.Fatal(err)
	}
	if ValidateGenesis(nil) == nil {
		t.Fatal("nil genesis accepted")
	}
	if ValidateGenesis(&GenesisState{SchemaVersion: 2}) == nil {
		t.Fatal("unknown schema accepted")
	}
}
