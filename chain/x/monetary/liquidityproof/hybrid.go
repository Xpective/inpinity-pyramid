package liquidityproof

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// HybridPoint covers only the isolated nativefixture pool. These assets
// must never count as uinpi backing or as evidence of LP withdrawal locks.
type HybridPoint struct {
	Budget, Vault, PoolBase, PoolQuote Value
}

func HybridVaultKey() ([]byte, error) {
	hash := sha256.Sum256([]byte("inpinity.native-fixture.v1/hybrid-vault"))
	return collections.EncodeKeyWithPrefix(banktypes.BalancesPrefix.Bytes(),
		collections.PairKeyCodec(sdk.AccAddressKey, collections.StringKey),
		collections.Join(sdk.AccAddress(hash[:20]), Base))
}

func hybridBalances(root []byte, p HybridPoint) (monetary.LiquidityBudgetState, *big.Int, *big.Int, error) {
	var budget monetary.LiquidityBudgetState
	if err := membership(root, Store, []byte("liquidity/budget"), p.Budget, 4096); err != nil {
		return budget, nil, nil, err
	}
	if err := json.Unmarshal(p.Budget.Value, &budget); err != nil {
		return budget, nil, nil, err
	}
	raw, err := json.Marshal(budget)
	if err != nil || !bytes.Equal(raw, p.Budget.Value) {
		return budget, nil, nil, fmt.Errorf("noncanonical hybrid budget")
	}
	vault, err := HybridVaultKey()
	if err != nil {
		return budget, nil, nil, err
	}
	base, err := BankKey(Base)
	if err != nil {
		return budget, nil, nil, err
	}
	quote, err := BankKey(Quote)
	if err != nil {
		return budget, nil, nil, err
	}
	var amounts [3]*big.Int
	for i, row := range []struct {
		key []byte
		v Value
	}{{vault, p.Vault}, {base, p.PoolBase}, {quote, p.PoolQuote}} {
		if err = membership(root, banktypes.StoreKey, row.key, row.v, 1024); err != nil {
			return budget, nil, nil, err
		}
		n, err := banktypes.BalanceValueCodec.Decode(row.v.Value)
		if err != nil || n.IsNil() || !n.IsPositive() {
			return budget, nil, nil, fmt.Errorf("positive fixture balance required")
		}
		amounts[i] = n.BigInt()
	}
	if amounts[0].String() != budget.Balance {
		return budget, nil, nil, fmt.Errorf("hybrid vault backing")
	}
	return budget, amounts[1], amounts[2], nil
}

// VerifyHybridStep requires independently authenticated consecutive roots
// and one successful order. It does not authenticate headers or prove
// individual recipient credits. The ordinary fixture pins the budget policy.
func VerifyHybridStep(priorRoot, root []byte, prior, current HybridPoint,
	policy monetary.LiquidityBudgetPolicy, identity monetary.LiquidityOrderIdentity,
	publicKey, orderID string, nonce, ordinal uint64, proof OrderEvidence) error {
	raw, err := json.Marshal(policy)
	if err != nil {
		return err
	}
	pin := sha256.Sum256(raw)
	if identity.PolicyHash != hex.EncodeToString(pin[:]) || bytes.Equal(priorRoot, root) {
		return fmt.Errorf("hybrid policy or roots")
	}
	receipt, err := VerifyOrder(root, identity, publicKey, orderID, nonce, ordinal, proof)
	if err != nil {
		return err
	}
	before, x, y, err := hybridBalances(priorRoot, prior)
	if err != nil {
		return err
	}
	after, xx, yy, err := hybridBalances(root, current)
	if err != nil {
		return err
	}
	expected, err := before.Spend(policy, ordinal, receipt.VaultOutput)
	if err != nil || expected != after || after != receipt.Budget {
		return fmt.Errorf("hybrid spend or budget mismatch")
	}
	var order monetary.LiquidityOrder
	if err = json.Unmarshal(proof.Order.Value, &order); err != nil {
		return err
	}
	input, ok := new(big.Int).SetString(order.Input, 10)
	if !ok || input.Sign() <= 0 || input.BitLen() > 256 {
		return fmt.Errorf("hybrid quote input")
	}
	gain := new(big.Int).Sub(yy, y)
	if gain.Sign() <= 0 || xx.String() != receipt.BaseAfter || yy.String() != receipt.QuoteAfter ||
		new(big.Int).Sub(x, xx).String() != receipt.PoolOutput ||
		new(big.Int).Sub(input, gain).String() != receipt.ProtocolFee {
		return fmt.Errorf("hybrid pool delta")
	}
	return nil
}
