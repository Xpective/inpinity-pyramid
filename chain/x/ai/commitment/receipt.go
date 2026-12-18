package commitment

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
)

// VerifyReceipt checks the canonical first receipt against the frozen V3 pins.
// Bundle verification is a separate offline operation.
func VerifyReceipt(r io.Reader) (string, error) {
	// All strings are fixed ASCII constants. Match Python's sorted keys and final LF.
	expected := fmt.Sprintf(`{"algorithm":"sha256-ordered-v1","count":%d,"genome_schema":3,`+
		`"genome_sha256":"%s","kind":"inpinity-knowledge-receipt-v1","previous_sha256":null,`+
		`"proofs_sha256":"%s","root":"%s","version":1}`+"\n",
		Count, Genome, BundleID, Root)
	raw, err := io.ReadAll(io.LimitReader(r, int64(len(expected)+1)))
	if err != nil {
		return "", err
	}
	if string(raw) != expected {
		return "", errors.New("unexpected registry receipt for V3")
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw)), nil
}
