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
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)

// Exercise actual registered routes on the committed production-profile
// application used by the independent replay. No separate daemon or signer.
func checkCommittedPyramidRoutes(t *testing.T, app *App) {
	t.Helper()
	srv:=api.New(client.Context{}.WithCodec(app.AppCodec()),log.NewNopLogger(),nil)
	app.RegisterAPIRoutes(srv,config.APIConfig{})
	before:=append([]byte(nil),app.LastCommitID().Hash...)
	for _,path:=range []string{"geometry?index=0","slot/proof?index=999999","symmetry?row=2","rarity?index=0","rarity/census"} {
		w:=httptest.NewRecorder()
		srv.Router.ServeHTTP(w,httptest.NewRequest("GET","/inpinity/pyramid/v1/"+path,nil))
		require.Equal(t,200,w.Code,w.Body.String())
		if path=="rarity/census" {
			var doc struct {Result rarity.CensusV1 `json:"result"`}
			require.NoError(t,json.Unmarshal(w.Body.Bytes(),&doc))
			require.Equal(t,uint64(1000000),doc.Result.Slots)
			require.Equal(t,uint64(1000),doc.Result.ChangedScores)
			var n uint64
			for _,count:=range doc.Result.Tiers {n+=count}
			require.Equal(t,doc.Result.Slots,n)
			t.Logf("Production rarity: %v; legacy=%v; changed tiers=%d",doc.Result.Tiers,doc.Result.LegacyTiers,doc.Result.ChangedTiers)
		}
	}
	require.Equal(t,before,app.LastCommitID().Hash)
}
