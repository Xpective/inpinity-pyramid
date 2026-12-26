//go:build rarity_service

package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	sdkmath "cosmossdk.io/math"
	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

type jointVaultFixture struct {
	key *storetypes.KVStoreKey
	account, depositor, sponsor sdk.AccAddress
	vaultKey, depositKey, sponsorKey *secp256k1.PrivKey
	firstPayment []byte
	secondAccount, secondOwner sdk.AccAddress
	secondKey *secp256k1.PrivKey
	second money.NativeDepositBinding
	deposit monetary.NativeCustodyClaim
	opening string
	returns []monetary.NativeVaultWithdrawal
}

func newJointVaultFixture() jointVaultFixture {
	vaultKey, depositKey, sponsorKey := secp256k1.GenPrivKey(), secp256k1.GenPrivKey(), secp256k1.GenPrivKey()
	account := sdk.AccAddress(vaultKey.PubKey().Address())
	depositor := sdk.AccAddress(depositKey.PubKey().Address())
	owner := hex.EncodeToString(depositor)
	secondKey := secp256k1.GenPrivKey()
	secondOwner := sdk.AccAddress(secondKey.PubKey().Address())
	secondAccount := nativeFixtureAddress("joint-vault-second")
	return jointVaultFixture{
		secondAccount: secondAccount, secondOwner: secondOwner, secondKey: secondKey,
		second: money.NativeDepositBinding{Deposit: monetary.NativeCustodyClaim{ID: "vault/second", Module: "vault",
			Owner: hex.EncodeToString(secondOwner), Custody: hex.EncodeToString(secondAccount), Units: "13"}},
		account: account, depositor: depositor, sponsor: sdk.AccAddress(sponsorKey.PubKey().Address()),
		vaultKey: vaultKey, depositKey: depositKey, sponsorKey: sponsorKey,
		deposit: monetary.NativeCustodyClaim{ID: "vault/joint", Module: "vault", Owner: owner, Custody: hex.EncodeToString(account), Units: "11"},
		returns: []monetary.NativeVaultWithdrawal{
			{Recipient: owner, Units: "4"},
			{Recipient: owner, Units: "7"},
		},
	}
}

type jointVaultJournal = money.NativeDepositJournal

func (v jointVaultFixture) journal(count int) ([]byte, error) {
	journal := jointVaultJournal{Deposit: v.deposit, Opening: v.opening, Withdrawals: v.returns[:count]}
	if v.second.Opening != "" {
		journal.Additional = []money.NativeDepositEntry{{Deposit: v.second.Deposit, Opening: v.second.Opening, Withdrawals: []monetary.NativeVaultWithdrawal{}}}
	}
	return json.Marshal(journal)
}

func vaultTxPin(raw []byte) string {
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}

func vaultCoins(n sdkmath.Int) sdk.Coins {
	return sdk.NewCoins(sdk.NewCoin("uinpi", n))
}

// This restriction is installed only in the disposable signed fixture.
// The bank executes MsgSend and this write in the same SDK message cache.
// It is not a public withdrawal policy or a module account signer.
func (v *jointVaultFixture) install(a *App, fee sdkmath.Int) {
	a.BankKeeper.AppendSendRestriction(func(c context.Context, from, to sdk.AccAddress, amount sdk.Coins) (sdk.AccAddress, error) {
		if !from.Equals(v.account) && !to.Equals(v.account) && !from.Equals(v.secondAccount) && !to.Equals(v.secondAccount) {
			return to, nil
		}
		if amount.String() == fee.String()+"uinpi" && ((from.Equals(v.sponsor) && to.Equals(v.account)) ||
			(from.Equals(v.account) && to.Equals(authtypes.NewModuleAddress(authtypes.FeeCollectorName)))) {
			return to, nil
		}
		ctx := sdk.UnwrapSDKContext(c)
		if len(ctx.TxBytes()) == 0 {
			return nil, fmt.Errorf("vault requires signed fixture transaction")
		}
		store := ctx.KVStore(v.key)
		key := []byte("journal")
		count := 0
		pin := vaultTxPin(ctx.TxBytes())
		switch {
		case from.Equals(v.secondOwner) && to.Equals(v.secondAccount):
			firstOnly := *v
			firstOnly.second.Opening = ""
			prior, err := firstOnly.journal(0)
			if err != nil || !bytes.Equal(store.Get(key), prior) || pin != v.second.Opening || amount.String() != "13uinpi" {
				return nil, fmt.Errorf("second vault opening mismatch")
			}
		case from.Equals(v.depositor) && to.Equals(v.account):
			if store.Has(key) || pin != v.opening || amount.String() != "11uinpi" {
				return nil, fmt.Errorf("vault opening mismatch")
			}
		case from.Equals(v.account) && to.Equals(v.depositor):
			var prior jointVaultJournal
			if err := json.Unmarshal(store.Get(key), &prior); err != nil {
				return nil, err
			}
			count = len(prior.Withdrawals) + 1
			if count > len(v.returns) {
				return nil, fmt.Errorf("vault already closed")
			}
			expected, err := v.journal(count-1)
			if err != nil || !bytes.Equal(expected, store.Get(key)) {
				return nil, fmt.Errorf("vault prior journal mismatch")
			}
			w := v.returns[count-1]
			if pin != w.Pin || amount.String() != w.Units+"uinpi" {
				return nil, fmt.Errorf("vault payment mismatch")
			}
		default:
			return nil, fmt.Errorf("unexpected vault movement")
		}
		raw, err := v.journal(count)
		if err != nil {
			return nil, err
		}
		store.Set(key, raw)
		if ctx.BlockHeight() == 114 {
			return nil, fmt.Errorf("fixture rollback after vault journal write")
		}
		return to, nil
	})
}

