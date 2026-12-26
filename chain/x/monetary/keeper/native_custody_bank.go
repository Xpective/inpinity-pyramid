package keeper

import (
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// NativeCustodyAccountLimit bounds both collection and verification.
const NativeCustodyAccountLimit = 4096

// NativeBankEvidence is a bounded diagnostic for positive uinpi supply.
// The verifier takes the trusted committed identity separately. An RPC
// server cannot choose the denomination, root, account key or total.
type NativeBankEvidence struct {
	Identity monetary.NativeCheckpointIdentity
	Supply   MonetaryStateValue
	Accounts map[string]MonetaryStateValue
}

func NativeCustodyBankKey(address string) ([]byte, error) {
	if len(address) != 40 && len(address) != 64 {
		return nil, fmt.Errorf("native custody address length")
	}
	raw, err := hex.DecodeString(address)
	if err != nil || hex.EncodeToString(raw) != address {
		return nil, fmt.Errorf("native custody address encoding")
	}
	return collections.EncodeKeyWithPrefix(banktypes.BalancesPrefix.Bytes(),
		collections.PairKeyCodec(sdk.AccAddressKey, collections.StringKey),
		collections.Join(sdk.AccAddress(raw), lock.NativeDenom))
}

// VerifyNativeCustodyBank checks distinct positive balances sum exactly
// to the separately proven supply under the SAME trusted AppHash. This
// relies on the SDK supply invariant. It does not prove liabilities,
// intermediate movements, operator independence or header finality.
func VerifyNativeCustodyBank(expected monetary.NativeCheckpointIdentity, evidence NativeBankEvidence) (monetary.EVMNativeSnapshot, error) {
	var empty monetary.EVMNativeSnapshot
	if evidence.Identity != expected || len(evidence.Accounts) == 0 || len(evidence.Accounts) > NativeCustodyAccountLimit {
		return empty, fmt.Errorf("native bank proof scope")
	}
	addresses := make([]string, 0, len(evidence.Accounts))
	for address := range evidence.Accounts { addresses = append(addresses, address) }
	sort.Strings(addresses)
	cursor := 0
	return VerifyNativeCustodyBankPages(expected, evidence.Supply, func() (NativeBankProofPage, error) {
		page := NativeBankProofPage{Identity: expected, Offset: uint64(cursor)}
		for cursor < len(addresses) && len(page.Accounts) < NativeBankProofPageLimit {
			address := addresses[cursor]
			page.Accounts = append(page.Accounts, NativeBankProofAccount{Address: address, Row: evidence.Accounts[address]})
			cursor++
		}
		page.Final = cursor == len(addresses)
		return page, nil
	})
}

// NativeBankProofPageLimit bounds retained proof rows per callback. The
// aggregate 4096-account and 16-MiB proof limits are intentionally unchanged.
const NativeBankProofPageLimit = 128

type NativeBankProofAccount struct {
	Address string
	Row MonetaryStateValue
}

type NativeBankProofPage struct {
	Identity monetary.NativeCheckpointIdentity
	Offset uint64
	Accounts []NativeBankProofAccount
	Final bool
}

// VerifyNativeCustodyBankPages reads one page at a time from a trusted host
// callback. Pages need not be independently trusted: every positive balance
// and supply is proven at the selected root, global ordering prevents reuse,
// and the proven supply sum detects omitted positive accounts. No partial
// result is returned. This bounds verifier-held proof rows, not allocations
// by the callback, and still retains the complete balance inventory.
func VerifyNativeCustodyBankPages(expected monetary.NativeCheckpointIdentity, supply MonetaryStateValue, next func() (NativeBankProofPage, error)) (monetary.EVMNativeSnapshot, error) {
	var empty monetary.EVMNativeSnapshot
	if expected.StateHeight < 1 || expected.ChainID == "" ||
		len(expected.ChainID) > 128 || next == nil {
		return empty, fmt.Errorf("native bank proof scope")
	}
	for _, h := range []string{expected.GenesisHash, expected.AppHash} {
		if len(h) != 64 || h == strings.Repeat("0", 64) {
			return empty, fmt.Errorf("native bank checkpoint")
		}
		raw, err := hex.DecodeString(h)
		if err != nil || hex.EncodeToString(raw) != h {
			return empty, fmt.Errorf("native bank checkpoint encoding")
		}
	}
	root, _ := hex.DecodeString(expected.AppHash)
	budget := 16 << 20
	check := func(key []byte, row MonetaryStateValue) error {
		if row.Proof == nil || len(row.Proof.Ops) != 2 {
			return fmt.Errorf("native bank proof shape")
		}
		for _, op := range row.Proof.Ops {
			if len(op.Key) > 256 || len(op.Data) == 0 || len(op.Data) > budget {
				return fmt.Errorf("native bank proof budget")
			}
			budget -= len(op.Data)
		}
		return monetaryMembership(root, banktypes.StoreKey, key, row, 1024)
	}
	_, supplyKey, _, err := NativeMonetaryProofKeys()
	if err != nil {
		return empty, err
	}
	if err = check(supplyKey, supply); err != nil {
		return empty, err
	}
	total, err := sdk.IntValue.Decode(supply.Value)
	if err != nil || total.IsNil() || !total.IsPositive() {
		return empty, fmt.Errorf("native bank supply")
	}
	bank := monetary.EVMNativeSnapshot{Supply: total.String(), Balances: make(map[string]string)}
	last := ""
	remaining := total
	for {
		page, err := next()
		if err != nil { return empty, err }
		if page.Identity != expected || page.Offset != uint64(len(bank.Balances)) ||
			len(page.Accounts) == 0 || len(page.Accounts) > NativeBankProofPageLimit ||
			len(page.Accounts) > NativeCustodyAccountLimit-len(bank.Balances) {
			return empty, fmt.Errorf("native bank proof page scope")
		}
		for _, account := range page.Accounts {
			address, row := account.Address, account.Row
			if address <= last { return empty, fmt.Errorf("native bank proof page order") }
			key, err := NativeCustodyBankKey(address)
			if err != nil { return empty, err }
			if err = check(key, row); err != nil { return empty, err }
			amount, err := banktypes.BalanceValueCodec.Decode(row.Value)
			if err != nil || amount.IsNil() || !amount.IsPositive() || amount.GT(remaining) {
				return empty, fmt.Errorf("native custody balance")
			}
			remaining = remaining.Sub(amount)
			bank.Balances[address] = amount.String()
			last = address
		}
		if page.Final { break }
		if remaining.IsZero() || len(bank.Balances) == NativeCustodyAccountLimit {
			return empty, fmt.Errorf("native bank proof page terminal missing")
		}
	}
	if err = monetary.ReviewNativeCustodyCoverage(bank, nil); err != nil {
		return empty, err
	}
	return bank, nil
}
