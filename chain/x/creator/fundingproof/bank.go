package fundingproof

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// VerifyDraftBankStep checks the isolated one-payment, fee-free profile.
// Caller authenticates both adjacent headers, successful SDK delivery
// and the owning store record. A settled payment creates no new claim.
func VerifyDraftBankStep(before, after monetary.NativeCheckpointIdentity,
	start, end money.NativeBankEvidence, allocation access.NativeFundingAllocation,
	expectedID string, signed []byte) error {
	if before.ChainID != after.ChainID || before.GenesisHash != after.GenesisHash ||
		after.StateHeight < 2 || after.StateHeight-1 != before.StateHeight || before.AppHash == after.AppHash ||
		allocation.ChainID != after.ChainID || allocation.GenesisHash != after.GenesisHash ||
		allocation.Height != uint64(after.StateHeight) || allocation.Denom != lock.NativeDenom ||
		allocation.MsgIndex != 0 || allocation.TransferIndex != 0 || len(signed) == 0 || len(signed) > 65536 {
		return fmt.Errorf("draft bank transition scope")
	}
	sum := sha256.Sum256(signed)
	id, err := access.FundingAllocationID(allocation)
	if err != nil || id != expectedID || allocation.TxHash != hex.EncodeToString(sum[:]) {
		return fmt.Errorf("draft payment identity")
	}
	initial, err := money.VerifyNativeCustodyBank(before, start)
	if err != nil {
		return err
	}
	final, err := money.VerifyNativeCustodyBank(after, end)
	if err != nil {
		return err
	}
	return monetary.ReviewEVMNativeConservation(initial, final, []monetary.EVMNativeTransfer{{
		From: allocation.Source, To: allocation.Destination, Amount: allocation.Units,
	}})
}
