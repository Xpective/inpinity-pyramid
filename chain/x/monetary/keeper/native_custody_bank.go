package keeper

import (
	"encoding/hex"
	"fmt"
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
	if evidence.Identity != expected || expected.StateHeight < 1 || expected.ChainID == "" ||
		len(expected.ChainID) > 128 || len(evidence.Accounts) == 0 || len(evidence.Accounts) > NativeCustodyAccountLimit {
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
	if err = check(supplyKey, evidence.Supply); err != nil {
		return empty, err
	}
	total, err := sdk.IntValue.Decode(evidence.Supply.Value)
	if err != nil || total.IsNil() || !total.IsPositive() {
		return empty, fmt.Errorf("native bank supply")
	}
	bank := monetary.EVMNativeSnapshot{Supply: total.String(), Balances: make(map[string]string, len(evidence.Accounts))}
	for address, row := range evidence.Accounts {
		key, err := NativeCustodyBankKey(address)
		if err != nil {
			return empty, err
		}
		if err = check(key, row); err != nil {
			return empty, err
		}
		amount, err := banktypes.BalanceValueCodec.Decode(row.Value)
		if err != nil || amount.IsNil() || !amount.IsPositive() {
			return empty, fmt.Errorf("native custody balance")
		}
		bank.Balances[address] = amount.String()
	}
	if err = monetary.ReviewNativeCustodyCoverage(bank, nil); err != nil {
		return empty, err
	}
	return bank, nil
}
