package registry

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	creator "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

func TestLockBackedOpening(t *testing.T) {
	ctx, s, a, b := setup(t)
	ctx.Now = 1 + lock.Year + creator.Wait
	ctx.Claims[a.Slot] = Claim{alice, 1 + lock.Year}
	h := lock.History{Owner: alice, Budget: 6000, Events: []lock.Event{
		{At: 1, Purpose: lock.Citizen, Amount: 1000},
		{At: 1, Purpose: lock.Validator, Amount: 5000},
	}}
	inputs := map[string]lock.History{alice: h}
	ctx.Eligible[alice] = false
	next, err := OpenWithLocks(ctx, s, []Request{a}, inputs)
	require.NoError(t, err)
	require.Len(t, next.Projects, 1)
	require.False(t, ctx.Eligible[alice])
	ctx.Now--
	_, err = OpenWithLocks(ctx, s, []Request{a}, inputs)
	require.Error(t, err)
	ctx.Now++
	inputs[bob] = h
	got, err := OpenWithLocks(ctx, s, []Request{a, b}, inputs)
	require.Error(t, err)
	require.Equal(t, s, got)
	ctx.Eligible[alice] = true
	h.Events = append(h.Events, lock.Event{At: ctx.Now, Purpose: lock.Citizen, Amount: 1, Release: true})
	inputs[alice] = h
	_, err = OpenWithLocks(ctx, s, []Request{a}, inputs)
	require.Error(t, err)
}
