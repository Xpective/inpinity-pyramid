package app

// This message, store and router exist only in SDK tests, not chaind.
import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	gogo "github.com/cosmos/gogoproto/proto"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/stateproof"
	"google.golang.org/grpc"
)

type MsgBundleAnchorFixture struct {
	Owner     string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
	Candidate string `protobuf:"bytes,2,opt,name=candidate,proto3" json:"candidate,omitempty"`
	Manifest  string `protobuf:"bytes,3,opt,name=manifest,proto3" json:"manifest,omitempty"`
	Pin       string `protobuf:"bytes,4,opt,name=pin,proto3" json:"pin,omitempty"`
}

func (m *MsgBundleAnchorFixture) Reset()                    { *m = MsgBundleAnchorFixture{} }
func (*MsgBundleAnchorFixture) ProtoMessage()               {}
func (m *MsgBundleAnchorFixture) String() string            { return gogo.CompactTextString(m) }
func (*MsgBundleAnchorFixture) Descriptor() ([]byte, []int) { return fixtureDescriptor, []int{10} }

type fixtureKnowledgeHandler func(sdk.Context, sdk.AccAddress, *MsgBundleAnchorFixture) error

func fixtureKnowledgeMethod(f fixtureKnowledgeHandler) grpc.MethodDesc {
	return grpc.MethodDesc{MethodName: "BundleAnchorFixture", Handler: func(server any, ctx context.Context, decode func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
		req := new(MsgBundleAnchorFixture)
		if e := decode(req); e != nil {
			return nil, e
		}
		call := func(c context.Context, m any) (any, error) {
			if f == nil {
				return nil, fmt.Errorf("bundle anchor fixture disabled")
			}
			v := m.(*MsgBundleAnchorFixture)
			owner, e := sdk.AccAddressFromBech32(v.Owner)
			if e != nil || len(owner) != 20 || owner.String() != v.Owner {
				return nil, fmt.Errorf("noncanonical bundle signer")
			}
			if e = f(sdk.UnwrapSDKContext(c), owner, v); e != nil {
				return nil, e
			}
			return &CitizenResponse{}, nil
		}
		if interceptor == nil {
			return call(ctx, req)
		}
		return interceptor(ctx, req, &grpc.UnaryServerInfo{Server: server, FullMethod: "/" + fixturePkg + ".Msg/BundleAnchorFixture"}, call)
	}}
}

func registerBundleFixture(ctx sdk.Context, key *storetypes.KVStoreKey, owner sdk.AccAddress, msg *MsgBundleAnchorFixture) error {
	if key == nil || key.Name() != "public_bundle_anchor_fixture" || ctx.BlockHeight() < 1 {
		return fmt.Errorf("bundle fixture context")
	}
	c, e := commitment.VerifyBundleAnchorCandidate(strings.NewReader(msg.Candidate), strings.NewReader(msg.Manifest), msg.Pin)
	if e != nil {
		return e
	}
	cache, write := ctx.CacheContext()
	kv := cache.KVStore(key)
	publication := func(p string) []byte { return []byte("publication/" + p) }
	headKey := []byte("head/" + c.Listing)
	read := func(p string) (*commitment.BundleRegistration, error) {
		if p == "" {
			return nil, nil
		}
		raw := kv.Get(publication(p))
		var r commitment.BundleRegistration
		if len(raw) == 0 || len(raw) > 4096 || json.Unmarshal(raw, &r) != nil || r.Anchor.Publication != p {
			return nil, fmt.Errorf("missing bundle record")
		}
		return &r, nil
	}
	head, e := read(string(kv.Get(headKey)))
	if e != nil {
		return e
	}
	fork, e := read(c.Fork)
	if e != nil {
		return e
	}
	r, e := commitment.PlanBundleRegistration(strings.NewReader(msg.Candidate), strings.NewReader(msg.Manifest), msg.Pin, ctx.ChainID(), ctx.BlockHeight(), ctx.BlockTime(), owner, head, fork, kv.Has(publication(c.Publication)))
	if e != nil {
		return e
	}
	raw, e := json.Marshal(r)
	if e != nil {
		return e
	}
	kv.Set(publication(c.Publication), raw)
	kv.Set(headKey, []byte(c.Publication))
	write()
	return nil
}