// The sponsor transfers exactly the upcoming fee. Its own transaction
// also pays a fee. The vault principal therefore never subsidizes gas.
func (v *jointVaultFixture) paymentBlock(t *testing.T, a *App, ctx sdk.Context, height int64,
	fee sdkmath.Int, rarity []byte, sign func(*App, *secp256k1.PrivKey, sdk.Msg) []byte,
	step func(*App, int64, ...[]byte) []*abci.ExecTxResult, view func(*App) sdk.Context) *abci.ExecTxResult {
	t.Helper()
	sponsorBefore := a.BankKeeper.GetBalance(ctx, v.sponsor, "uinpi").Amount
	seq := a.AuthKeeper.GetAccount(ctx, v.account).GetSequence()
	fund := sign(a, v.sponsorKey, banktypes.NewMsgSend(v.sponsor, v.account, vaultCoins(fee)))
	index := 1
	if height == 113 {
		index = 0
	}
	n, ok := sdkmath.NewIntFromString(v.returns[index].Units)
	require.True(t, ok)
	raw := sign(a, v.vaultKey, banktypes.NewMsgSend(v.account, v.depositor, vaultCoins(n)))
	v.returns[index].Pin = vaultTxPin(raw)
	txs := [][]byte{rarity, fund}
	if height == 113 {
		v.firstPayment = bytes.Clone(raw)
	}
	if height == 115 {
		// Replay the original signed bytes while the vault can still pay.
		txs = append(txs, v.firstPayment)
	}
	results := step(a, height, append(txs, raw)...)
	require.Zero(t, results[1].Code, results[1].Log)
	if height == 115 {
		require.NotZero(t, results[2].Code)
		require.Contains(t, results[2].Log, "sequence")
	}
	payment := results[len(results)-1]
	if height == 114 {
		require.NotZero(t, payment.Code)
		require.Contains(t, payment.Log, "fixture rollback after vault journal write")
	} else {
		require.Zero(t, payment.Code, payment.Log)
	}
	after := view(a)
	require.Equal(t, seq+1, a.AuthKeeper.GetAccount(after, v.account).GetSequence())
	sponsorAfter := a.BankKeeper.GetBalance(after, v.sponsor, "uinpi").Amount
	require.Equal(t, sponsorBefore.Sub(fee.MulRaw(2)).String(), sponsorAfter.String())
	t.Logf("signed vault H%d: sequence=%d, sponsor debit=%s, remaining sponsor funds=%s", height, seq+1, sponsorBefore.Sub(sponsorAfter), sponsorAfter)
	return results[0]
}

// Read each owning journal independently of the reported claim lists.
// Host input is the complete proven bank inventory for this exact root.
type jointJournalReader struct {
	id monetary.NativeCheckpointIdentity
	bank monetary.EVMNativeSnapshot
	key *storetypes.KVStoreKey
	row money.MonetaryStateValue
	creator *creatorClaimFixture
	vault *jointVaultFixture
}

