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
	if len(args) == 4 && args[0] == "--study-index" {
		file, err := os.Open(args[1])
		if err != nil {
			return err
		}
		defer file.Close()
		result, err := commitment.VerifyStudyIndexProof(file, args[2], args[3])
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(result)
	}
	if len(args) == 3 && args[0] == "--study-pages" {
		result, err := commitment.VerifyStudyPages(args[1], args[2], 4096)
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(result)
	}
	if len(args) < 1 || len(args) > 2 {
		return fmt.Errorf("invalid knowledgeverify arguments")
	}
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
	if len(os.Args) < 2 || len(os.Args) > 5 {
		fmt.Fprintln(os.Stderr, "usage: knowledgeverify PROOFS.json [RECEIPT.json] | --study-pages ROOT EXPECTED_TAIL | --study-index PROOF.json EXPECTED_INDEX WINDOW")
		os.Exit(2)
	}
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
