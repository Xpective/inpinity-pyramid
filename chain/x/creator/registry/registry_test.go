package registry

import (
	"testing"

	"github.com/stretchr/testify/require"
	creator "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

const (
	alice = "1111111111111111111111111111111111111111"
	bob   = "2222222222222222222222222222222222222222"
)

func setup(t *testing.T) (Context, Snapshot, Request, Request) {
	t.Helper()
	ctx := Context{
		Now: 100 + creator.Wait,
		Claims: map[uint64]Claim{
			1: {alice, 100}, 2: {alice, 100}, 1000000: {bob, 100},
		},
		Eligible:     map[string]bool{alice: true, bob: true},
		LastArchived: map[string]int64{},
		Unavailable:  map[string]bool{},
	}
	s, err := Migrate(ctx, Snapshot{Version: 1})
	require.NoError(t, err)
	return ctx, s, Request{alice, 1, "alpha", "100", 6}, Request{bob, 1000000, "beta", "200", 18}
}

func TestAtomicOpen(t *testing.T) {
	ctx, s, a, b := setup(t)
	next, err := OpenBatch(ctx, s, []Request{a, b})
	require.NoError(t, err)
	require.Len(t, next.Projects, 2)
	require.Equal(t, "pending", next.Projects[0].Status)
	require.Equal(t, "0", next.Projects[0].Charter.GrossMinted)
	require.Equal(t, b.Slot, next.ByDenom[next.ByOwner[bob]])
	require.Empty(t, s.ByOwner)
	require.Empty(t, s.ByDenom)
	require.Empty(t, s.Projects)
	again, err := OpenBatch(ctx, s, []Request{a, b})
	require.NoError(t, err)
	require.Equal(t, next, again)
	_, err = OpenBatch(ctx, next, []Request{a})
	require.Error(t, err)
}

func TestLateFailureRollsBack(t *testing.T) {
	ctx, s, a, b := setup(t)
	for _, bad := range []Request{
		{alice, 2, "second", "100", 6}, {bob, 1, "wrong", "100", 6},
		{bob, b.Slot, "inpi", "1", 0}, {bob, b.Slot, "beta", "0", 0},
		{bob, b.Slot, "beta", "1", 19}, {bob, 1000001, "beta", "1", 0},
	} {
		got, err := OpenBatch(ctx, s, []Request{a, bad})
		require.Error(t, err)
		require.Equal(t, s, got)
		require.Empty(t, s.ByOwner)
		require.Empty(t, s.ByDenom)
		require.Empty(t, s.Projects)
	}
}

func TestLifecycle(t *testing.T) {
	ctx, s, a, _ := setup(t)
	try := func() error {
		_, err := OpenBatch(ctx, s, []Request{a})
		return err
	}
	ctx.Now--
	require.Error(t, try())
	ctx.Now++
	ctx.LastArchived[alice] = 101
	require.Error(t, try())
	ctx.Now++
	require.NoError(t, try())
	ctx.LastArchived[alice] = 99
	require.NoError(t, try())
	ctx.Eligible[alice] = false
	require.Error(t, try())
	ctx.Eligible[alice] = true
	ctx.Unavailable["factory/"+alice+"/alpha"] = true
	require.Error(t, try())
}

func TestReservedStatesAndAudit(t *testing.T) {
	ctx, s, a, _ := setup(t)
	next, err := OpenBatch(ctx, s, []Request{a})
	require.NoError(t, err)
	for _, phase := range []string{"pending", "active", "paused", "disputed"} {
		next.Projects[0].Status = phase
		require.NoError(t, Check(ctx, next))
		_, err = OpenBatch(ctx, next, []Request{{alice, 2, "second", "1", 0}})
		require.Error(t, err)
	}
	ctx.Eligible[alice] = false
	require.NoError(t, Check(ctx, next))
	next.ByOwner[bob] = "orphan"
	require.Error(t, Check(ctx, next))
	delete(next.ByOwner, bob)
	next.ByDenom[next.ByOwner[alice]] = 2
	require.Error(t, Check(ctx, next))
	next.ByDenom[next.ByOwner[alice]] = 1
	next.Projects[0].Charter.GrossMinted = "1"
	require.Error(t, Check(ctx, next))
}

func TestMigration(t *testing.T) {
	ctx, s, a, b := setup(t)
	next, err := OpenBatch(ctx, s, []Request{a, b})
	require.NoError(t, err)
	old := Snapshot{Version: 1, Projects: next.Projects}
	got, err := Migrate(ctx, old)
	require.NoError(t, err)
	require.Equal(t, next, got)
	got.Projects[0].Status = "paused"
	require.Equal(t, "pending", old.Projects[0].Status)
	_, err = Migrate(ctx, got)
	require.Error(t, err)
	old.Projects[1] = old.Projects[0]
	_, err = Migrate(ctx, old)
	require.Error(t, err)
	old.Projects[0].Status = "archived"
	require.Error(t, Check(ctx, next))
}