func (r jointJournalReader) ReviewNativeOwningSource(ctx sdk.Context, id monetary.NativeCheckpointIdentity) (monetary.NativeCustodySource, error) {
	var empty monetary.NativeCustodySource
	if r.id != id || ctx.ChainID() != id.ChainID || ctx.BlockHeight() != id.StateHeight ||
		r.key == nil || (r.creator == nil) == (r.vault == nil) {
		return empty, fmt.Errorf("joint journal scope")
	}
	root, err := hex.DecodeString(id.AppHash)
	if err != nil {
		return empty, err
	}
	key := []byte("journal")
	if err := money.VerifyReviewMembership(root, r.key.Name(), key, r.row); err != nil {
		return empty, err
	}
	if !bytes.Equal(ctx.KVStore(r.key).Get(key), r.row.Value) {
		return empty, fmt.Errorf("joint journal differs from committed store")
	}
	balance := func(addr string) string {
		if n := r.bank.Balances[addr]; n != "" {
			return n
		}
		return "0"
	}
	source := monetary.NativeCustodySource{Identity: id}
	switch {
	case r.creator != nil && r.key.Name() == creatorReviewStore:
		var events []monetary.CreatorClaimEvent
		if err := json.Unmarshal(r.row.Value, &events); err != nil {
			return empty, err
		}
		account := hex.EncodeToString(r.creator.custody)
		source.Module = "creator"
		source.Claims, err = monetary.ReplayCreatorClaims(account, "20", balance(account), events)
	case r.vault != nil && r.key.Name() == vaultReviewStore:
		var events jointVaultJournal
		if err := json.Unmarshal(r.row.Value, &events); err != nil {
			return empty, err
		}
		v := r.vault
		if events.Deposit != v.deposit || events.Opening != v.opening {
			return empty, fmt.Errorf("vault opening mismatch")
		}
		source.Module = "vault"
		source.Claims, err = monetary.ReplayNativeVaultDeposit(v.deposit, v.opening, balance(v.deposit.Custody), events.Withdrawals)
		if err != nil || len(events.Additional) != 1 {
			return empty, fmt.Errorf("vault fixture roster")
		}
		second := events.Additional[0]
		if second.Deposit != v.second.Deposit || second.Opening != v.second.Opening ||
			len(second.Withdrawals) != 0 || balance(second.Deposit.Custody) != "13" {
			return empty, fmt.Errorf("independent second vault mismatch")
		}
		source.Claims = append(source.Claims, second.Deposit)
	default:
		return empty, fmt.Errorf("wrong owning store")
	}
	if err != nil {
		return empty, err
	}
	return source, nil
}

