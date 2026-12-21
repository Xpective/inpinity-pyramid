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

	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

func TestClaimObjection(t *testing.T) {
	s, ctx, alice, bob := projectFixture(t)
	reviewer := sdk.AccAddress(bytes.Repeat([]byte{0x33}, 20))
	grant := action("grant")
	grant.Member, grant.Role = hex.EncodeToString(reviewer), "reviewer"
	require.NoError(t, s.Manage(ctx, alice, bindAtlas(), action("activate"), grant))
	obj := action("object")
	require.Error(t, s.Manage(ctx, bob, obj))
	obj.Evidence = strings.Repeat("a", 64)
	require.Error(t, s.Manage(ctx, alice, obj))
	require.NoError(t, s.Manage(ctx, bob, obj))
	require.Error(t, s.Manage(ctx, bob, obj))
	require.Error(t, s.Manage(ctx, alice, action("withdraw")))
	v, err := s.Project(ctx, "atlas")
	require.NoError(t, err)
	require.Equal(t, "active", v.Project.Status)
	escalate := action("escalate")
	escalate.Member = hex.EncodeToString(bob)
	require.Error(t, s.Manage(ctx, bob, escalate))
	require.NoError(t, s.Manage(ctx, bob, action("withdraw")))
	require.Error(t, s.Manage(ctx, reviewer, escalate))
	carol := sdk.AccAddress(bytes.Repeat([]byte{0x44}, 20))
	require.NoError(t, s.Manage(ctx, carol, obj))
	escalate.Member = hex.EncodeToString(carol)
	require.NoError(t, s.Manage(ctx, reviewer, escalate))
	require.Error(t, s.Manage(ctx, alice, action("archive")))
	raw, err := s.ExportGenesis(ctx)
	require.NoError(t, err)
	k, next, _ := mount(t, dbm.NewMemDB())
	require.NoError(t, k.InitGenesis(next, raw))
	v, err = k.Project(next, "atlas")
	require.NoError(t, err)
	require.Equal(t, "disputed", v.Project.Status)
	require.Equal(t, "withdrawn", v.Objections[hex.EncodeToString(bob)].Status)
	o := v.Objections[escalate.Member]
	require.Equal(t, "escalated", o.Status)
	require.Equal(t, grant.Member, o.ReviewedBy)
	require.EqualValues(t, 2, o.Slot)
	require.Equal(t, owner, v.Project.Charter.Creator)
}

func TestProjectKeyRotation(t *testing.T) {
	s, ctx, alice, bob := projectFixture(t)
	nom := action("nominate")
	nom.Member = hex.EncodeToString(bob)
	grant := action("grant")
	grant.Member, grant.Role = strings.Repeat("3", 40), "pauser"
	require.NoError(t, s.Manage(ctx, alice, bindAtlas(), action("activate"), grant, nom))
	require.Error(t, s.Manage(ctx, bob, action("cancel")))
	require.NoError(t, s.Manage(ctx, alice, action("cancel")))
	advance := func(sec int64) sdk.Context { return ctx.WithBlockTime(time.Unix(now+sec, 0)) }
	require.Error(t, s.Manage(advance(RotationDelay), bob, action("accept")))
	require.NoError(t, s.Manage(ctx, alice, nom))
	require.Error(t, s.Manage(advance(RotationDelay-1), bob, action("accept")))
	require.Error(t, s.Manage(advance(RotationExpiry), bob, action("accept")))
	require.Error(t, s.Manage(advance(RotationDelay), alice, action("accept")))
	later := advance(RotationDelay)
	require.NoError(t, s.Manage(later, bob, action("accept")))
	raw, err := s.ExportGenesis(later)
	require.NoError(t, err)
	k, next, _ := mount(t, dbm.NewMemDB())
	next = next.WithBlockTime(later.BlockTime())
	require.NoError(t, k.InitGenesis(next, raw))
	v0, err := k.Project(next, "atlas")
	require.NoError(t, err)
	require.Empty(t, v0.Roles)
	require.Error(t, k.Manage(next, alice, action("pause")))
	require.Error(t, k.Manage(next, bob, action("accept")))
	require.NoError(t, k.Manage(next, bob, action("pause"), action("archive")))
	v, err := k.Project(next, "atlas")
	require.NoError(t, err)
	require.Equal(t, nom.Member, v.Controller)
	require.Equal(t, owner, v.Project.Charter.Creator)
	g, err := k.load(next)
	require.NoError(t, err)
	require.EqualValues(t, now+RotationDelay, g.Evidence.LastArchived[owner])
	require.Empty(t, g.Registry.ByOwner)
}

func TestRollingClaimWindow(t *testing.T) {
	s, ctx, _ := mount(t, dbm.NewMemDB())
	var g Genesis
	require.NoError(t, json.Unmarshal(seed(t), &g))
	key := secp256k1.GenPrivKey()
	h := g.Evidence.Locks[owner]
	h.Owner = hex.EncodeToString(key.PubKey().Address())
	g.Evidence.Locks[h.Owner] = h
	require.NoError(t, s.InitGenesis(ctx, encode(t, g)))
	send := func(height int64, row, pos uint64) error {
		c := ctx.WithChainID("fixture").WithBlockHeight(height).WithBlockTime(time.Unix(at+height, 0))
		slot := claim.Slot{Row: row, Position: pos}
		msg, err := ClaimBytes(c.ChainID(), height, slot)
		require.NoError(t, err)
		sig, err := key.Sign(msg)
		require.NoError(t, err)
		return (Keeper{Store: s}).ClaimBlock(c, []SignedClaim{{Slot: slot, PublicKey: key.PubKey().Bytes(), Signature: sig}})
	}
	for i := 1; i <= 3; i++ {
		require.NoError(t, send(int64(9+i), 3, uint64(i)))
	}
	raw, err := s.ExportGenesis(ctx)
	require.NoError(t, err)
	s, ctx, _ = mount(t, dbm.NewMemDB())
	require.NoError(t, s.InitGenesis(ctx, raw))
	require.ErrorContains(t, send(19, 3, 4), "window limit")
	after, err := s.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Equal(t, raw, after)
	require.NoError(t, send(20, 3, 4))
	g, err = s.load(ctx)
	require.NoError(t, err)
	next := registry.ClaimTx{Height: 21, Owner: h.Owner}
	require.NoError(t, checkBlock(g.Evidence.Transactions, next))
	next.Height, next.Owner = 20, owner
	require.NoError(t, checkBlock(g.Evidence.Transactions, next))
}
