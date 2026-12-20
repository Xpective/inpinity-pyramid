package store

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net"
	"testing"
	"time"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
)

func signed(t *testing.T, ctx sdk.Context, key *secp256k1.PrivKey, position uint64) SignedClaim {
	t.Helper()
	slot := claim.Slot{Row: 2, Position: position}
	msg, err := ClaimBytes(ctx.ChainID(), ctx.BlockHeight(), slot)
	require.NoError(t, err)
	sig, err := key.Sign(msg)
	require.NoError(t, err)
	return SignedClaim{Slot: slot, PublicKey: key.PubKey().Bytes(), Signature: sig}
}

func TestCreatorSignedBlock(t *testing.T) {
	s, ctx, ms := mount(t, dbm.NewMemDB())
	k := Keeper{Store: s}
	ctx = ctx.WithChainID("fixture").WithBlockHeight(10).WithBlockTime(time.Unix(at, 0))
	var g Genesis
	require.NoError(t, json.Unmarshal(seed(t), &g))
	h := g.Evidence.Locks[owner]
	delete(g.Evidence.Locks, owner)
	a, b := secp256k1.GenPrivKey(), secp256k1.GenPrivKey()
	for _, key := range []*secp256k1.PrivKey{a, b} {
		h.Owner = hex.EncodeToString(key.PubKey().Address())
		g.Evidence.Locks[h.Owner] = h
	}
	require.NoError(t, s.InitGenesis(ctx, encode(t, g)))
	ms.Commit()
	before, err := s.ExportGenesis(ctx)
	require.NoError(t, err)
	first := signed(t, ctx, a, 1)
	second := signed(t, ctx, b, 3)
	changed := first
	changed.Slot.Position = 2
	wrong := first
	wrong.PublicKey = second.PublicKey
	bad := first
	bad.Signature = nil
	for _, batch := range [][]SignedClaim{
		nil, make([]SignedClaim, MaxClaimsPerBlock+1), {wrong}, {changed}, {bad},
		{first, signed(t, ctx, a, 3)}, {first, signed(t, ctx, b, 1)},
		{first, signed(t, ctx, secp256k1.GenPrivKey(), 3)},
	} {
		require.Error(t, k.ClaimBlock(ctx, batch))
	}
	require.Error(t, k.ClaimBlock(ctx.WithChainID("other"), []SignedClaim{first}))
	require.Error(t, k.ClaimBlock(ctx.WithBlockHeight(11), []SignedClaim{first}))
	after, err := s.ExportGenesis(ctx)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.NoError(t, k.ClaimBlock(ctx, []SignedClaim{first, second}))
	ms.Commit()
	next := ctx.WithBlockHeight(11).WithBlockTime(time.Unix(at+1, 0))
	require.Error(t, k.ClaimBlock(next, []SignedClaim{first}))
	require.ErrorIs(t, k.ClaimBlock(next, []SignedClaim{signed(t, next, a, 1)}), claim.ErrRepeat)
	require.ErrorIs(t, k.ClaimBlock(next, []SignedClaim{signed(t, next, b, 1)}), claim.ErrOwner)
	v, err := k.Snapshot(ctx)
	require.NoError(t, err)
	require.Equal(t, hex.EncodeToString(a.PubKey().Address()), v.slots[2].owner)
	require.Equal(t, hex.EncodeToString(b.PubKey().Address()), v.slots[4].owner)
}

func TestCreatorLookupGRPC(t *testing.T) {
	s, ctx, ms := mount(t, dbm.NewMemDB())
	k := Keeper{Store: s}
	require.NoError(t, s.InitGenesis(ctx, seed(t)))
	txs, req := inputs()
	require.NoError(t, s.Apply(ctx, at, txs, nil))
	ms.Commit()
	old, err := k.Snapshot(ctx)
	require.NoError(t, err)
	require.NoError(t, s.Apply(ctx, now, nil, req))
	ms.Commit()
	v, err := k.Snapshot(ctx)
	require.NoError(t, err)
	require.Empty(t, old.slots[2].denom)
	lis := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	v.Register(server)
	go server.Serve(lis)
	defer server.Stop()
	conn, err := grpc.NewClient("passthrough:///creator", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(c context.Context, _ string) (net.Conn, error) { return lis.DialContext(c) }))
	require.NoError(t, err)
	defer conn.Close()
	c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for id, code := range map[uint64]codes.Code{0: codes.InvalidArgument, 1_000_001: codes.InvalidArgument,
		3: codes.NotFound, 2: codes.OK, 4: codes.OK} {
		var out structpb.Struct
		err := conn.Invoke(c, LookupMethod, wrapperspb.UInt64(id), &out)
		require.Equal(t, code, status.Code(err), "slot %d: %v", id, err)
		if code == codes.OK {
			fields := out.AsMap()
			require.Len(t, fields, 5)
			require.Equal(t, owner, fields["owner"])
			if id == 2 {
				require.Equal(t, "pending", fields["project_status"])
				require.NotEmpty(t, fields["project_denom"])
			} else {
				require.Empty(t, fields["project_denom"])
			}
		}
	}
	ctx.KVStore(s.Key).Set([]byte(claimsKey), []byte("{}"))
	_, err = k.Snapshot(ctx)
	require.Error(t, err)
}