func (v jointVaultFixture) check(t *testing.T, a *App, ctx sdk.Context, k money.Keeper, citizen money.CitizenEconomicReview,
	id monetary.NativeCheckpointIdentity, bank monetary.EVMNativeSnapshot, four []monetary.NativeCustodySource,
	point monetary.NativeCheckpointReview, pin4 string, creator creatorClaimFixture, liquidity money.NativeHybridOwningReader) string {
	t.Helper()
	read := func(key *storetypes.KVStoreKey) jointJournalReader {
		q, err := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+key.Name()+"/key", Height: id.StateHeight, Data: []byte("journal"), Prove: true})
		require.NoError(t, err)
		require.Zero(t, q.Code, q.Log)
		require.Equal(t, id.StateHeight, q.Height)
		return jointJournalReader{id: id, bank: bank, key: key, row: money.MonetaryStateValue{Key: q.Key, Value: q.Value, Proof: q.ProofOps}}
	}
	cr, vr := read(creator.key), read(v.key)
	cr.creator, vr.vault = &creator, &v
	owners := money.AdditionalNativeOwningSources{Creator: cr, Vault: vr, Liquidity: liquidity}
	index := int(id.StateHeight - 112)
	expected, err := v.journal([]int{0, 1, 1, 2}[index])
	require.NoError(t, err)
	require.Equal(t, expected, vr.row.Value)
	paid := bank.Balances[v.deposit.Owner]
	if paid == "" {
		paid = "0"
	}
	require.Equal(t, []string{"0", "4", "4", "11"}[index], paid)
	claim := v.deposit
	claim.Units = []string{"11", "7", "7", "0"}[index]
	five := append([]monetary.NativeCustodySource(nil), four...)
	if claim.Units != "0" {
		five[3].Claims = []monetary.NativeCustodyClaim{claim}
	}
	five[3].Claims = append(five[3].Claims, v.second.Deposit)
	require.Equal(t, "13", bank.Balances[v.second.Deposit.Custody])
	require.NotEqual(t, v.deposit.Owner, v.second.Deposit.Owner)
	modules := []string{"citizen", "rarity", "creator", "vault", "liquidity"}
	pinFor := func(sources []monetary.NativeCustodySource) string {
		rows, err := monetary.ComposeNativeCustodyReview(bank, id, modules, sources)
		require.NoError(t, err)
		snapshot := point
		snapshot.State.Claims = rows
		pin, err := monetary.NativeCheckpointPin(snapshot)
		require.NoError(t, err)
		return pin
	}
	check := func(sources []monetary.NativeCustodySource, pin string, readers money.AdditionalNativeOwningSources) (monetary.NativeCheckpointReview, error) {
		return k.ReviewAllNativeOwningCustody(ctx, citizen, id, bank, sources, point.State.ModuleStateHash, pin, readers)
	}
	pin := pinFor(five)
	verified, err := check(five, pin, owners)
	require.NoError(t, err)
	require.NoError(t, monetary.VerifyNativeCheckpoint(verified, id, pin))
	// Cross-check the regular keeper against the independent fixture readers.
	bindings := money.NativeCustodyBindings{
		CreatorStore: creator.key, VaultStore: v.key,
		CreatorCustody: hex.EncodeToString(creator.custody), CreatorFunding: "20",
		Deposit: v.deposit, Opening: v.opening, Additional: []money.NativeDepositBinding{v.second},
	}
	evidence := money.NativeJournalEvidence{Creator: cr.row, Vault: vr.row, Liquidity: liquidity}
	regular, err := k.ReviewNativeJournalCustody(ctx, citizen, id, five, pin, bindings, evidence)
	require.NoError(t, err)
	require.Equal(t, verified, regular)
	// The host must collect all proofs again without accepting the test's
	// bank map, keeper instance, journal rows or liquidity proof.
	profile := NativeCustodyProfile{Bindings: bindings, Policy: liquidity.Policy,
		PolicyPin: liquidity.PolicyPin, Accounts: liquidity.Accounts, Ordinal: liquidity.Ordinal}
	header := cmtproto.Header{Height: ctx.BlockHeight(), ChainID: ctx.ChainID(), Time: ctx.BlockTime()}
	collected, err := a.ReviewCommittedNativeCustody(context.Background(), header, id, five, pin, profile)
	require.NoError(t, err)
	require.Equal(t, verified, collected)
	// Independently collect the bank again with bounded denomination
	// pages. Do not retain the full proof roster in this alternate path.
	paged, err := a.ReviewCommittedNativeBankPages(context.Background(), header, id)
	require.NoError(t, err)
	require.Equal(t, verified.State.Bank, paged)
	wrongRoot := id
	wrongRoot.AppHash = strings.Repeat("0", 64)
	badBank, err := a.ReviewCommittedNativeBankPages(context.Background(), header, wrongRoot)
	require.Error(t, err)
	require.Empty(t, badBank)
	checkSignedCustody(t, a, header.Time, id, five, pin, profile, verified)
	// Same names from a different instance must fail before store access.
	foreign := profile
	foreign.Bindings.CreatorStore = storetypes.NewKVStoreKey(creatorReviewStore)
	foreign.Bindings.VaultStore = storetypes.NewKVStoreKey(vaultReviewStore)
	emptyReview, bindingErr := a.ReviewCommittedNativeCustody(context.Background(), header, id, five, pin, foreign)
	require.ErrorContains(t, bindingErr, "native custody store bindings")
	require.Empty(t, emptyReview)
	// Recompute the checkpoint pin so rejection depends on independent
	// ownership evidence even when custody totals are unchanged.
	for _, i := range []int{2, 4} {
		claims := five[i].Claims
		if len(claims) != 2 {
			continue
		}
		require.NotEqual(t, claims[0].Owner, claims[1].Owner)
		altered := append([]monetary.NativeCustodySource(nil), five...)
		pair := append([]monetary.NativeCustodyClaim(nil), claims...)
		pair[0].Owner, pair[1].Owner = pair[1].Owner, pair[0].Owner
		altered[i].Claims = pair
		bad, err := a.ReviewCommittedNativeCustody(context.Background(), header, id, altered, pinFor(altered), profile)
		require.ErrorContains(t, err, "owning liability mismatch: "+five[i].Module)
		require.Empty(t, bad)
		altered[i].Claims = claims[:1]
		bad, err = a.ReviewCommittedNativeCustody(context.Background(), header, id, altered, pinFor(altered), profile)
		require.ErrorContains(t, err, "incomplete owning liability roster: "+five[i].Module)
		require.Empty(t, bad)
	}
	rejectHost := func(call context.Context, h cmtproto.Header, expected monetary.NativeCheckpointIdentity, p NativeCustodyProfile, digest string) {
		t.Helper()
		got, err := a.ReviewCommittedNativeCustody(call, h, expected, five, digest, p)
		require.Error(t, err)
		require.Empty(t, got)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	rejectHost(cancelled, header, id, profile, pin)
	stale := id
	stale.StateHeight--
	staleHeader := header
	staleHeader.Height--
	rejectHost(context.Background(), staleHeader, stale, profile, pin)
	stale = id
	stale.AppHash = strings.Repeat("0", 64)
	rejectHost(context.Background(), header, stale, profile, pin)
	stale = id
	stale.GenesisHash = strings.Repeat("0", 64)
	rejectHost(context.Background(), header, stale, profile, pin)
	swapped := profile
	swapped.Bindings.CreatorStore, swapped.Bindings.VaultStore = v.key, creator.key
	rejectHost(context.Background(), header, id, swapped, pin)
	rejectHost(context.Background(), header, id, profile, strings.Repeat("0", 64))
	t.Logf("app collected five-source evidence H%d, matched independent readers", id.StateHeight)
	reject := func(b money.NativeCustodyBindings, p money.NativeJournalEvidence, reason string) {
		t.Helper()
		got, err := k.ReviewNativeJournalCustody(ctx, citizen, id, five, pin, b, p)
		require.ErrorContains(t, err, reason)
		require.Empty(t, got)
	}
	incomplete := bindings
	incomplete.Additional = nil
	reject(incomplete, evidence, "vault opening roster")
	// Re-pin the remaining report after dropping only the second owner.
	partial := append([]monetary.NativeCustodySource(nil), five...)
	partial[3].Claims = five[3].Claims[:len(five[3].Claims)-1]
	omitted, omitErr := k.ReviewNativeJournalCustody(ctx, citizen, id, partial, pinFor(partial), bindings, evidence)
	require.ErrorContains(t, omitErr, "incomplete owning liability roster: vault")
	require.Empty(t, omitted)
	wrong := bindings
	wrong.VaultStore = bindings.CreatorStore
	reject(wrong, evidence, "distinct mounted custody stores")
	wrong = bindings
	wrong.CreatorCustody = liquidity.Accounts.LongTerm
	reject(wrong, evidence, "dedicated custody account")
	wrong.CreatorCustody = v.deposit.Custody
	reject(wrong, evidence, "dedicated custody account")
	wrong = bindings
	wrong.Opening = strings.Repeat("d", 64)
	reject(wrong, evidence, "vault opening mismatch")
	wrong = bindings
	wrong.CreatorFunding = "21"
	reject(wrong, evidence, "creator bank mismatch")
	mixed := evidence
	mixed.Creator.Proof = vr.row.Proof
	reject(bindings, mixed, "creator journal")
	mixed = evidence
	mixed.Vault.Proof = cr.row.Proof
	reject(bindings, mixed, "vault journal")
	t.Logf("regular five-source keeper matched fixture H%d", id.StateHeight)
	if claim.Units != "0" {
		// Even a self-consistent re-pin must not conceal a missing liability.
		bad, err := k.ReviewNativeJournalCustody(ctx, citizen, id, four, pin4, bindings, evidence)
		require.ErrorContains(t, err, "incomplete owning liability roster: vault")
		require.Empty(t, bad)
		bad, err = check(four, pin4, owners)
		require.ErrorContains(t, err, "incomplete owning liability roster: vault")
		require.Empty(t, bad)
		wrong := claim
		wrong.Units = "1"
		altered := append([]monetary.NativeCustodySource(nil), five...)
		altered[3].Claims = []monetary.NativeCustodyClaim{wrong, v.second.Deposit}
		bad, err = check(altered, pinFor(altered), owners)
		require.ErrorContains(t, err, "owning liability mismatch: vault")
		require.Empty(t, bad)
		altered[3].Claims = []monetary.NativeCustodyClaim{wrong, wrong}
		_, err = monetary.ComposeNativeCustodyReview(bank, id, modules, altered)
		require.Error(t, err)
	}
	missing := owners
	missing.Vault = nil
	bad, err := check(five, pin, missing)
	require.ErrorContains(t, err, "missing owning liability reader: vault")
	require.Empty(t, bad)
	vr.row.Proof = cr.row.Proof
	missing.Vault = vr
	bad, err = check(five, pin, missing)
	require.Error(t, err)
	require.Empty(t, bad)
	t.Logf("five private custody sources H%d: first vault remaining=%s returned=%s second vault=13", id.StateHeight, claim.Units, paid)
	return pin
}
