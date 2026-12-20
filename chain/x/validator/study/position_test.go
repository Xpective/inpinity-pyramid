package study

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

func TestCandidateExcludesCitizen(t *testing.T) {
	h := lock.History{Owner: "1111111111111111111111111111111111111111", Budget: 6000,
		Events: []lock.Event{{At: 1, Purpose: lock.Citizen, Amount: 1000},
			{At: 2, Purpose: lock.Validator, Amount: 5000}}}
	amount, err := Candidate(h, 2, 5000)
	require.NoError(t, err)
	require.Equal(t, uint64(5000), amount)
	_, err = Candidate(h, 2, 5001)
	require.Error(t, err)
}

func TestFundedTerms(t *testing.T) {
	rules := Rules{20, 10, map[int]uint64{1: 100, 3: 200, 5: 300, 7: 400}}
	for _, years := range []int{1, 3, 5, 7} {
		end := 1 + int64(years)*lock.Year
		events := []Action{{1, "delegate", "a", 0}, {2, "move", "b", 0},
			{end, "unbond", "", 0}, {end + 1, "reduce", "", 100}, {end + 20, "withdraw", "", 0}}
		got, err := ProjectPosition(1100, 25, years, rules, events)
		require.NoError(t, err)
		require.Equal(t, "paid", got.Status)
		require.Equal(t, "b", got.Validator)
		require.Equal(t, uint64(1100), got.Paid+got.Lost+got.Principal)
		require.Equal(t, uint64(25), got.Reserve+got.Bonus)
		require.Equal(t, min(uint64(25), rules.BonusBPS[years]/10), got.Bonus)
		t.Logf("%dy: principal=%d loss=%d funded bonus=%d remaining reserve=%d", years, got.Paid, got.Lost, got.Bonus, got.Reserve)
		_, err = ProjectPosition(1100, 25, years, rules, append(events, events[4]))
		require.Error(t, err)
	}
}

func TestBadSequences(t *testing.T) {
	rules := Rules{20, 10, map[int]uint64{1: 10000}}
	start := Action{1, "delegate", "a", 0}
	end := 1 + lock.Year
	unbond := Action{end, "unbond", "", 0}
	for _, events := range [][]Action{
		{start, {end - 1, "unbond", "", 0}},
		{start, {2, "move", "b", 0}, {11, "move", "c", 0}},
		{start, {end - 1, "move", "b", 0}, unbond},
		{start, unbond, {end + 19, "withdraw", "", 0}},
		{start, unbond, {end + 20, "reduce", "", 1}},
		{start, {2, "reduce", "", 101}},
		{start, {maxTime, "unbond", "", 0}},
		{{maxTime, "delegate", "a", 0}},
	} {
		got, err := ProjectPosition(100, 0, 1, rules, events)
		require.Error(t, err)
		require.Equal(t, Position{}, got)
	}
	max := ^uint64(0)
	got, err := ProjectPosition(max, 0, 1, rules, []Action{start, unbond, {end + 20, "withdraw", "", 0}})
	require.NoError(t, err)
	require.Zero(t, got.Bonus)
	require.Equal(t, max, got.Paid)
}
