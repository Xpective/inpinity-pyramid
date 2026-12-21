package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDrillTranscript(t *testing.T) {
	values := make([]string, len(phases))
	for i := range values {
		values[i] = strings.Repeat(string(rune('a'+i)), 64)
	}
	b, err := seal(values)
	require.NoError(t, err)
	require.NoError(t, verify(b, b.Public, b.Head))
	other, err := seal(values)
	require.NoError(t, err)
	require.Error(t, verify(other, b.Public, other.Head))
	require.Error(t, verify(b, b.Public, other.Head))
	for _, edit := range []func(*book){
		func(x *book) { x.Entries = x.Entries[:4] },
		func(x *book) { x.Entries[1], x.Entries[2] = x.Entries[2], x.Entries[1] },
		func(x *book) { x.Entries[0].Evidence = values[1] },
		func(x *book) { x.Entries[1].Previous = "" },
		func(x *book) { x.Entries[2].Signature = other.Entries[2].Signature },
	} {
		x := b
		x.Entries = append([]entry(nil), b.Entries...)
		edit(&x)
		require.Error(t, verify(x, b.Public, b.Head))
	}
	_, err = seal(values[:4])
	require.Error(t, err)
}
