// Command knowledgeverify checks a local Python Genome V3 proof bundle offline.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
)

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
		digest, err := commitment.VerifyReceipt(file)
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
