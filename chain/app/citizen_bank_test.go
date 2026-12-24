package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
 "github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
 factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/keeper"
)

// Simulate damaged bank coverage without disabling the debit restriction.
type shortBank struct{ escrow.Bank }

func (b shortBank) GetBalance(ctx context.Context, addr sdk.AccAddress, denom string) sdk.Coin {
	return b.Bank.GetBalance(ctx, addr, denom).Sub(sdk.NewInt64Coin(denom, 1))
}

func TestCitizenBankClaim(t *testing.T) {
	priv := secp256k1.GenPrivKey()
	owner := sdk.AccAddress(priv.PubKey().Address())
	peerKey := secp256k1.GenPrivKey()
	peer := sdk.AccAddress(peerKey.PubKey().Address())
	vault := escrow.Vault(owner)
	start := time.Unix(1700000000, 0).UTC()
	var factoryKey *storetypes.KVStoreKey
	open := func(db dbm.DB) (*App, escrow.Keeper, creator.Keeper) {
		t.Cleanup(func() { require.NoError(t, db.Close()) })
		key := storetypes.NewKVStoreKey("citizen_fixture")
		s := creator.Store{Key: storetypes.NewKVStoreKey(creator.ModuleName)}
		factoryKey = storetypes.NewKVStoreKey(factory.ModuleName)
		a := New(log.NewNopLogger(), db, true, simtestutil.AppOptionsMap{flags.FlagHome: t.TempDir()},
			baseapp.SetChainID(restoreChain), func(b *baseapp.BaseApp) { b.MountStores(key, s.Key, factoryKey) })
		k := escrow.Keeper{Key: key, Bank: a.BankKeeper}
		a.BankKeeper.AppendSendRestriction(k.Observe)
		claims := creator.Keeper{Store: s}
		fixtureServer{k, claims}.register(a)
		return a, k, claims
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
		[]authtypes.GenesisAccount{account, authtypes.NewBaseAccount(peer, peerKey.PubKey(), 1, 0)},
		banktypes.Balance{Address: owner.String(), Coins: sdk.NewCoins(funds)},
		banktypes.Balance{Address: peer.String(), Coins: sdk.NewCoins(funds)})
	require.NoError(t, err)
	genesis, expected := loadProductionGenesis(t)
	state["pyramid"] = a.AppCodec().MustMarshalJSON(genesis)
	raw, err := json.Marshal(state)
	require.NoError(t, err)
	params := *simtestutil.DefaultConsensusParams
	_, err = a.InitChain(&abci.RequestInitChain{ChainId: restoreChain, InitialHeight: 1, Time: start,
		AppStateBytes: raw, ConsensusParams: &params})
	require.NoError(t, err)
	offset := time.Duration(0)
	step := func(height int64, txs ...[]byte) []*abci.ExecTxResult {
		t.Helper()
		res, err := a.FinalizeBlock(&abci.RequestFinalizeBlock{Height: height, Time: start.Add(time.Duration(height)*time.Second + offset),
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
	sign := func(key *secp256k1.PrivKey, gas uint64, msgs ...sdk.Msg) []byte {
		t.Helper()
		addr := owner
		if key == peerKey {
			addr = peer
		}
		acc := a.AuthKeeper.GetAccount(view(), addr)
		signed, err := simtestutil.GenSignedMockTx(rand.New(rand.NewSource(1)), a.TxConfig(), msgs, nil, gas, restoreChain,
			[]uint64{acc.GetAccountNumber()}, []uint64{acc.GetSequence()}, key)
		require.NoError(t, err)
		bz, err := a.TxConfig().TxEncoder()(signed)
		require.NoError(t, err)
		return bz
	}
	tx := func(gas uint64, msgs ...sdk.Msg) []byte {
		return sign(priv, gas, msgs...)
	}
	send := banktypes.NewMsgSend(owner, vault, sdk.NewCoins(escrow.Deposit()))
	require.NotZero(t, step(2, tx(1, send))[0].Code)
	require.NotZero(t, step(3, tx(500000, send, send))[0].Code)
	require.False(t, view().KVStore(deposits.Key).Has(owner))
	require.Equal(t, funds, a.BankKeeper.GetBalance(view(), owner, funds.Denom))
	require.True(t, a.BankKeeper.GetBalance(view(), vault, funds.Denom).IsZero())
	seq := a.AuthKeeper.GetAccount(view(), owner).GetSequence()
	valid := tx(500000, send)
	peerSend := banktypes.NewMsgSend(peer, escrow.Vault(peer), sdk.NewCoins(escrow.Deposit()))
	paid := step(4, valid, sign(peerKey, 500000, peerSend))
	require.Zero(t, paid[1].Code, paid[1].Log)
	result := paid[0]
	require.Zero(t, result.Code, result.Log)
	require.Positive(t, result.GasUsed)
	require.Equal(t, seq+1, a.AuthKeeper.GetAccount(view(), owner).GetSequence())
	require.NotZero(t, step(5, valid)[0].Code)
	require.Equal(t, seq+1, a.AuthKeeper.GetAccount(view(), owner).GetSequence())
	require.NotZero(t, step(6, tx(500000, send))[0].Code)
	require.Equal(t, funds.Sub(escrow.Deposit()), a.BankKeeper.GetBalance(view(), owner, funds.Denom))
	require.Equal(t, escrow.Deposit(), a.BankKeeper.GetBalance(view(), vault, funds.Denom))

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
	require.Error(t, a.BankKeeper.SendCoins(short, vault, owner, sdk.NewCoins(sdk.NewInt64Coin(funds.Denom, 1))))
	require.Equal(t, escrow.Deposit(), a.BankKeeper.GetBalance(short, vault, funds.Denom))
	damaged := deposits
	damaged.Bank = shortBank{deposits.Bank}
	require.ErrorContains(t, claims.ClaimFundedBlock(short, damaged, batch), "underfunded")
	require.ErrorContains(t, damaged.Release(short, owner), "underfunded")
	// A restored owner history and sufficient bank balance are not enough
	// if the reverse vault binding is absent or points to another owner.
	for _, binding := range [][]byte{nil, peer} {
		broken, _ := ctx.CacheContext()
		kv := broken.KVStore(deposits.Key)
		if binding == nil {
			kv.Delete(vault)
		} else {
			kv.Set(vault, binding)
		}
		_, err := deposits.Eligible(broken, owner)
		require.ErrorContains(t, err, "vault binding")
		require.ErrorContains(t, claims.ClaimFundedBlock(broken, deposits, batch), "vault binding")
		require.ErrorContains(t, deposits.Release(broken, owner), "vault binding")
	}
	_, err = deposits.Eligible(ctx, owner)
	require.NoError(t, err)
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

	// Read-only charter review over an isolated cache, with actual bank
	// coverage and the prior funded claim. This is not a signed project
	// creation Msg, token creation, or committed future block.
	projectCtx, _ := ctx.CacheContext()
	projectCtx = projectCtx.WithBlockHeight(8).WithBlockTime(ctx.BlockTime().Add(30*24*time.Hour))
	ownerID := hex.EncodeToString(owner)
	req := registry.Request{Caller:ownerID, Slot:2, Name:"pitrone", Cap:"1000000", Decimals:6}
	require.NoError(t, claims.Store.Apply(projectCtx, projectCtx.BlockTime().Unix(), nil, []registry.Request{req}))
	require.NoError(t, claims.Store.Manage(projectCtx, owner,
		creator.ProjectAction{Kind:"bind", Project:"pitrone", Creator:"studio"},
		creator.ProjectAction{Kind:"activate", Project:"pitrone"}))
	denom := "factory/"+ownerID+"/pitrone"
	beforeReview, err := claims.Store.ExportGenesis(projectCtx)
	require.NoError(t, err)
	authority, err := claims.ReviewTokenAuthority(projectCtx, deposits, owner, "pitrone", denom)
	require.NoError(t, err)
	require.Equal(t, denom, authority.Denom)
	require.Equal(t, ownerID, authority.Owner)
	require.EqualValues(t, 2, authority.Slot)
	_, err = claims.ReviewTokenAuthority(projectCtx, deposits, peer, "pitrone", denom)
	require.Error(t, err)
	_, err = claims.ReviewTokenAuthority(projectCtx, damaged, owner, "pitrone", denom)
	require.ErrorContains(t, err, "underfunded")
	// Register the charter against the actual SDK BankKeeper in an
	// unpublished cache. No factory module permissions are installed,
	// so no successful Mint/Burn path is invoked here.
	factoryKeeper, err := factory.New(factoryKey, a.BankKeeper, claims, deposits, restoreChain)
	require.NoError(t, err)
	registerID := fmt.Sprintf("%064x", 1)
	registered, err := factoryKeeper.Register(projectCtx, owner, registerID, "pitrone", "pitrone")
	require.NoError(t, err)
	require.Equal(t, denom, registered.Record.Denom)
	require.Equal(t, req.Cap, registered.Record.Cap)
	require.True(t, a.BankKeeper.GetSupply(projectCtx, denom).IsZero())
	_, err = factoryKeeper.Register(projectCtx, owner, registerID, "pitrone", "pitrone")
	require.ErrorContains(t, err, "replay")
	_, err = factoryKeeper.Register(projectCtx, owner, fmt.Sprintf("%064x", 2), "pitrone", "pitrone")
	require.Error(t, err)
	require.False(t, ctx.KVStore(factoryKey).Has([]byte("record/"+denom)))
	afterReview, err := claims.Store.ExportGenesis(projectCtx)
	require.NoError(t, err)
	require.Equal(t, beforeReview, afterReview)
	require.ErrorContains(t, claims.ReleaseFromSDK(projectCtx, deposits, owner), "project opening second")
 require.NoError(t, claims.ReleaseFromSDK(projectCtx.WithBlockTime(projectCtx.BlockTime().Add(time.Second)), deposits, owner))
	_, err = claims.ReviewTokenAuthority(projectCtx, deposits, owner, "pitrone", denom)
	require.Error(t, err)
	require.Equal(t, escrow.Deposit(), a.BankKeeper.GetBalance(ctx, vault, funds.Denom))
	_, err = factoryKeeper.Execute(projectCtx, owner, fmt.Sprintf("%064x", 3), denom, "mint", "1")
	require.Error(t, err)
	stillRegistered, err := factoryKeeper.State(projectCtx, denom)
	require.NoError(t, err)
	require.Equal(t, registered, stillRegistered)
	require.True(t, a.BankKeeper.GetSupply(projectCtx, denom).IsZero())

	// Replay the same height-6 image through the SDK Msg router and real commits.
	second, err := restoreImage(image, sha256.Sum256(image))
	require.NoError(t, err)
	a, deposits, claims = open(second)
	m = creator.AppModule{Store: claims.Store}
	m.InitGenesis(view(), nil, m.DefaultGenesis(nil))
	release := &MsgReleaseCitizen{Owner: owner.String()}
	request := &MsgClaimSlot{Owner: owner.String(), Row: 2, Position: 1}
	const gas = 1000000
	require.NotZero(t, step(7, tx(gas, release))[0].Code)
	require.NotZero(t, step(8, tx(gas, request))[0].Code)
	offset = time.Duration(lock.Year-5)*time.Second
	foreign := secp256k1.GenPrivKey()
	before := a.AuthKeeper.GetAccount(view(), owner).GetSequence()
	rejected := step(9, tx(1, request), sign(foreign, gas, request), sign(foreign, gas, release))
	for _, r := range rejected {
		require.NotZero(t, r.Code)
	}
	require.Equal(t, before, a.AuthKeeper.GetAccount(view(), owner).GetSequence())
	require.Equal(t, escrow.Deposit(), a.BankKeeper.GetBalance(view(), vault, funds.Denom))
	require.Equal(t, m.DefaultGenesis(nil), m.ExportGenesis(view(), nil))
	signedClaim := tx(gas, request)
	peerClaim := &MsgClaimSlot{Owner: peer.String(), Row: 2, Position: 2}
	block := step(10, signedClaim, sign(peerKey, gas, peerClaim))
	require.Zero(t, block[1].Code, block[1].Log)
	got := block[0]
	require.Zero(t, got.Code, got.Log)
	require.Positive(t, got.GasUsed)
	require.NotZero(t, step(11, signedClaim)[0].Code)
	require.NotZero(t, step(12, tx(gas, request))[0].Code)
	require.NotZero(t, step(13, tx(gas, release, release))[0].Code)
	require.Equal(t, escrow.Deposit(), a.BankKeeper.GetBalance(view(), vault, funds.Denom))
	refund := step(14, tx(gas, release))[0]
	require.Zero(t, refund.Code, refund.Log)
	require.Equal(t, funds, a.BankKeeper.GetBalance(view(), owner, funds.Denom))
	require.True(t, a.BankKeeper.GetBalance(view(), vault, funds.Denom).IsZero())
	require.NotZero(t, step(15, tx(gas, release))[0].Code)
	require.Zero(t, step(16, tx(gas, send))[0].Code)
	request.Position = 3
	require.NotZero(t, step(17, tx(gas, request))[0].Code)
	reload := recoveryImage(t, second)
	restarted, err := restoreImage(reload, sha256.Sum256(reload))
	require.NoError(t, err)
	a, deposits, claims = open(restarted)
	offset += time.Duration(lock.Year-3)*time.Second
	require.NotZero(t, step(18, tx(gas, request))[0].Code)
	again := step(19, tx(gas, request))[0]
	require.Zero(t, again.Code, again.Log)
	v, err := claims.Snapshot(view())
	require.NoError(t, err)
	for _, id := range []uint64{2, 4} {
		entry, err := v.Lookup(view(), wrapperspb.UInt64(id))
		require.NoError(t, err)
		require.Equal(t, hex.EncodeToString(owner), entry.AsMap()["owner"])
	}
	// Both signers can claim in one block. Failed batches leave no reservation.
	first := &MsgClaimSlot{Owner: owner.String(), Row: 3, Position: 1}
	last := &MsgClaimSlot{Owner: owner.String(), Row: 3, Position: 2}
	require.NotZero(t, step(20, tx(gas, first, last))[0].Code)
	require.NotZero(t, step(21, tx(gas, first, release))[0].Code)
	_, err = claims.ReceiptFor(view(), expected.GenesisSlotRoot[:], 5)
	require.Error(t, err)
	payment := banktypes.NewMsgSend(owner, peer, sdk.NewCoins(sdk.NewInt64Coin(funds.Denom, 1)))
	peerClaim.Row, peerClaim.Position = 3, 1
	race := step(22, tx(gas, payment, first), sign(peerKey, gas, peerClaim))
	require.Zero(t, race[0].Code, race[0].Log)
	require.NotZero(t, race[1].Code)
	receipt, err := claims.ReceiptFor(view(), expected.GenesisSlotRoot[:], 5)
	require.NoError(t, err)
	require.Equal(t, uint64(22), receipt.Height)
	require.Equal(t, uint64(0), receipt.TxIndex)
	require.Equal(t, uint64(1), receipt.MsgIndex)
	require.Equal(t, hex.EncodeToString(owner), receipt.Owner)
	earlier, err := claims.ReceiptFor(view(), expected.GenesisSlotRoot[:], 3)
	require.NoError(t, err)
	require.Equal(t, uint64(1), earlier.TxIndex)
	require.Equal(t, hex.EncodeToString(peer), earlier.Owner)
	payload, err := receipt.SignBytes()
	require.NoError(t, err)
	proof, err := priv.Sign(payload)
	require.NoError(t, err)
	saved := recoveryImage(t, restarted)
	finalDB, err := restoreImage(saved, sha256.Sum256(saved))
	require.NoError(t, err)
	a, _, claims = open(finalDB)
	restored, err := claims.ReceiptFor(view(), expected.GenesisSlotRoot[:], 5)
	require.NoError(t, err)
	require.True(t, receipt.Verify(restored, priv.PubKey().Bytes(), proof))
	// A receipt is only valid for the exact expected chain, root, owner and position.
	require.False(t, receipt.Verify(restored, peerKey.PubKey().Bytes(), proof))
	badSig := append([]byte(nil), proof...)
	badSig[0] ^= 1
	require.False(t, receipt.Verify(restored, priv.PubKey().Bytes(), badSig))
	for _, changed := range []creator.Receipt{
		func() creator.Receipt { r := restored; r.ChainID += "-other"; return r }(),
		func() creator.Receipt { r := restored; r.TxIndex++; return r }(),
		func() creator.Receipt { r := restored; r.MsgIndex++; return r }(),
		func() creator.Receipt { r := restored; r.Height++; return r }(),
		func() creator.Receipt { r := restored; r.Root = hex.EncodeToString(make([]byte, 32)); return r }(),
	} {
		require.False(t, receipt.Verify(changed, priv.PubKey().Bytes(), proof))
		require.False(t, changed.Verify(changed, priv.PubKey().Bytes(), proof))
	}
	pyramid, _ := exportPyramidGenesis(t, a)
	assertProductionGenesisEquivalent(t, expected, pyramid)
	t.Log("PASS two signers, rollback, competing claims and restored receipt at 22/0/1")
	t.Logf("PASS SDK MsgClaimSlot gas=%d, release gas=%d, re-lock and restart", got.GasUsed, refund.GasUsed)
}
