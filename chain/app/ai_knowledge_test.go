//go:build ai_knowledge_app && ai_knowledge_tx

package app

import (
	"os"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestKnowledgeAppLifecycle(t *testing.T) {
	a, _ := newPyramidGenesisTestApp(t)
	gen := a.DefaultGenesis()
	require.Contains(t, gen, types.ModuleName)
	require.NotNil(t, a.GetKey(types.StoreKey))
	require.Equal(t, uint64(1), a.ModuleManager.GetVersionMap()[types.ModuleName])
	mod, ok := a.ModuleManager.Modules[types.ModuleName].(moduleGenesisCompatibilityContract)
	require.True(t, ok)
	require.NoError(t, mod.ValidateGenesis(a.AppCodec(), a.TxConfig(), gen[types.ModuleName]))
	require.Error(t, mod.ValidateGenesis(a.AppCodec(), a.TxConfig(), []byte("{}")))
	initGenesisAllowEmptyValidatorSet(t, a, gen)
	ctx := a.NewContextLegacy(true, cmtproto.Header{Height: 10})
	raw, err := os.ReadFile("../cmd/knowledgeverify/testdata/00000001.json")
	require.NoError(t, err)
	ac := addresscodec.NewBech32Codec(AccountAddressPrefix)
	actor, err := ac.BytesToString(authtypes.NewModuleAddress(types.GovModuleName))
	require.NoError(t, err)
	wrong, err := ac.BytesToString(authtypes.NewModuleAddress("other"))
	require.NoError(t, err)
	msg := &types.MsgRegisterKnowledge{Authority: wrong, Receipt: raw}
	handler := a.MsgServiceRouter().Handler(msg)
	require.NotNil(t, handler)
	require.NotNil(t, a.MsgServiceRouter().Handler(&types.MsgRegisterModel{}))
	require.NotNil(t, a.MsgServiceRouter().Handler(&types.MsgUpdateModelState{}))
	_, err = handler(ctx, msg)
	require.Error(t, err)
	msg.Authority = actor
	_, err = handler(ctx, msg)
	require.NoError(t, err)
	_, err = handler(ctx, msg)
	require.Error(t, err)

	query := func(app *App) {
		t.Helper()
		route := app.GRPCQueryRouter().Route("/inpinity.ai.v1.KnowledgeQuery/Receipt")
		require.NotNil(t, route)
		req := &types.QueryKnowledgeReceiptRequest{Version: 1}
		qctx := app.NewContextLegacy(true, cmtproto.Header{Height: 11})
		result, err := route(qctx, &abci.RequestQuery{Data: app.AppCodec().MustMarshal(req)})
		require.NoError(t, err)
		var got types.QueryKnowledgeReceiptResponse
		require.NoError(t, app.AppCodec().Unmarshal(result.Value, &got))
		require.Equal(t, raw, got.Receipt)
		require.Equal(t, actor, got.Authority)
		require.Equal(t, int64(10), got.RegisteredHeight)
	}
	query(a)
	exported, err := a.ModuleManager.ExportGenesisForModules(ctx, a.AppCodec(), []string{types.ModuleName})
	require.NoError(t, err)
	require.Contains(t, exported, types.ModuleName)
	b, _ := newPyramidGenesisTestApp(t)
	restore := b.ModuleManager.Modules[types.ModuleName].(moduleGenesisCompatibilityContract)
	data := exported[types.ModuleName]
	require.NoError(t, restore.ValidateGenesis(b.AppCodec(), b.TxConfig(), data))
	dst := b.NewContextLegacy(true, cmtproto.Header{Height: 11})
	restore.InitGenesis(dst, b.AppCodec(), data)
	query(b)
	require.JSONEq(t, string(data), string(restore.ExportGenesis(dst, b.AppCodec())))
}
