package app

import (
	"context"
	"crypto/sha256"
	"math/big"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
	creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
	"github.com/xpective/inpinity-pyramid/chain/x/monetary/replay"
)

// Exact matching by SDK transaction and message position. Funding is
// already settled. It must not be added to outstanding Citizen principal.
func reconcileSendSources(cfg creator.DraftFundingConfig, owner sdk.AccAddress, rows []sendReviewRow,
	funding []creator.DraftFundingRecord, history []byte, now int64, supply string) error {
	who := hex.EncodeToString(owner)
	vault := hex.EncodeToString(escrow.NativeVault(owner))
	h, _, err := lock.NativeHistory(who, history, now)
	if err != nil || len(rows) != len(funding)+len(h.Events) || len(rows) > 4096 {
		return fmt.Errorf("send source count")
	}
	type position struct {
		height, tx, msg uint64
	}
	payments := make(map[position]creator.DraftFundingRecord, len(funding))
	for _, record := range funding {
		a := record.Allocation
		key := position{a.Height, record.TxIndex, a.MsgIndex}
		id, err := access.FundingAllocationID(a)
		if _, exists := payments[key]; exists || err != nil || record.ID != id ||
			a.GenesisHash != cfg.GenesisHash || a.ChainID != cfg.ChainID || a.Denom != lock.NativeDenom ||
			a.Source != who || a.Destination != hex.EncodeToString(cfg.Destination) || a.TransferIndex != 0 {
			return fmt.Errorf("invalid funding position")
		}
		payments[key] = record
	}
	event := 0
	seen := map[position]bool{}
	var last position
	var lastUnix int64
	for i, row := range rows {
		key := position{uint64(row.Height), uint64(row.TxIndex), uint64(row.MsgIndex)}
		if row.Height <= 0 || row.TxIndex < 0 || row.MsgIndex < 0 || seen[key] ||
			row.Sequence != uint64(i+1) || row.Unix < lastUnix || row.Supply != supply || row.Chain != cfg.ChainID {
			return fmt.Errorf("invalid bank position")
		}
		if i > 0 && (key.height < last.height ||
			(key.height == last.height && (key.tx < last.tx || (key.tx == last.tx && key.msg <= last.msg)))) {
			return fmt.Errorf("noncanonical source order")
		}
		last, lastUnix = key, row.Unix
		seen[key] = true
		switch row.Purpose {
		case "creator":
			record, ok := payments[key]
			a := record.Allocation
			if !ok || row.TxHash != a.TxHash || row.Move.From != a.Source ||
				row.Move.To != a.Destination || row.Move.Amount != a.Units || row.Unix != record.At {
				return fmt.Errorf("unmatched Creator payment")
			}
			delete(payments, key)
		case "citizen":
			if event >= len(h.Events) || h.Events[event].At != row.Unix || row.Move.Amount != lock.NativeDepositUnits {
				return fmt.Errorf("unexpected principal event")
			}
			from, to := who, vault
			if h.Events[event].Release {
				from, to = vault, who
			}
			if row.Move.From != from || row.Move.To != to {
				return fmt.Errorf("principal direction")
			}
			event++
		default:
			return fmt.Errorf("unknown send source")
		}
	}
	if len(payments) != 0 || event != len(h.Events) {
		return fmt.Errorf("missing committed movement")
	}
	return nil
}

