package monetary

import "fmt"

// Limits for the disposable signed EVM review profile, not mainnet policy.
const (
 EVMReviewMaxBankRows = 4096
 EVMReviewMaxStateRows = 4096
 EVMReviewMaxStateBytes = 4 * 1024 * 1024
 EVMReviewMaxClaimRows = 4096
 EVMReviewMaxEnvelopeBytes = 65536
 EVMReviewMaxTxBytes = 4096
 EVMReviewMaxTxGas = 500000
)

// Count both key and value bytes; reject before addition to avoid overflow.
// A failed observation is sticky. The caller must discard its SDK cache.
type EVMReviewStoreBudget struct { Rows, Bytes uint64; failed bool }
func (b *EVMReviewStoreBudget) Observe(keyBytes, valueBytes uint64) error {
 if b.failed || b.Rows >= EVMReviewMaxStateRows || b.Bytes > EVMReviewMaxStateBytes || keyBytes == 0 || keyBytes > EVMReviewMaxStateBytes-b.Bytes || valueBytes > EVMReviewMaxStateBytes-b.Bytes-keyBytes {
  b.failed = true
  return fmt.Errorf("EVM review state budget")
 }
 b.Rows++
 b.Bytes += keyBytes+valueBytes
 return nil
}

// The SDK meter is authoritative for SDK work. This check also requires
// the declared EVM limit to fit remaining SDK gas before invoking the VM.
// It does not reserve SDK gas, price native work or guarantee CPU bounds.
func ReviewEVMRuntimeAdmission(envelopeBytes, txBytes, gas, sdkRemaining uint64) error {
 if envelopeBytes == 0 || envelopeBytes > EVMReviewMaxEnvelopeBytes || txBytes == 0 || txBytes > EVMReviewMaxTxBytes || gas == 0 || gas > EVMReviewMaxTxGas || gas > sdkRemaining {
  return fmt.Errorf("EVM review runtime admission budget")
 }
 return nil
}
