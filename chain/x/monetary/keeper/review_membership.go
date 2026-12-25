package keeper

import "fmt"

// VerifyReviewMembership checks exactly one independently selected SDK
// store and key against an externally trusted root. It does not interpret
// the value, select a trusted header, or establish source completeness.
func VerifyReviewMembership(root []byte, store string, key []byte, row MonetaryStateValue) error {
	if len(store) == 0 || len(store) > 128 || len(key) == 0 || len(key) > 256 ||
		row.Proof == nil || len(row.Proof.Ops) != 2 {
		return fmt.Errorf("review membership scope")
	}
	for _, op := range row.Proof.Ops {
		if len(op.Key) > 256 || len(op.Data) == 0 {
			return fmt.Errorf("review proof shape")
		}
	}
	return monetaryMembership(root, store, key, row, 1<<20)
}
