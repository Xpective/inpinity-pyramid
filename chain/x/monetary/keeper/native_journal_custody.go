package keeper

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// NativeCustodyBindings must come from the trusted host, never from the
// proof provider. Both keys must already be mounted on the committed view.
// This profile covers one prefunded Creator account and dedicated deposits.
type NativeCustodyBindings struct {
	CreatorStore, VaultStore *storetypes.KVStoreKey
	CreatorCustody, CreatorFunding string
	Deposit monetary.NativeCustodyClaim
	Opening string
	Additional []NativeDepositBinding
}

type NativeDepositBinding struct {
	Deposit monetary.NativeCustodyClaim
	Opening string
}

type NativeDepositEntry struct {
	Deposit monetary.NativeCustodyClaim
	Opening string
	Withdrawals []monetary.NativeVaultWithdrawal
}

// NativeDepositJournal preserves the existing private store encoding.
type NativeDepositJournal struct {
	Deposit monetary.NativeCustodyClaim
	Opening string
	Withdrawals []monetary.NativeVaultWithdrawal
	Additional []NativeDepositEntry `json:",omitempty"`
}

const NativeDepositReviewLimit = 64

// Match every journal to an independently configured opening, including
// closed deposits. Account balances cannot be pooled across claim IDs.
func replayBoundDeposits(b NativeCustodyBindings, j NativeDepositJournal, reserved map[string]bool,
	balance func(string) string) ([]monetary.NativeCustodyClaim, error) {
	if len(b.Additional) >= NativeDepositReviewLimit || len(j.Additional) != len(b.Additional) {
		return nil, fmt.Errorf("vault opening roster")
	}
	accounts := map[string]bool{b.CreatorCustody: true}
	ids, pins := make(map[string]bool), make(map[string]bool)
	out := []monetary.NativeCustodyClaim{}
	remaining := 4096
	for i := 0; i <= len(b.Additional); i++ {
		binding := NativeDepositBinding{b.Deposit, b.Opening}
		entry := NativeDepositEntry{j.Deposit, j.Opening, j.Withdrawals}
		if i > 0 {
			binding, entry = b.Additional[i-1], j.Additional[i-1]
		}
		d := binding.Deposit
		if entry.Deposit != d || entry.Opening != binding.Opening {
			return nil, fmt.Errorf("vault opening mismatch")
		}
		if accounts[d.Custody] || reserved[d.Custody] || ids[d.ID] || pins[entry.Opening] {
			return nil, fmt.Errorf("duplicate or reserved vault identity")
		}
		accounts[d.Custody], ids[d.ID], pins[entry.Opening] = true, true, true
		if len(entry.Withdrawals) > remaining {
			return nil, fmt.Errorf("vault withdrawal budget")
		}
		remaining -= len(entry.Withdrawals)
		for _, w := range entry.Withdrawals {
			if pins[w.Pin] {
				return nil, fmt.Errorf("reused vault operation")
			}
			pins[w.Pin] = true
		}
		rows, err := monetary.ReplayNativeVaultDeposit(d, entry.Opening, balance(d.Custody), entry.Withdrawals)
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	return out, nil
}

type NativeJournalEvidence struct {
	Creator, Vault MonetaryStateValue
	Liquidity NativeHybridOwningReader
}

func decodeCustodyJournal(raw []byte, target any) error {
	if len(raw) == 0 || len(raw) > 8<<20 {
		return fmt.Errorf("custody journal size")
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return err
	}
	canonical, err := json.Marshal(target)
	if err != nil || !bytes.Equal(raw, canonical) {
		return fmt.Errorf("noncanonical custody journal")
	}
	return nil
}

func readCustodyJournal(ctx sdk.Context, root []byte, store *storetypes.KVStoreKey, row MonetaryStateValue, target any) error {
	key := []byte("journal")
	if err := VerifyReviewMembership(root, store.Name(), key, row); err != nil {
		return err
	}
	if !bytes.Equal(ctx.KVStore(store).Get(key), row.Value) {
		return fmt.Errorf("custody journal differs from committed store")
	}
	return decodeCustodyJournal(row.Value, target)
}

// ReviewNativeJournalCustody is a read-only check on one committed SDK view.
// The host authenticates the checkpoint, pin, mounted stores, liquidity
// policy and opening records. No caller-supplied bank map or module digest
// is accepted. This does not authorize payouts or verify historical credits.
func (k Keeper) ReviewNativeJournalCustody(ctx sdk.Context, citizen CitizenEconomicReview,
	id monetary.NativeCheckpointIdentity, sources []monetary.NativeCustodySource, pin string,
	b NativeCustodyBindings, proof NativeJournalEvidence) (monetary.NativeCheckpointReview, error) {
	var empty monetary.NativeCheckpointReview
	if len(sources) != 5 || citizen == nil || ctx.ChainID() != id.ChainID || ctx.BlockHeight() != id.StateHeight {
		return empty, fmt.Errorf("journal custody scope")
	}
	if b.CreatorStore == nil || b.VaultStore == nil || b.CreatorStore.Name() == b.VaultStore.Name() ||
		b.CreatorStore.Name() == NativeHybridOwnerReviewStore || b.VaultStore.Name() == NativeHybridOwnerReviewStore {
		return empty, fmt.Errorf("distinct mounted custody stores required")
	}
	a := proof.Liquidity.Accounts
	reserved := map[string]bool{a.Validators: true, a.LongTerm: true, a.Matching: true,
		a.Hybrid: true, proof.Liquidity.Policy.Identity.LPCustody: true}
	if b.CreatorCustody == b.Deposit.Custody || reserved[b.CreatorCustody] || reserved[b.Deposit.Custody] {
		return empty, fmt.Errorf("dedicated custody account required")
	}
	owned, err := proof.Liquidity.read(ctx, id)
	if err != nil {
		return empty, err
	}
	bank := owned.Checkpoint.State.Bank
	balance := func(account string) string {
		if n := bank.Balances[account]; n != "" {
			return n
		}
		return "0"
	}
	root, err := hex.DecodeString(id.AppHash)
	if err != nil {
		return empty, err
	}
	var events []monetary.CreatorClaimEvent
	if err := readCustodyJournal(ctx, root, b.CreatorStore, proof.Creator, &events); err != nil {
		return empty, fmt.Errorf("creator journal: %w", err)
	}
	var journal NativeDepositJournal
	if err := readCustodyJournal(ctx, root, b.VaultStore, proof.Vault, &journal); err != nil {
		return empty, fmt.Errorf("vault journal: %w", err)
	}
	creator, err := monetary.ReplayCreatorClaims(b.CreatorCustody, b.CreatorFunding, balance(b.CreatorCustody), events)
	if err != nil {
		return empty, err
	}
	vault, err := replayBoundDeposits(b, journal, reserved, balance)
	if err != nil {
		return empty, err
	}
	_, moduleHash, err := k.ExportStore(ctx)
	if err != nil {
		return empty, err
	}
	review, err := k.ReviewEconomicCustodyWithRarity(ctx, citizen, id, bank, sources, moduleHash, pin)
	if err != nil {
		return empty, err
	}
	for _, source := range []struct {
		name string
		actual monetary.NativeCustodySource
	}{
		{"creator", monetary.NativeCustodySource{Identity: id, Module: "creator", Claims: creator}},
		{"vault", monetary.NativeCustodySource{Identity: id, Module: "vault", Claims: vault}},
		{"liquidity", owned.Liquidity},
	} {
		if err := matchNativeOwningClaims(review, id, source.name, source.actual); err != nil {
			return empty, err
		}
	}
	if _, err := monetary.ReviewNativeVaultCustody(review, pin, proof.Liquidity.Policy,
		proof.Liquidity.PolicyPin, a, owned.State.Funding, proof.Liquidity.Ordinal); err != nil {
		return empty, err
	}
	return review, nil
}
