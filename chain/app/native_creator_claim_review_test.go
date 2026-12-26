//go:build rarity_service

package app

import (
	"bytes"
	"context"
	"fmt"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	sdkmath "cosmossdk.io/math"
	abci "github.com/cometbft/cometbft/abci/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const creatorReviewStore = "creator-claim-review"

// Independent of completed draft funding. The event schedule is a test
// oracle, not a public transaction handler or Creator issuance policy.
type creatorClaimFixture struct {
	key *storetypes.KVStoreKey
	custody, recipient, sponsor sdk.AccAddress
	signer, sponsorKey *secp256k1.PrivKey
	firstPayment []byte
	events []monetary.CreatorClaimEvent
}

func newCreatorClaimFixture() creatorClaimFixture {
	signer, sponsorKey := secp256k1.GenPrivKey(), secp256k1.GenPrivKey()
	vault := sdk.AccAddress(signer.PubKey().Address())
	to := nativeFixtureAddress("creator-claim-recipient")
	first := monetary.NativeCustodyClaim{ID: "creator/first", Module: "creator",
		Custody: hex.EncodeToString(vault), Owner: hex.EncodeToString(to), Units: "12"}
	second := first
	second.ID, second.Units = "creator/second", "3"
	remaining := first
	remaining.Units = "7"
	return creatorClaimFixture{custody: vault, recipient: to, signer: signer, sponsorKey: sponsorKey,
		sponsor: sdk.AccAddress(sponsorKey.PubKey().Address()), events: []monetary.CreatorClaimEvent{
		{Kind: "open", Claim: first, Units: "12", Pin: strings.Repeat("1", 64)},
		{Kind: "open", Claim: second, Units: "3", Pin: strings.Repeat("2", 64)},
		{Kind: "settle", Claim: first, Units: "5", Pin: strings.Repeat("3", 64)},
		{Kind: "settle", Claim: remaining, Units: "7", Pin: strings.Repeat("4", 64)},
		{Kind: "release", Claim: second, Units: "3", Pin: strings.Repeat("5", 64)},
	}}
}

// Opening and release are isolated setup operations. Only signed SDK
// payments can append settlement events through the observer below.
func (f creatorClaimFixture) setup(t *testing.T, a *App, ctx sdk.Context, payer sdk.AccAddress, fee sdkmath.Int, opening bool) {
	t.Helper()
	cache, commit := ctx.CacheContext()
	store := cache.KVStore(f.key)
	key := []byte("journal")
	count := 2
	if opening {
		require.False(t, store.Has(key))
		require.NoError(t, a.BankKeeper.SendCoins(cache, payer, f.custody, vaultCoins(sdkmath.NewInt(20))))
		require.NoError(t, a.BankKeeper.SendCoins(cache, payer, f.sponsor, vaultCoins(fee.MulRaw(8))))
	} else {
		prior, err := json.Marshal(f.events[:4])
		require.NoError(t, err)
		require.Equal(t, prior, store.Get(key))
		count = 5
	}
	balance := a.BankKeeper.GetBalance(cache, f.custody, "uinpi").Amount.String()
	_, err := monetary.ReplayCreatorClaims(hex.EncodeToString(f.custody), "20", balance, f.events[:count])
	require.NoError(t, err)
	raw, err := json.Marshal(f.events[:count])
	require.NoError(t, err)
	store.Set(key, raw)
	commit()
}

// Test-only signer and fee sponsor. The SDK message cache rolls back
// both the journal write and the bank movement on a failed delivery.
func (f *creatorClaimFixture) install(a *App, fee sdkmath.Int) {
	a.BankKeeper.AppendSendRestriction(func(c context.Context, from, to sdk.AccAddress, amount sdk.Coins) (sdk.AccAddress, error) {
		if !from.Equals(f.custody) && !to.Equals(f.custody) {
			return to, nil
		}
		if amount.String() == fee.String()+"uinpi" && ((from.Equals(f.sponsor) && to.Equals(f.custody)) ||
			(from.Equals(f.custody) && to.Equals(authtypes.NewModuleAddress(authtypes.FeeCollectorName)))) {
			return to, nil
		}
		ctx := sdk.UnwrapSDKContext(c)
		if !from.Equals(f.custody) || !to.Equals(f.recipient) || len(ctx.TxBytes()) == 0 {
			return nil, fmt.Errorf("unexpected Creator movement")
		}
		store := ctx.KVStore(f.key)
		key := []byte("journal")
		raw := store.Get(key)
		var events []monetary.CreatorClaimEvent
		if err := json.Unmarshal(raw, &events); err != nil {
			return nil, err
		}
		i := len(events)
		if i < 2 || i > len(f.events) {
			return nil, fmt.Errorf("Creator journal length")
		}
		prior, err := json.Marshal(f.events[:i])
		event := f.events[2]
		if i == 3 {
			event = f.events[3]
		}
		if i >= 4 {
			// A fresh signature cannot reopen the first claim. Check the
			// outstanding roster even when the account still holds funds.
			open, err := monetary.ReplayCreatorClaims(hex.EncodeToString(f.custody), "20", "8", events)
			if err != nil {
				return nil, err
			}
			for _, claim := range open {
				if claim.ID == event.Claim.ID {
					return nil, fmt.Errorf("unexpected outstanding Creator payment")
				}
			}
			return nil, fmt.Errorf("Creator payment already closed")
		}
		if err != nil || !bytes.Equal(prior, raw) || event.Kind != "settle" ||
			event.Pin != vaultTxPin(ctx.TxBytes()) || amount.String() != event.Units+"uinpi" {
			return nil, fmt.Errorf("Creator payment or journal mismatch")
		}
		next, err := json.Marshal(append(events, event))
		if err != nil {
			return nil, err
		}
		store.Set(key, next)
		if ctx.BlockHeight() == 112 {
			return nil, fmt.Errorf("fixture rollback after Creator journal write")
		}
		return to, nil
	})
}

// Preserve the transaction positions and results of the Rarity/Vault test.
// Creator delivery has its own fee payer, sequence and result checks.
func (f *creatorClaimFixture) paymentBlock(t *testing.T, a *App, height int64, txs [][]byte,
	fee sdkmath.Int, sign func(*App, *secp256k1.PrivKey, sdk.Msg) []byte,
	step func(*App, int64, ...[]byte) []*abci.ExecTxResult, view func(*App) sdk.Context) []*abci.ExecTxResult {
	t.Helper()
	ctx := view(a)
	seq := a.AuthKeeper.GetAccount(ctx, f.custody).GetSequence()
	before := a.BankKeeper.GetBalance(ctx, f.sponsor, "uinpi").Amount
	fund := sign(a, f.sponsorKey, banktypes.NewMsgSend(f.sponsor, f.custody, vaultCoins(fee)))
	units := int64(5)
	if height == 114 {
		units = 7
	}
	raw := sign(a, f.signer, banktypes.NewMsgSend(f.custody, f.recipient, vaultCoins(sdkmath.NewInt(units))))
	offset := len(txs)
	txs = append(txs, fund)
	switch height {
	case 112, 113:
		f.events[2].Pin = vaultTxPin(raw)
		if height == 113 {
			f.firstPayment = bytes.Clone(raw)
		}
	case 114:
		f.events[3].Pin = vaultTxPin(raw)
		txs = append(txs, f.firstPayment)
	case 115:
		require.NotEqual(t, f.firstPayment, raw)
	default:
		t.Fatal("unexpected Creator payment height")
	}
	results := step(a, height, append(txs, raw)...)
	require.Zero(t, results[offset].Code, results[offset].Log)
	if height == 114 {
		require.NotZero(t, results[offset+1].Code)
		require.Contains(t, results[offset+1].Log, "sequence")
	}
	payment := results[len(results)-1]
	switch height {
	case 112:
		require.NotZero(t, payment.Code)
		require.Contains(t, payment.Log, "fixture rollback after Creator journal write")
	case 115:
		require.NotZero(t, payment.Code)
		require.Contains(t, payment.Log, "Creator payment already closed")
	default:
		require.Zero(t, payment.Code, payment.Log)
	}
	after := view(a)
	require.Equal(t, seq+1, a.AuthKeeper.GetAccount(after, f.custody).GetSequence())
	require.Equal(t, before.Sub(fee.MulRaw(2)).String(), a.BankKeeper.GetBalance(after, f.sponsor, "uinpi").Amount.String())
	t.Logf("signed Creator H%d: sequence=%d, code=%d, sponsor debit=%s", height, seq+1, payment.Code, fee.MulRaw(2))
	return results[:offset]
}

func (f creatorClaimFixture) prove(t *testing.T, a *App, id monetary.NativeCheckpointIdentity, bank monetary.EVMNativeSnapshot) monetary.NativeCustodySource {
	t.Helper()
	key := []byte("journal")
	q, err := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+creatorReviewStore+"/key", Height: id.StateHeight, Data: key, Prove: true})
	require.NoError(t, err)
	require.Zero(t, q.Code, q.Log)
	require.Equal(t, id.StateHeight, q.Height)
	root, err := hex.DecodeString(id.AppHash)
	require.NoError(t, err)
	row := money.MonetaryStateValue{Key: q.Key, Value: q.Value, Proof: q.ProofOps}
	require.NoError(t, money.VerifyReviewMembership(root, creatorReviewStore, key, row))
	var events []monetary.CreatorClaimEvent
	require.NoError(t, json.Unmarshal(row.Value, &events))
	index := int(id.StateHeight - 112)
	expected, err := json.Marshal(f.events[:2+index])
	require.NoError(t, err)
	require.Equal(t, expected, row.Value)
	balance := bank.Balances[hex.EncodeToString(f.custody)]
	paid := bank.Balances[hex.EncodeToString(f.recipient)]
	if paid == "" {
		paid = "0"
	}
	require.Equal(t, []string{"0", "5", "12", "12"}[index], paid)
	claims, err := monetary.ReplayCreatorClaims(hex.EncodeToString(f.custody), "20", balance, events)
	require.NoError(t, err)
	require.Len(t, claims, []int{2, 2, 1, 0}[index])
	if index < 2 {
		require.Equal(t, []string{"12", "7"}[index], claims[0].Units)
	}
	if index < 3 {
		require.Equal(t, f.events[1].Claim, claims[len(claims)-1])
	}
	t.Logf("Creator H%d: open=%d paid=%s custody=%s", id.StateHeight, len(claims), paid, balance)
	return monetary.NativeCustodySource{Identity: id, Module: "creator", Claims: claims}
}
