package store

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	dbm "github.com/cosmos/cosmos-db"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

func projectFixture(t *testing.T) (Store, sdk.Context, sdk.AccAddress, sdk.AccAddress) {
	t.Helper()
	k, ctx, _ := mount(t, dbm.NewMemDB())
	require.NoError(t, k.InitGenesis(ctx, seed(t)))
	txs, req := inputs()
	require.NoError(t, k.Apply(ctx, now, txs, req))
	return k, ctx.WithBlockTime(time.Unix(now, 0)), bytes.Repeat([]byte{0x11}, 20), bytes.Repeat([]byte{0x22}, 20)
}

func action(kind string) ProjectAction {
	return ProjectAction{Kind: kind, Project: "atlas"}
}

func bindAtlas() ProjectAction {
	return ProjectAction{Kind: "bind", Project: "atlas", Creator: "studio"}
}

func TestProjectNamespaceAndArchive(t *testing.T) {
	k, ctx, alice, bob := projectFixture(t)
	for _, name := range []string{"Atlas", "аtlas", "a/b", "", "a", owner} {
		a := bindAtlas()
		a.Project = name
		require.Error(t, k.Manage(ctx, alice, a))
	}
	require.Error(t, k.Manage(ctx, bob, bindAtlas()))
	require.NoError(t, k.Manage(ctx, alice, bindAtlas(), action("activate")))
	require.Error(t, k.Manage(ctx, alice, action("archive")))
	require.NoError(t, k.Manage(ctx, alice, action("pause"), action("archive")))
	require.Error(t, k.Manage(ctx, alice, action("resume")))
	v, err := k.Project(ctx, "atlas")
	require.NoError(t, err)
	require.Equal(t, "archived", v.Project.Status)
	require.EqualValues(t, now, v.ArchivedAt)
	_, req := inputs()
	require.Error(t, k.Apply(ctx, now+policy.Wait, nil, req))
	req[0].Name = "beta"
	require.Error(t, k.Apply(ctx, now+policy.Wait-1, nil, req))
	require.NoError(t, k.Apply(ctx, now+policy.Wait, nil, req))
	ctx = ctx.WithBlockTime(time.Unix(now+policy.Wait, 0))
	require.Error(t, k.Manage(ctx, alice, bindAtlas()))
	require.Error(t, k.Manage(ctx, alice, ProjectAction{Kind: "bind", Project: "nova", Creator: "other"}))
	require.NoError(t, k.Manage(ctx, alice, ProjectAction{Kind: "bind", Project: "nova", Creator: "studio"}))
}

func TestProjectRoleRevocationAndRestart(t *testing.T) {
	k, ctx, alice, bob := projectFixture(t)
	member := "2222222222222222222222222222222222222222"
	grant := ProjectAction{Kind: "grant", Project: "atlas", Role: "pauser", Member: member}
	require.NoError(t, k.Manage(ctx, alice, bindAtlas(), action("activate"), grant))
	for _, kind := range []string{"dispute", "archive", "resume"} {
		require.Error(t, k.Manage(ctx, bob, action(kind)))
	}
	require.Error(t, k.Manage(ctx, bob, grant))
	require.NoError(t, k.Manage(ctx, bob, action("pause")))
	require.Error(t, k.Manage(ctx, bob, action("resume")))
	require.NoError(t, k.Manage(ctx, alice, action("resume"), ProjectAction{Kind: "revoke", Project: "atlas", Member: member}))
	raw, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	restarted, next, _ := mount(t, dbm.NewMemDB())
	require.NoError(t, restarted.InitGenesis(next, raw))
	next = next.WithBlockTime(ctx.BlockTime())
	require.Error(t, restarted.Manage(next, bob, action("pause")))
	grant.Role = "reviewer"
	require.NoError(t, restarted.Manage(next, alice, grant))
	require.Error(t, restarted.Manage(next, bob, action("pause")))
	require.NoError(t, restarted.Manage(next, bob, action("dispute")))
	for _, kind := range []string{"resume", "archive", "pause", "activate"} {
		require.Error(t, restarted.Manage(next, alice, action(kind)))
	}
}

func TestProjectRollbackAndReplay(t *testing.T) {
	k, ctx, alice, _ := projectFixture(t)
	before, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Error(t, k.Manage(ctx, alice, bindAtlas(), action("activate"), action("resume")))
	after, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.NoError(t, k.Manage(ctx, alice, bindAtlas(), action("activate")))
	raw, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	var g Genesis
	require.NoError(t, json.Unmarshal(raw, &g))
	g.Actions[1].Actor = "2222222222222222222222222222222222222222"
	require.Error(t, (AppModule{}).ValidateGenesis(nil, nil, encode(t, g)))
	g.Actions[1].Actor = owner
	g.Registry.Projects[0].Status = "paused"
	require.Error(t, (AppModule{}).ValidateGenesis(nil, nil, encode(t, g)))
}
