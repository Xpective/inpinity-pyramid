package store

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/creator/media"
)

func assetFixture(t *testing.T) (Store, sdk.Context, *secp256k1.PrivKey, Revision) {
	t.Helper()
	k, ctx, alice, _ := projectFixture(t)
	key := secp256k1.GenPrivKey()
	nom := action("nominate")
	nom.Member = hex.EncodeToString(key.PubKey().Address())
	require.NoError(t, k.Manage(ctx, alice, bindAtlas(), action("activate"), nom))
	ctx = ctx.WithChainID("asset-test").WithBlockTime(time.Unix(now+RotationDelay, 0))
	require.NoError(t, k.Manage(ctx, sdk.AccAddress(key.PubKey().Address()), action("accept")))
	v, err := k.Project(ctx, "atlas")
	require.NoError(t, err)
	content, err := media.Put(t.TempDir(), "text/plain", strings.NewReader("external media only"))
	require.NoError(t, err)
	return k, ctx, key, Revision{ChainID: ctx.ChainID(), Root: AssetRoot, Project: "atlas",
		Denom: v.Project.Charter.Denom, Slot: 2, Asset: "sketch", Number: 1,
		Content: content, SubmittedBy: "Studio", License: "CC-BY-4.0"}
}

func attest(t *testing.T, key *secp256k1.PrivKey, r Revision, witnesses ...*secp256k1.PrivKey) ProjectAction {
	t.Helper()
	p := Publication{Revision: r, PublicKey: key.PubKey().Bytes()}
	for i, w := range witnesses {
		evidence := strings.Repeat(string(rune('a'+i)), 64)
		sig, err := w.Sign(r.WitnessBytes(evidence))
		require.NoError(t, err)
		p.Witnesses = append(p.Witnesses, Witness{evidence, w.PubKey().Bytes(), sig})
	}
	sig, err := key.Sign(p.SignBytes())
	require.NoError(t, err)
	p.Signature = sig
	a := action("publish")
	a.Publication = &p
	return a
}

func TestAssetGraphAndReimport(t *testing.T) {
	k, ctx, key, original := assetFixture(t)
	actor := sdk.AccAddress(key.PubKey().Address())
	derived := original
	derived.Asset, derived.Parents = "poster", []string{original.ID()}
	derived.Assistance = &Disclosure{Human: "Layout", Tools: []string{"fixture-ai"}}
	next := derived
	next.Number, next.Previous, next.License = 2, derived.ID(), "CC0-1.0"
	first := attest(t, key, original)
	second := attest(t, key, derived, secp256k1.GenPrivKey(), secp256k1.GenPrivKey())
	third := attest(t, key, next)
	require.Error(t, k.Manage(ctx, actor, second))
	require.NoError(t, k.Manage(ctx, actor, first, second, third))
	require.Error(t, k.Manage(ctx, actor, third))
	raw, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.False(t, bytes.Contains(raw, []byte("external media only")))
	s, fresh, _ := mount(t, dbm.NewMemDB())
	require.Error(t, s.InitGenesis(fresh.WithChainID("other"), raw))
	fresh = fresh.WithChainID(ctx.ChainID())
	require.NoError(t, s.InitGenesis(fresh, raw))
	v, err := s.Project(fresh, "atlas")
	require.NoError(t, err)
	require.Len(t, v.Revisions, 3)
	require.Equal(t, next.ID(), v.Heads["poster"])
	require.Equal(t, derived, v.Revisions[derived.ID()].Revision)
	require.Len(t, v.Revisions[derived.ID()].Witnesses, 2)
	again, err := s.ExportGenesis(fresh)
	require.NoError(t, err)
	require.Equal(t, raw, again)
	var g Genesis
	require.NoError(t, json.Unmarshal(raw, &g))
	g.Actions[len(g.Actions)-1].Action.Publication.Revision.License = "changed"
	require.Error(t, (AppModule{}).ValidateGenesis(nil, nil, encode(t, g)))
}

func TestAssetRejectAndRollback(t *testing.T) {
	k, ctx, key, r := assetFixture(t)
	actor := sdk.AccAddress(key.PubKey().Address())
	before, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	for _, change := range []func(*Revision){
		func(x *Revision) { x.Number = 2 }, func(x *Revision) { x.Previous = r.ID() },
		func(x *Revision) { x.ChainID = "elsewhere" }, func(x *Revision) { x.Slot++ },
		func(x *Revision) { x.Root = strings.Repeat("a", 64) }, func(x *Revision) { x.Denom += "x" },
		func(x *Revision) { x.Content.Version++ }, func(x *Revision) { x.Content.Algorithm = "other" },
		func(x *Revision) { x.Content.Bytes = 0 }, func(x *Revision) { x.Content.Format = "unknown" },
		func(x *Revision) { x.License = "" }, func(x *Revision) { x.SubmittedBy = "" },
		func(x *Revision) { x.Assistance = &Disclosure{Tools: []string{"tool"}} },
	} {
		bad := r
		change(&bad)
		require.Error(t, k.Manage(ctx, actor, attest(t, key, bad)))
	}
	a, b := secp256k1.GenPrivKey(), secp256k1.GenPrivKey()
	for _, bad := range []ProjectAction{attest(t, a, r), attest(t, key, r, a),
		attest(t, key, r, a, a), attest(t, key, r, key, b)} {
		require.Error(t, k.Manage(ctx, actor, bad))
	}
	bad := attest(t, key, r, a, b)
	bad.Publication.Witnesses[1].Signature[0] ^= 1
	bad.Publication.Signature, err = key.Sign(bad.Publication.SignBytes())
	require.NoError(t, err)
	require.Error(t, k.Manage(ctx, actor, bad))
	good := attest(t, key, r)
	require.Error(t, k.Manage(ctx, actor, good, good))
	require.Error(t, k.Manage(ctx, actor, action("pause"), good))
	after, err := k.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Equal(t, before, after)
}
