package keeper

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestCustodyJournalCanonicalEncoding(t *testing.T) {
	original := NativeDepositJournal{Opening: "encoding-only"}
	raw, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var got NativeDepositJournal
	if err := decodeCustodyJournal(raw, &got); err != nil || got.Opening != original.Opening {
		t.Fatalf("canonical journal: %v", err)
	}
	for name, broken := range map[string][]byte{
		"missing": nil,
		"truncated": raw[:len(raw)-1],
		"whitespace": append(bytes.Clone(raw), ' '),
		"extra": append([]byte(`{"unexpected":1,`), raw[1:]...),
		"duplicate": append([]byte(`{"Opening":"other",`), raw[1:]...),
		"oversized": make([]byte, (8<<20)+1),
	} {
		if err := decodeCustodyJournal(broken, &NativeDepositJournal{}); err == nil {
			t.Errorf("accepted %s journal", name)
		}
	}
}
