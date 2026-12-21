package app

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"cosmossdk.io/log/v2"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/server/api"
	"github.com/cosmos/cosmos-sdk/server/config"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/analysis"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)

// Exercise actual registered routes on the committed production-profile
// application used by the independent replay. No separate daemon or signer.
func checkCommittedPyramidRoutes(t *testing.T, app *App) {
	t.Helper()
	srv:=api.New(client.Context{}.WithCodec(app.AppCodec()),log.NewNopLogger(),nil)
	app.RegisterAPIRoutes(srv,config.APIConfig{})
	before:=append([]byte(nil),app.LastCommitID().Hash...)
	for _,path:=range []string{"geometry?index=0","slot/proof?index=999999","symmetry?row=2","symmetry/census","rarity?index=0","rarity/census"} {
		w:=httptest.NewRecorder()
		srv.Router.ServeHTTP(w,httptest.NewRequest("GET","/inpinity/pyramid/v1/"+path,nil))
		require.Equal(t,200,w.Code,w.Body.String())
		if path=="symmetry/census" {
			var doc struct {Result analysis.Census `json:"result"`}
			require.NoError(t,json.Unmarshal(w.Body.Bytes(),&doc))
			require.Equal(t,uint64(499500),doc.Result.MirrorPairs)
			require.Equal(t,uint64(49885),doc.Result.PiMirrorMatches)
			require.Equal(t,uint64(49924),doc.Result.PhiMirrorMatches)
			require.Equal(t,uint64(99850),doc.Result.PiPhiMatches)
			require.Equal(t,uint64(1),doc.Result.PiPalindromes)
			require.Zero(t,doc.Result.PhiPalindromes)
			require.Equal(t,"9a4341625b7793fc27ce22bf017e587dcef31faa9047bc4aef44486bb9ae6fcb",doc.Result.Fingerprint)
		}
		if path=="rarity/census" {
			var doc struct {Result rarity.CensusV1 `json:"result"`}
			require.NoError(t,json.Unmarshal(w.Body.Bytes(),&doc))
			require.Equal(t,uint64(1000000),doc.Result.Slots)
			require.Equal(t,uint64(1000),doc.Result.ChangedScores)
			require.Equal(t,uint64(418),doc.Result.ChangedTiers)
			require.Equal(t,map[rarity.Tier]uint64{rarity.TierNormal:652398,rarity.TierNotable:181826,
				rarity.TierRare:65876,rarity.TierUltraRare:99900},doc.Result.Tiers)
			require.Equal(t,map[rarity.Tier]uint64{rarity.TierNormal:651984,rarity.TierNotable:182236,
				rarity.TierRare:65880,rarity.TierUltraRare:99900},doc.Result.LegacyTiers)
			require.Equal(t,uint64(1),doc.Result.ScoreCounts[220])
			for score := range doc.Result.ScoreCounts {require.LessOrEqual(t,score,uint32(220))}
			var n uint64
			for _,count:=range doc.Result.Tiers {n+=count}
			require.Equal(t,doc.Result.Slots,n)
			t.Logf("Production rarity: %v; legacy=%v; changed tiers=%d",doc.Result.Tiers,doc.Result.LegacyTiers,doc.Result.ChangedTiers)
		}
	}
	require.Equal(t,before,app.LastCommitID().Hash)
}
