// Command knowledgeverify checks a local Python Genome V3 proof bundle offline.
package main

import (
	"fmt"
	"os"

	"github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: knowledgeverify PROOFS.json")
		os.Exit(2)
	}
	f, err := os.Open(os.Args[1])
	if err == nil {
		err = commitment.VerifyBundle(f)
		f.Close()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf(`{"verified_proofs":%d,"root":"%s","genome_sha256":"%s","proofs_sha256":"%s"}`+"\n",
		commitment.Count, commitment.Root, commitment.Genome, commitment.BundleID)
}
