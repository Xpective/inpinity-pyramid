package keeper

import (
	"bytes"
	"os"
	"testing"

	"github.com/cosmos/cosmos-sdk/codec"
	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func knowledgeFixture(t *testing.T) (Keeper, sdk.Context, string, []byte) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ctx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("ai_test")).Ctx.WithBlockHeight(10)
	ac := addresscodec.NewBech32Codec(sdk.GetConfig().GetBech32AccountAddrPrefix())
	auth := authtypes.NewModuleAddress(types.GovModuleName)
	actor, err := ac.BytesToString(auth)
	require.NoError(t, err)
	k := NewKeeper(runtime.NewKVStoreService(key), codec.NewProtoCodec(codectypes.NewInterfaceRegistry()), ac, auth)
	raw, err := os.ReadFile("../../../cmd/knowledgeverify/testdata/00000001.json")
	require.NoError(t, err)
	return k, ctx, actor, raw
}

func TestKnowledgeRegistration(t *testing.T) {
	k, ctx, actor, raw := knowledgeFixture(t)
	want := string(raw)
	require.NoError(t, k.registerKnowledge(ctx, actor, 0, raw))
	require.ErrorIs(t, k.registerKnowledge(ctx.WithBlockHeight(20), actor, 0, raw), types.ErrDuplicate)
	require.ErrorIs(t, k.registerKnowledge(ctx, actor, 1, raw), types.ErrVersionConflict)
	raw[0] = 0
	record, err := k.KnowledgeReceipt(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, KnowledgeRecord{
		Version: 1, Height: 10, Authority: actor, Receipt: want,
		ReceiptSHA256: "03abff8ff54bda9d3e83c7499055d87f50577f9aa27830c719de77d43c00e6ad",
	}, record)
	_, err = k.KnowledgeReceipt(ctx, 2)
	require.ErrorIs(t, err, types.ErrNotFound)
}

func TestKnowledgeRejectWithoutWrite(t *testing.T) {
	k, ctx, actor, raw := knowledgeFixture(t)
	other, err := k.addressCodec.BytesToString(authtypes.NewModuleAddress("other"))
	require.NoError(t, err)
	require.ErrorIs(t, k.registerKnowledge(ctx, other, 0, raw), types.ErrUnauthorized)
	require.ErrorIs(t, k.registerKnowledge(ctx, actor, 1, raw), types.ErrVersionConflict)
	require.ErrorIs(t, k.registerKnowledge(ctx.WithBlockHeight(-1), actor, 0, raw), types.ErrInvalidInput)
	for _, bad := range [][]byte{
		nil, raw[:len(raw)-1], bytes.Repeat([]byte{1}, maxReceipt+1),
		bytes.Replace(raw, []byte("null"), []byte("0"), 1),
		bytes.Replace(raw, []byte(`"count":26`), []byte(`"count":25`), 1),
	} {
		require.ErrorIs(t, k.registerKnowledge(ctx, actor, 0, bad), types.ErrInvalidInput)
	}
	require.NoError(t, k.registerKnowledge(ctx, actor, 0, raw))
}

func TestKnowledgeOuterRollback(t *testing.T) {
	k, ctx, actor, raw := knowledgeFixture(t)
	outer, _ := ctx.CacheContext()
	require.NoError(t, k.registerKnowledge(outer, actor, 0, raw))
	_, err := k.KnowledgeReceipt(outer, 1)
	require.NoError(t, err)
	_, err = k.KnowledgeReceipt(ctx, 1)
	require.Error(t, err)
	require.NoError(t, k.registerKnowledge(ctx, actor, 0, raw))
}

func TestKnowledgeCorruption(t *testing.T) {
	k, ctx, actor, raw := knowledgeFixture(t)
	require.NoError(t, k.registerKnowledge(ctx, actor, 0, raw))
	value, err := k.knowledge.Get(ctx, 1)
	require.NoError(t, err)
	altered := bytes.Clone(value)
	altered[len(altered)-1] = ' '
	for _, bad := range [][]byte{value[:8], value[:10], altered} {
		require.NoError(t, k.knowledge.Set(ctx, 1, bad))
		_, err := k.KnowledgeReceipt(ctx, 1)
		require.ErrorIs(t, err, types.ErrInvalidInput)
		require.ErrorIs(t, k.registerKnowledge(ctx, actor, 0, raw), types.ErrDuplicate)
	}
}
