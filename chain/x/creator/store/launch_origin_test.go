package store

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

func TestProjectOriginSurvivesPortfolioMigrationAndArchive(t *testing.T) {
	s, ctx, alice, bob := projectFixture(t)
	ctx = ctx.WithChainID("origin-fixture").WithBlockHeight(100).WithTxIndex(3).WithMsgIndex(1)
	k := Keeper{Store: s}
	genesis := strings.Repeat("a", 64)
	require.NoError(t, s.Manage(ctx, alice, bindAtlas(), action("activate")))
	require.NoError(t, k.StartProjectFromSDK(ctx, bob, "atlas"))
	pub, err := s.ReviewProjectOrigin(ctx, bob, "atlas", policy.OriginPublic, genesis)
	require.NoError(t, err)
	require.Empty(t, pub.PyramidRoot)
	require.Zero(t, pub.Slot)
	require.EqualValues(t, 100, pub.Height)
	require.EqualValues(t, 3, pub.TxIndex)
	require.EqualValues(t, 1, pub.MsgIndex)
	pyr, err := s.ReviewProjectOrigin(ctx, alice, "atlas", policy.OriginPyramid, genesis)
	require.NoError(t, err)
	require.Equal(t, AssetRoot, pyr.PyramidRoot)
	require.EqualValues(t, 2, pyr.Slot)
	require.EqualValues(t, 10, pyr.Height)
	require.EqualValues(t, at, pyr.At)
	_, err = s.ReviewProjectOrigin(ctx, alice, "atlas", policy.OriginPublic, genesis)
	require.Error(t, err)
	_, err = s.ReviewProjectOrigin(ctx, bob, "atlas", policy.OriginPyramid, genesis)
	require.Error(t, err)
	_, err = s.ReviewProjectOrigin(ctx.WithBlockHeight(99), bob, "atlas", policy.OriginPublic, genesis)
	require.Error(t, err)
	_, err = s.ReviewProjectOrigin(ctx.WithBlockTime(time.Unix(now-1, 0)), bob, "atlas", policy.OriginPublic, genesis)
	require.Error(t, err)
	_, err = s.ReviewProjectOrigin(ctx.WithChainID("foreign"), bob, "atlas", policy.OriginPublic, genesis)
	require.Error(t, err)
	_, err = s.ReviewProjectOrigin(ctx, bob, "atlas", policy.OriginPublic, "")
	require.Error(t, err)
	pin := func() string {
		t.Helper()
		raw, err := s.ExportGenesis(ctx)
		require.NoError(t, err)
		sum := sha256.Sum256(raw)
		return hex.EncodeToString(sum[:])
	}
	require.NoError(t, s.InstallPortfolioIndex(ctx, 100, pin()))
	require.NoError(t, s.InstallMultiRegistry(ctx, 100, pin()))
	require.NoError(t, s.Manage(ctx, alice, action("pause"), action("archive")))
	raw, err := s.ExportGenesis(ctx)
	require.NoError(t, err)
	restored, next, _ := mount(t, dbm.NewMemDB())
	next = next.WithChainID(ctx.ChainID()).WithBlockHeight(101).WithBlockTime(ctx.BlockTime())
	require.NoError(t, restored.InitGenesis(next, raw))
	pub2, err := restored.ReviewProjectOrigin(next, bob, "atlas", policy.OriginPublic, genesis)
	require.NoError(t, err)
	pyr2, err := restored.ReviewProjectOrigin(next, alice, "atlas", policy.OriginPyramid, genesis)
	require.NoError(t, err)
	require.NoError(t, policy.MatchLaunchOrigin(pub, pub2))
	require.NoError(t, policy.MatchLaunchOrigin(pyr, pyr2))
	after, err := restored.ExportGenesis(next)
	require.NoError(t, err)
	require.Equal(t, raw, after)
}
