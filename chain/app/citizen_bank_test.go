package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/rand"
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
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
	creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

func TestCitizenBankClaim(t *testing.T) {
	priv := secp256k1.GenPrivKey()
	owner := sdk.AccAddress(priv.PubKey().Address())
	vault := escrow.Vault(owner)
	start := time.Unix(1700000000, 0).UTC()
	open := func(db dbm.DB) (*App, escrow.Keeper, creator.Keeper) {
		t.Cleanup(func() { require.NoError(t, db.Close()) })
		key := storetypes.NewKVStoreKey("citizen_fixture")
		s := creator.Store{Key: storetypes.NewKVStoreKey(creator.ModuleName)}
		a := New(log.NewNopLogger(), db, true, simtestutil.AppOptionsMap{flags.FlagHome: t.TempDir()},
			baseapp.SetChainID(restoreChain), func(b *baseapp.BaseApp) { b.MountStores(key, s.Key) })
		k := escrow.Keeper{Key: key, Bank: a.BankKeeper}
		a.BankKeeper.AppendSendRestriction(k.Observe)
		return a, k, creator.Keeper{Store: s}
	}
	db := dbm.NewMemDB()
	a, deposits, claims := open(db)
	config := simtestutil.DefaultStartUpConfig()
	defer config.DB.Close()
	validators, err := config.ValidatorSet()
	require.NoError(t, err)
	account := authtypes.NewBaseAccount(owner, priv.PubKey(), 0, 0)
	funds := sdk.NewInt64Coin(sdk.DefaultBondDenom, 5000)
	state, err := simtestutil.GenesisStateWithValSet(a.AppCodec(), a.DefaultGenesis(), validators,
		[]authtypes.GenesisAccount{account}, banktypes.Balance{Address: owner.String(), Coins: sdk.NewCoins(funds)})
	require.NoError(t, err)
	raw, err := json.Marshal(state)
	require.NoError(t, err)
	params := *simtestutil.DefaultConsensusParams
	_, err = a.InitChain(&abci.RequestInitChain{ChainId: restoreChain, InitialHeight: 1, Time: start,
		AppStateBytes: raw, ConsensusParams: &params})
	require.NoError(t, err)
	step := func(height int64, txs ...[]byte) []*abci.ExecTxResult {
		t.Helper()
		res, err := a.FinalizeBlock(&abci.RequestFinalizeBlock{Height: height, Time: start.Add(time.Duration(height)*time.Second),
			NextValidatorsHash: validators.Hash(), Txs: txs})
		require.NoError(t, err)
		_, err = a.Commit()
		require.NoError(t, err)
		assertBankSupply(t, a)
		require.Len(t, res.TxResults, len(txs))
		return res.TxResults
	}
	step(1)
	view := func() sdk.Context {
		return a.NewUncachedContext(false, cmtproto.Header{ChainID: restoreChain, Height: a.LastBlockHeight()})
	}
	tx := func(gas uint64, msgs ...sdk.Msg) []byte {
		t.Helper()
		acc := a.AuthKeeper.GetAccount(view(), owner)
		signed, err := simtestutil.GenSignedMockTx(rand.New(rand.NewSource(1)), a.TxConfig(), msgs, nil, gas, restoreChain,
			[]uint64{acc.GetAccountNumber()}, []uint64{acc.GetSequence()}, priv)
		require.NoError(t, err)
		bz, err := a.TxConfig().TxEncoder()(signed)
		require.NoError(t, err)
		return bz
	}
	send := banktypes.NewMsgSend(owner, vault, sdk.NewCoins(escrow.Deposit()))
	require.NotZero(t, step(2, tx(1, send))[0].Code)
	require.NotZero(t, step(3, tx(500000, send, send))[0].Code)
	require.False(t, view().KVStore(deposits.Key).Has(owner))
	require.True(t, a.BankKeeper.GetBalance(view(), owner, funds.Denom).Equal(funds))
	require.True(t, a.BankKeeper.GetBalance(view(), vault, funds.Denom).IsZero())
	seq := a.AuthKeeper.GetAccount(view(), owner).GetSequence()
	valid := tx(500000, send)
	result := step(4, valid)[0]
	require.Zero(t, result.Code, result.Log)
	require.Positive(t, result.GasUsed)
	require.Equal(t, seq+1, a.AuthKeeper.GetAccount(view(), owner).GetSequence())
	require.NotZero(t, step(5, valid)[0].Code)
	require.Equal(t, seq+1, a.AuthKeeper.GetAccount(view(), owner).GetSequence())
	require.NotZero(t, step(6, tx(500000, send))[0].Code)
	require.True(t, a.BankKeeper.GetBalance(view(), owner, funds.Denom).Equal(funds.Sub(escrow.Deposit())))
	require.True(t, a.BankKeeper.GetBalance(view(), vault, funds.Denom).Equal(escrow.Deposit()))

	image := recoveryImage(t, db)
	fresh, err := restoreImage(image, sha256.Sum256(image))
	require.NoError(t, err)
	a, deposits, claims = open(fresh)
	require.Equal(t, int64(6), a.LastBlockHeight())
	assertBankSupply(t, a)
	// Advance only the isolated claim context, not the bank chain clock.
	ctx := view().WithChainID(restoreChain).WithBlockHeight(7).WithBlockTime(time.Unix(start.Unix()+4+lock.Year, 0))
	m := creator.AppModule{Store: claims.Store}
	m.InitGenesis(ctx, nil, m.DefaultGenesis(nil))
	slot := claim.Slot{Row: 2, Position: 1}
	msg, err := creator.ClaimBytes(restoreChain, 7, slot)
	require.NoError(t, err)
	sig, err := priv.Sign(msg)
	require.NoError(t, err)
	batch := []creator.SignedClaim{{Slot: slot, PublicKey: priv.PubKey().Bytes(), Signature: sig}}
	require.Error(t, claims.ClaimFundedBlock(ctx.WithBlockTime(ctx.BlockTime().Add(-time.Second)), deposits, batch))
	short, _ := ctx.CacheContext()
	require.NoError(t, a.BankKeeper.SendCoins(short, vault, owner, sdk.NewCoins(sdk.NewInt64Coin(funds.Denom, 1))))
	require.Error(t, claims.ClaimFundedBlock(short, deposits, batch))
	batch[0].Signature = nil
	require.Error(t, claims.ClaimFundedBlock(ctx, deposits, batch))
	require.Equal(t, m.DefaultGenesis(nil), m.ExportGenesis(ctx, nil))
	batch[0].Signature = sig
	require.NoError(t, claims.ClaimFundedBlock(ctx, deposits, batch))
	snapshot, err := claims.Snapshot(ctx)
	require.NoError(t, err)
	out, err := snapshot.Lookup(ctx, wrapperspb.UInt64(2))
	require.NoError(t, err)
	require.Equal(t, hex.EncodeToString(owner), out.AsMap()["owner"])
	t.Logf("PASS signed bank deposit gas=%d, rollback, replay, restart and funded fixture claim", result.GasUsed)
}
