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

func TestProjectTwoCreators(t *testing.T) {
	k, ctx, _ := mount(t, dbm.NewMemDB())
	const other = "2222222222222222222222222222222222222222"
	var g Genesis
	require.NoError(t, json.Unmarshal(seed(t), &g))
	h := g.Evidence.Locks[owner]
	h.Owner = other
	g.Evidence.Locks[other] = h
	require.NoError(t, k.InitGenesis(ctx, encode(t, g)))
	txs, req := inputs()
	second := txs[0]
	second.Index, second.Owner = 1, other
	second.Messages = second.Messages[1:]
	txs[0].Messages = txs[0].Messages[:1]
	second.Messages[0].Index = 0
	r := req[0]
	r.Caller, r.Slot, r.Name = other, 4, "beta"
	require.NoError(t, k.Apply(ctx, now, append(txs, second), append(req, r)))
	ctx = ctx.WithBlockTime(time.Unix(now, 0))
	alice := sdk.AccAddress(bytes.Repeat([]byte{0x11}, 20))
	bob := sdk.AccAddress(bytes.Repeat([]byte{0x22}, 20))
	require.NoError(t, k.Manage(ctx, alice, bindAtlas(), action("activate")))
	require.Error(t, k.Manage(ctx, bob, ProjectAction{Kind: "bind", Project: "nova", Creator: "studio"}))
	require.Error(t, k.Manage(ctx, bob, ProjectAction{Kind: "bind", Project: "atlas", Creator: "team"}))
	require.NoError(t, k.Manage(ctx, bob, ProjectAction{Kind: "bind", Project: "nova", Creator: "team"}))
	require.Error(t, k.Manage(ctx, bob, action("pause")))
	require.Error(t, k.Manage(ctx, alice, ProjectAction{Kind: "activate", Project: "nova"}))
}

func TestTokenAuthorityRegistryBoundary(t *testing.T){
 s,ctx,alice,bob:=projectFixture(t)
 ctx=ctx.WithChainID("fixture").WithBlockHeight(100)
 require.NoError(t,s.Manage(ctx,alice,bindAtlas()))
 v,err:=s.Project(ctx,"atlas");require.NoError(t,err)
 denom:=v.Project.Charter.Denom
 _,err=s.reviewTokenAuthority(ctx,alice,"atlas",denom);require.Error(t,err)
 require.NoError(t,s.Manage(ctx,alice,action("activate")))
 before,err:=s.ExportGenesis(ctx);require.NoError(t,err)
 out,err:=s.reviewTokenAuthority(ctx,alice,"atlas",denom)
 require.NoError(t,err)
 require.Equal(t,denom,out.Denom)
 require.Equal(t,owner,out.Owner)
 require.Equal(t,v.Project.Slot,out.Slot)
 require.Equal(t,AssetRoot,out.Root)
 after,err:=s.ExportGenesis(ctx);require.NoError(t,err);require.Equal(t,before,after)
 for _,x:=range []struct{actor sdk.AccAddress;project,denom string}{
  {bob,"atlas",denom},{alice,"nova",denom},{alice,"atlas",denom+"x"},
 }{_,err=s.reviewTokenAuthority(ctx,x.actor,x.project,x.denom);require.Error(t,err)}
 _,err=s.reviewTokenAuthority(ctx.WithBlockTime(time.Unix(now-1,0)),alice,"atlas",denom);require.Error(t,err)
 require.NoError(t,s.Manage(ctx,alice,action("pause")))
 _,err=s.reviewTokenAuthority(ctx,alice,"atlas",denom);require.Error(t,err)
 require.NoError(t,s.Manage(ctx,alice,action("resume")))
 nom:=action("nominate");nom.Member="2222222222222222222222222222222222222222"
 require.NoError(t,s.Manage(ctx,alice,nom))
 _,err=s.reviewTokenAuthority(ctx,alice,"atlas",denom);require.Error(t,err)
 later:=ctx.WithBlockTime(time.Unix(now+RotationDelay,0))
 require.NoError(t,s.Manage(later,bob,action("accept")))
 for _,actor:=range []sdk.AccAddress{alice,bob}{
  _,err=s.reviewTokenAuthority(later,actor,"atlas",denom);require.Error(t,err)
 }
 raw,err:=s.ExportGenesis(later);require.NoError(t,err)
 restored,next,_:=mount(t,dbm.NewMemDB())
 next=next.WithChainID("fixture").WithBlockHeight(101).WithBlockTime(later.BlockTime())
 require.NoError(t,restored.InitGenesis(next,raw))
 _,err=restored.reviewTokenAuthority(next,bob,"atlas",denom);require.Error(t,err)
 require.NoError(t,restored.Manage(next,bob,action("pause"),action("archive")))
 _,err=restored.reviewTokenAuthority(next,bob,"atlas",denom);require.Error(t,err)
}

func TestExplicitProjectCharterBinding(t *testing.T){
 s,ctx,alice,bob:=projectFixture(t)
 g,e:=s.load(ctx);require.NoError(t,e)
 denom:=g.Registry.Projects[0].Charter.Denom
 before,e:=s.ExportGenesis(ctx);require.NoError(t,e)
 bad:=bindAtlas();bad.Denom=denom+"wrong"
 require.Error(t,s.Manage(ctx,alice,bad))
 good:=bindAtlas();good.Denom=denom
 require.Error(t,s.Manage(ctx,bob,good))
 after,e:=s.ExportGenesis(ctx);require.NoError(t,e);require.Equal(t,before,after)
 require.NoError(t,s.Manage(ctx,alice,good))
 v,e:=s.Project(ctx,"atlas");require.NoError(t,e);require.Equal(t,denom,v.Project.Charter.Denom)
 invalid:=action("activate");invalid.Denom=denom
 require.Error(t,s.Manage(ctx,alice,invalid))
 require.NoError(t,s.Manage(ctx,alice,action("activate")))
 raw,e:=s.ExportGenesis(ctx);require.NoError(t,e)
 require.NoError(t,json.Unmarshal(raw,&g))
 require.Equal(t,denom,g.Actions[0].Action.Denom)
 g.Actions[0].Action.Denom=denom+"wrong"
 require.Error(t,(AppModule{}).ValidateGenesis(nil,nil,encode(t,g)))
 restored,next,_:=mount(t,dbm.NewMemDB());next=next.WithBlockTime(ctx.BlockTime())
 require.NoError(t,restored.InitGenesis(next,raw))
 got,e:=restored.Project(next,"atlas");require.NoError(t,e);require.Equal(t,v.Project.Charter,got.Project.Charter)
}
