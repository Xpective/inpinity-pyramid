//go:build ai_knowledge_tx

package keeper

import (
	"context"
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/cosmos/cosmos-sdk/baseapp"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

func TestKnowledgeQueryRoundTrip(t *testing.T) {
	k, ctx, actor, raw := knowledgeFixture(t)
	msg := &types.MsgRegisterKnowledge{Authority: actor, Receipt: raw}
	registered, err := NewKnowledgeMsgServer(k).RegisterKnowledge(ctx, msg)
	require.NoError(t, err)
	before, err := k.knowledge.Get(ctx, 1)
	require.NoError(t, err)
	snapshot := append([]byte(nil), before...)
	router := baseapp.NewQueryServerTestHelper(ctx.WithBlockHeight(42), codectypes.NewInterfaceRegistry())
	types.RegisterKnowledgeQueryServer(router, NewKnowledgeQueryServer(k))
	client := types.NewKnowledgeQueryClient(router)
	req := &types.QueryKnowledgeReceiptRequest{Version: registered.Version}
	got, err := client.Receipt(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, uint64(1), got.Version)
	require.Equal(t, int64(10), got.RegisteredHeight)
	require.Equal(t, actor, got.Authority)
	require.Equal(t, raw, got.Receipt)
	require.Equal(t, fmt.Sprintf("%x", sha256.Sum256(raw)), got.ReceiptSha256)
	require.Equal(t, commitment.Genome, got.GenomeSha256)
	require.Equal(t, commitment.BundleID, got.ProofsSha256)
	require.Equal(t, commitment.Root, got.MerkleRoot)
	require.Equal(t, uint64(26), got.LeafCount)
	got.Receipt[0] = 0
	again, err := client.Receipt(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, raw, again.Receipt)
	after, err := k.knowledge.Get(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, snapshot, after)
}

func TestKnowledgeQueryErrors(t *testing.T) {
	k, ctx, actor, raw := knowledgeFixture(t)
	query := NewKnowledgeQueryServer(k)
	check := func(req *types.QueryKnowledgeReceiptRequest, want codes.Code) {
		t.Helper()
		got, err := query.Receipt(ctx, req)
		require.Nil(t, got)
		require.Equal(t, want, status.Code(err))
	}
	check(nil, codes.InvalidArgument)
	check(&types.QueryKnowledgeReceiptRequest{}, codes.InvalidArgument)
	first := &types.QueryKnowledgeReceiptRequest{Version: 1}
	check(first, codes.NotFound)
	require.NoError(t, k.registerKnowledge(ctx, actor, 0, raw))
	check(&types.QueryKnowledgeReceiptRequest{Version: 2}, codes.NotFound)
	check(&types.QueryKnowledgeReceiptRequest{Version: ^uint64(0)}, codes.NotFound)
	stored, err := k.knowledge.Get(ctx, 1)
	require.NoError(t, err)
	damaged := append([]byte(nil), stored...)
	damaged[len(damaged)-1] = ' '
	require.NoError(t, k.knowledge.Set(ctx, 1, damaged))
	check(first, codes.DataLoss)
}

func TestKnowledgeQueryCacheIsolation(t *testing.T) {
	k, ctx, actor, raw := knowledgeFixture(t)
	cached, commit := ctx.CacheContext()
	require.NoError(t, k.registerKnowledge(cached, actor, 0, raw))
	query := NewKnowledgeQueryServer(k)
	req := &types.QueryKnowledgeReceiptRequest{Version: 1}
	_, err := query.Receipt(cached, req)
	require.NoError(t, err)
	_, err = query.Receipt(ctx, req)
	require.Equal(t, codes.NotFound, status.Code(err))
	commit()
	got, err := query.Receipt(ctx, req)
	require.NoError(t, err)
	require.Equal(t, raw, got.Receipt)
}
