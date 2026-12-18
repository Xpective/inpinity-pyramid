// Command knowledgeverify checks a local Python Genome V3 proof bundle offline.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
)

func verifyReceipt(r io.Reader) (string, error) {
	// All strings are fixed ASCII constants. Match Python's sorted keys and final LF.
	expected := fmt.Sprintf(`{"algorithm":"sha256-ordered-v1","count":%d,"genome_schema":3,`+
		`"genome_sha256":"%s","kind":"inpinity-knowledge-receipt-v1","previous_sha256":null,`+
		`"proofs_sha256":"%s","root":"%s","version":1}`+"\n",
		commitment.Count, commitment.Genome, commitment.BundleID, commitment.Root)
	raw, err := io.ReadAll(io.LimitReader(r, int64(len(expected)+1)))
	if err != nil {
		return "", err
	}
	if string(raw) != expected {
		return "", errors.New("unexpected registry receipt for V3")
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw)), nil
}

func run(args []string, out io.Writer) error {
	f, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer f.Close()
	if err := commitment.VerifyBundle(f); err != nil {
		return err
	}
	result := map[string]any{
		"verified_proofs": commitment.Count, "root": commitment.Root,
		"genome_sha256": commitment.Genome, "proofs_sha256": commitment.BundleID,
	}
	if len(args) == 2 {
		file, err := os.Open(args[1])
		if err != nil {
			return err
		}
		defer file.Close()
		digest, err := verifyReceipt(file)
		if err != nil {
			return err
		}
		result["receipt_sha256"] = digest
		result["registry_version"] = 1
	}
	return json.NewEncoder(out).Encode(result)
}

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: knowledgeverify PROOFS.json [RECEIPT.json]")
		os.Exit(2)
	}
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