func (w principalWindowFixture) verifySources(t *testing.T, a *App, ctx sdk.Context, owner sdk.AccAddress,
	cfg creator.DraftFundingConfig, projects creator.Store, expected sendReviewHead, before monetary.NativeCheckpointReview, beforePin string) {
	t.Helper()
	last := w.anchors[len(w.anchors)-1]
	root, err := hex.DecodeString(last.Identity.AppHash)
	require.NoError(t, err)
	require.Equal(t, last.Identity.StateHeight, ctx.BlockHeight())
	require.Equal(t, last.Identity.GenesisHash, cfg.GenesisHash)
	require.Equal(t, last.Identity.ChainID, cfg.ChainID)
	read := func(store string, key []byte) money.MonetaryStateValue {
		t.Helper()
		r, e := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+store+"/key", Height: last.Identity.StateHeight, Data: key, Prove:true})
		require.NoError(t, e)
		require.Zero(t, r.Code, r.Log)
		require.Equal(t, last.Identity.StateHeight, r.Height)
		row := money.MonetaryStateValue{Key:r.Key, Value:r.Value, Proof:r.ProofOps}
		require.NoError(t, money.VerifyReviewMembership(root, store, key, row))
		return row
	}
	head := read(sendReviewStore, []byte("head"))
	raw, err := json.Marshal(expected)
	require.NoError(t, err)
	require.Equal(t, raw, head.Value)
	require.EqualValues(t, 6, expected.Sequence)
	var rows []sendReviewRow
	prev := ""
	for n := uint64(1); n <= expected.Sequence; n++ {
		value := read(sendReviewStore, reviewRowKey(n))
		var row sendReviewRow
		require.NoError(t, decodeSend(value.Value, &row))
		require.Equal(t, n, row.Sequence)
		require.Equal(t, prev, row.Previous)
		prev = reviewRowDigest(value.Value)
		rows = append(rows, row)
	}
	require.Equal(t, expected.Digest, prev)
	export, err := projects.ExportGenesis(ctx)
	require.NoError(t, err)
	var g creator.Genesis
	require.NoError(t, json.Unmarshal(export, &g))
	proven := read(creator.ModuleName, []byte("projects"))
	var decoded struct{ DraftFunding []creator.DraftFundingRecord }
	require.NoError(t, json.Unmarshal(proven.Value, &decoded))
	require.Equal(t, g.DraftFunding, decoded.DraftFunding)
	require.Len(t, decoded.DraftFunding, 3)
	_, historyKey, _, _, _, err := escrow.UniqueProofKeys(owner)
	require.NoError(t, err)
	history := read(escrow.NativeFixtureStore, historyKey)
	_, supplyKey, _, err := money.NativeMonetaryProofKeys()
	require.NoError(t, err)
	backing, err := sdk.IntValue.Decode(read(banktypes.StoreKey, supplyKey).Value)
	require.NoError(t, err)
	require.True(t, backing.Equal(a.BankKeeper.GetSupply(ctx, lock.NativeDenom).Amount))
	supply := backing.String()
	check := func(r []sendReviewRow, f []creator.DraftFundingRecord) error {
		return reconcileSendSources(cfg, owner, r, f, history.Value, last.Unix, supply)
	}
	require.NoError(t, check(rows, g.DraftFunding))
	payments,err:=projects.ReviewNativeFundingPayments(ctx,cfg);require.NoError(t,err)
	// The independently authenticated owning rows must reconstruct the
	// same settled-payment roster without consulting the local Store.
	evidenceRow:=read(creator.ModuleName,[]byte("evidence"))
	claimsRow:=read(creator.ModuleName,[]byte("claims"))
	markerRow:=read(creator.ModuleName,[]byte("draft-funding-version"))
	genesis, err := hex.DecodeString(last.Identity.GenesisHash)
	require.NoError(t, err)
	source := replay.SourceCheckpoint{Chain: last.Identity.ChainID, Height: last.Identity.StateHeight}
	require.Len(t, genesis, len(source.Genesis))
	require.Len(t, root, len(source.AppHash))
	copy(source.Genesis[:], genesis)
	copy(source.AppHash[:], root)
	proofs := replay.CreatorPaymentProofs{
		Evidence: evidenceRow, Projects: proven, Claims: claimsRow, Version: markerRow,
	}
	fromRows, err := replay.VerifyCreatorPaymentRoster(ctx, source, cfg, proofs)
	require.NoError(t, err)
	require.Equal(t, payments, fromRows)

	// Keep every decoded value valid and replace only one proof at a time.
	// An implementation that skips even one membership must fail this test.
	for _, key := range []string{"evidence", "projects", "claims", "draft-funding-version"} {
		mixed := proofs
		switch key {
		case "evidence":
			mixed.Evidence.Proof = proven.Proof
		case "projects":
			mixed.Projects.Proof = claimsRow.Proof
		case "claims":
			mixed.Claims.Proof = markerRow.Proof
		case "draft-funding-version":
			mixed.Version.Proof = evidenceRow.Proof
		}
		refused, err := replay.VerifyCreatorPaymentRoster(ctx, source, cfg, mixed)
		require.ErrorContains(t, err, "creator payment membership "+key)
		require.Empty(t, refused)
	}
	for _, change := range []string{"height", "chain", "genesis", "root"} {
		other := source
		switch change {
		case "height":
			other.Height++
		case "chain":
			other.Chain += "-other"
		case "genesis":
			other.Genesis[0] ^= 1
		case "root":
			other.AppHash[0] ^= 1
		}
		refused, err := replay.VerifyCreatorPaymentRoster(ctx, other, cfg, proofs)
		require.Error(t, err, change)
		require.Empty(t, refused, change)
	}
	t.Logf("Creator payments verified at H%d: four memberships, %d receipts, eight rejected substitutions", source.Height, len(fromRows.IDs))
	_,err=creator.ReviewNativeFundingPaymentRows(ctx,cfg,evidenceRow.Value,append(append([]byte(nil),proven.Value...),' '),claimsRow.Value,markerRow.Value);require.Error(t,err)
	_,err=creator.ReviewNativeFundingPaymentRows(ctx,cfg,evidenceRow.Value,proven.Value,claimsRow.Value,nil);require.Error(t,err)
	var ids []string
	paid:=new(big.Int)
	for _,record:=range decoded.DraftFunding{ids=append(ids,record.ID);n,ok:=new(big.Int).SetString(record.Allocation.Units,10);require.True(t,ok);paid.Add(paid,n)}
	require.Equal(t,ids,payments.IDs);require.Equal(t,paid.String(),payments.TotalPaid)
	verifyCreatorCompactAdmission(t,last.Identity,cfg,g.DraftFunding,proven)
	wrongCfg:=cfg;wrongCfg.GenesisHash=reviewSHA([]byte("wrong creator genesis"))
	rejected,err:=projects.ReviewNativeFundingPayments(ctx,wrongCfg);require.Error(t,err);require.Empty(t,rejected)
	// The committed Creator transfers are settled payments, not debts.
	// Bridge only the later principal window; ordinary transfers outside
	// that window are not captured by this dedicated send store.
	id, finalBank, _ := provenFixtureInventory(t, a, ctx, cfg.GenesisHash)
	require.Equal(t, last.Identity, id)
	digest := sha256.Sum256(history.Value)
	_, balance, err := lock.NativeHistory(hex.EncodeToString(owner), history.Value, last.Unix)
	require.NoError(t, err)
	require.EqualValues(t, lock.Minimum, balance.Citizen)
	claim := monetary.NativeCustodyClaim{ID: "citizen/"+hex.EncodeToString(owner), Module:"citizen",
		Owner:hex.EncodeToString(owner), Custody:hex.EncodeToString(escrow.NativeVault(owner)), Units:lock.NativeDepositUnits}
	final := monetary.NativeCheckpointReview{BankIdentity:id, ClaimsIdentity:id,
		State:monetary.NativePrecompileSnapshot{Bank:finalBank, Claims:[]monetary.NativeCustodyClaim{claim}, ModuleStateHash:hex.EncodeToString(digest[:])}}
	require.NoError(t, monetary.VerifyNativeCheckpoint(final, id, last.Pin))
	verifyClaimSendReplay(t, before, beforePin, final, last.Pin, rows, history.Value, last.Unix, claim)
	reordered := append([]sendReviewRow(nil), rows...)
	reordered[0], reordered[1] = reordered[1], reordered[0]
	reordered[0].Sequence, reordered[1].Sequence = 1, 2
	require.Error(t, check(reordered, g.DraftFunding))
	require.Error(t, check(rows, g.DraftFunding[:2]))
	bad := append([]sendReviewRow(nil), rows...)
	bad[1] = bad[0]
	require.Error(t, check(bad, g.DraftFunding))
	bad[1] = rows[1]
	bad[0].TxHash = rows[1].TxHash
	require.Error(t, check(bad, g.DraftFunding))
	bad[0] = rows[0]
	bad[4].Move = rows[3].Move
	require.Error(t, check(bad, g.DraftFunding))
	require.Error(t, money.VerifyReviewMembership(root, creator.ModuleName, []byte("projects"), head))
	stale, err := hex.DecodeString(w.anchors[0].Identity.AppHash)
	require.NoError(t, err)
	require.Error(t, money.VerifyReviewMembership(stale, creator.ModuleName, []byte("projects"), proven))
	t.Log("Shared SDK root: three Creator payments and three Citizen movements matched once each")
}