func TestSignedPublicBundleAnchorFixture(t *testing.T) {
	db := dbm.NewMemDB()
	defer db.Close()
	key := storetypes.NewKVStoreKey("public_bundle_anchor_fixture")
	a := New(log.NewNopLogger(), db, true, simtestutil.AppOptionsMap{flags.FlagHome: t.TempDir()}, baseapp.SetChainID(restoreChain), func(b *baseapp.BaseApp) { b.MountStores(key) })
	fixtureServer{}.registerWithKnowledge(a, nil, nil, nil, func(c sdk.Context, o sdk.AccAddress, m *MsgBundleAnchorFixture) error {
		return registerBundleFixture(c, key, o, m)
	})
	pk, other := secp256k1.GenPrivKey(), secp256k1.GenPrivKey()
	owner, peer := sdk.AccAddress(pk.PubKey().Address()), sdk.AccAddress(other.PubKey().Address())
	cfg := simtestutil.DefaultStartUpConfig()
	defer cfg.DB.Close()
	vals, e := cfg.ValidatorSet()
	require.NoError(t, e)
	funds := sdk.NewInt64Coin("uinpi", 100)
	state, e := simtestutil.GenesisStateWithValSet(a.AppCodec(), a.DefaultGenesis(), vals, []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner, pk.PubKey(), 0, 0), authtypes.NewBaseAccount(peer, other.PubKey(), 1, 0)}, banktypes.Balance{Address: owner.String(), Coins: sdk.NewCoins(funds)}, banktypes.Balance{Address: peer.String(), Coins: sdk.NewCoins(funds)})
	require.NoError(t, e)
	g, _ := loadProductionGenesis(t)
	state["pyramid"] = a.AppCodec().MustMarshalJSON(g)
	raw, e := json.Marshal(state)
	require.NoError(t, e)
	start := time.Unix(1700000000, 0).UTC()
	params := *simtestutil.DefaultConsensusParams
	_, e = a.InitChain(&abci.RequestInitChain{ChainId: restoreChain, InitialHeight: 1, Time: start, AppStateBytes: raw, ConsensusParams: &params})
	require.NoError(t, e)
	step := func(h int64, txs ...[]byte) []*abci.ExecTxResult {
		t.Helper()
		out, e := a.FinalizeBlock(&abci.RequestFinalizeBlock{Height: h, Time: start.Add(time.Duration(h) * time.Second), NextValidatorsHash: vals.Hash(), Txs: txs})
		require.NoError(t, e)
		_, e = a.Commit()
		require.NoError(t, e)
		return out.TxResults
	}
	step(1)
	view := func() sdk.Context {
		return a.NewUncachedContext(false, cmtproto.Header{ChainID: restoreChain, Height: a.LastBlockHeight()})
	}
	sign := func(key *secp256k1.PrivKey, addr sdk.AccAddress, msgs ...sdk.Msg) []byte {
		t.Helper()
		acc := a.AuthKeeper.GetAccount(view(), addr)
		require.NotNil(t, acc)
		tx, e := simtestutil.GenSignedMockTx(rand.New(rand.NewSource(1)), a.TxConfig(), msgs, nil, 1000000, restoreChain, []uint64{acc.GetAccountNumber()}, []uint64{acc.GetSequence()}, key)
		require.NoError(t, e)
		bz, e := a.TxConfig().TxEncoder()(tx)
		require.NoError(t, e)
		return bz
	}
	makeMsg := func(addr sdk.AccAddress, listing, pub, previous, fork string, rev uint64) *MsgBundleAnchorFixture {
		t.Helper()
		m := commitment.BundleManifest{Algorithm: "sha256-ordered-v1", Count: 1, Publication: pub, Root: strings.Repeat("a", 64), Schema: commitment.BundleManifestSchema}
		mb, e := json.Marshal(m)
		require.NoError(t, e)
		c := commitment.BundleAnchorCandidate{Count: 1, Fork: fork, Listing: listing, ManifestPin: fmt.Sprintf("%x", sha256.Sum256(mb)), Previous: previous, Publication: pub, Publisher: hex.EncodeToString(addr), Revision: rev, Root: m.Root, Schema: commitment.BundleAnchorSchema}
		cb, e := json.Marshal(c)
		require.NoError(t, e)
		return &MsgBundleAnchorFixture{Owner: addr.String(), Candidate: string(cb), Manifest: string(mb), Pin: fmt.Sprintf("%x", sha256.Sum256(cb))}
	}
	p1, p2, p3 := strings.Repeat("1", 64), strings.Repeat("2", 64), strings.Repeat("3", 64)
	first := makeMsg(owner, "demo", p1, "", "", 1)
	second := makeMsg(owner, "demo", p2, p1, "", 2)
	require.NotZero(t, step(2, sign(pk, owner, first, first))[0].Code)
	require.False(t, view().KVStore(key).Has([]byte("head/demo")))
	require.Zero(t, step(3, sign(pk, owner, first))[0].Code)
	require.Equal(t, p1, string(view().KVStore(key).Get([]byte("head/demo"))))
	require.NotZero(t, step(4, sign(other, peer, second))[0].Code)
	require.Equal(t, p1, string(view().KVStore(key).Get([]byte("head/demo"))))
	require.Zero(t, step(5, sign(pk, owner, second))[0].Code)
	require.Equal(t, p2, string(view().KVStore(key).Get([]byte("head/demo"))))
	fork := makeMsg(peer, "fork", p3, "", p1, 1)
	require.Zero(t, step(6, sign(other, peer, fork))[0].Code)
	q, e := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/public_bundle_anchor_fixture/key", Data: []byte("publication/" + p1), Height: 6, Prove: true})
	require.NoError(t, e)
	require.Zero(t, q.Code, q.Log)
	require.NotNil(t, q.ProofOps)
	require.True(t, bytes.Equal(q.Value, view().KVStore(key).Get([]byte("publication/"+p1))))
	read := func(p string) stateproof.Evidence {
		r, e := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/public_bundle_anchor_fixture/key", Data: []byte("publication/" + p), Height: 6, Prove: true})
		require.NoError(t, e)
		require.Zero(t, r.Code, r.Log)
		require.EqualValues(t, 6, r.Height)
		return stateproof.Evidence{Key: r.Key, Value: r.Value, Proof: r.ProofOps}
	}
	h := stateproof.BundleTimeHead{ChainID: restoreChain, GenesisHash: strings.Repeat("a", 64), StateHeight: 6, HeaderHeight: 7, BlockTime: start.Add(6 * time.Second).Unix(), AppHash: bytes.Clone(a.LastCommitID().Hash)}
	root, selected := read(p1), read(p3)
	r, e := stateproof.VerifyBundleTime(h, p1, p3, root, selected)
	require.NoError(t, e)
	require.Equal(t, start.Add(3*time.Second).Unix(), r.FirstPublished)
	bad := h
	bad.AppHash = bytes.Repeat([]byte{1}, 32)
	_, e = stateproof.VerifyBundleTime(bad, p1, p3, root, selected)
	require.Error(t, e)
	_, e = stateproof.VerifyBundleTime(h, p1, p2, root, selected)
	require.Error(t, e)
	bad = h
	bad.HeaderHeight = 6
	_, e = stateproof.VerifyBundleTime(bad, p1, p3, root, selected)
	require.Error(t, e)
	for _, p := range []string{p1, p2, p3} {
		var record commitment.BundleRegistration
		require.NoError(t, json.Unmarshal(view().KVStore(key).Get([]byte("publication/"+p)), &record))
		require.Equal(t, p1, record.FamilyRoot)
		require.Equal(t, start.Add(3*time.Second).Unix(), record.FirstPublished)
	}
	require.Equal(t, funds, a.BankKeeper.GetBalance(view(), owner, "uinpi"))
	require.Equal(t, funds, a.BankKeeper.GetBalance(view(), peer, "uinpi"))
}
