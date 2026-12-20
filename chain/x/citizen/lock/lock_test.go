package lock

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const owner = "1111111111111111111111111111111111111111"

func TestContinuousThreshold(t *testing.T) {
	h := History{owner, 8000, []Event{
		{1, Citizen, 500, false}, {100, Citizen, 500, false},
		{101, Validator, 5000, false}, {102, Citizen, 100, false},
		{103, Citizen, 100, true},
	}}
	before, err := Replay(h, 99+Year)
	require.NoError(t, err)
	require.False(t, before.Eligible)
	got, err := Replay(h, 100+Year)
	require.NoError(t, err)
	require.Equal(t, Balance{2000, 1000, 5000, 100, true}, got)
	h.Events = append(h.Events, Event{Year + 101, Citizen, 1, true}, Event{Year + 101, Citizen, 1, false})
	got, err = Replay(h, Year+101)
	require.NoError(t, err)
	require.False(t, got.Eligible)
	require.Equal(t, Year+101, got.Since)
}

func TestAllocationIsolation(t *testing.T) {
	h := History{owner, ^uint64(0), []Event{{1, Validator, ^uint64(0), false}}}
	got, err := Replay(h, Year+1)
	require.NoError(t, err)
	require.False(t, got.Eligible)
	h.Events = append(h.Events, Event{2, Citizen, 1000, false})
	_, err = Replay(h, Year+2)
	require.Error(t, err)
	h.Events[1] = Event{2, Validator, 1000, true}
	h.Events = append(h.Events, Event{3, Citizen, 1000, false})
	got, err = Replay(h, Year+3)
	require.NoError(t, err)
	require.True(t, got.Eligible)
	require.Zero(t, got.Free)
}

func TestInvalidHistory(t *testing.T) {
	for _, event := range []Event{
		{1, Citizen, 1, false}, {11, Validator, 10, false}, {2, Citizen, 0, true},
		{2, Validator, 1, true}, {2, "unknown", 1, false}, {2, Citizen, 1001, true},
	} {
		got, err := Replay(History{owner, 2000, []Event{{2, Citizen, 1000, false}, event}}, 10)
		require.Error(t, err)
		require.Equal(t, Balance{}, got)
	}
}
