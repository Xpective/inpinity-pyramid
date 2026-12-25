package keeper

import (
	"encoding/hex"
	"fmt"
	"math/big"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// ReviewNativeSendEvents is restricted to fee-free single-denom sends
// in the disposable SDK profile. Compare every transfer event in order
// with an independent plan. Events alone are not a consensus state proof.
// Failed deliveries must have no committed transfers in this profile.
func ReviewNativeSendEvents(result *abci.ExecTxResult, plan []monetary.EVMNativeTransfer) error {
	if result == nil || len(result.Events) > 16384 || len(plan) > 4096 ||
		(result.Code != 0 && len(plan) != 0) {
		return fmt.Errorf("native send result scope")
	}
	seen := 0
	for _, event := range result.Events {
		if event.Type != "transfer" {
			continue
		}
		if seen >= len(plan) || len(event.Attributes) > 16 {
			return fmt.Errorf("unexpected transfer")
		}
		fields := make(map[string]string, 3)
		for _, attr := range event.Attributes {
			switch attr.Key {
			case "sender", "recipient", "amount":
				if _, exists := fields[attr.Key]; exists || len(attr.Value) > 256 {
					return fmt.Errorf("ambiguous transfer attribute")
				}
				fields[attr.Key] = attr.Value
			}
		}
		move := plan[seen]
		from, err := sdk.AccAddressFromBech32(fields["sender"])
		if err != nil || hex.EncodeToString(from) != move.From {
			return fmt.Errorf("transfer sender mismatch")
		}
		to, err := sdk.AccAddressFromBech32(fields["recipient"])
		if err != nil || hex.EncodeToString(to) != move.To || move.From == move.To {
			return fmt.Errorf("transfer recipient mismatch")
		}
		if len(move.Amount) > 78 {
			return fmt.Errorf("transfer amount bound")
		}
		n, ok := new(big.Int).SetString(move.Amount, 10)
		if !ok || n.Sign() <= 0 || n.BitLen() > 256 ||
			n.String() != move.Amount || fields["amount"] != move.Amount+lock.NativeDenom {
			return fmt.Errorf("transfer amount mismatch")
		}
		seen++
	}
	if seen != len(plan) {
		return fmt.Errorf("incomplete transfer events")
	}
	return nil
}
