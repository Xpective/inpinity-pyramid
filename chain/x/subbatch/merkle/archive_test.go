package merkle

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	cmt "github.com/cometbft/cometbft/types"
)

// The disposable drill supplies this file after the regular Go suite.
func TestCometArchiveProofs(t *testing.T) {
	path := os.Getenv("INPINITY_DRILL_ARCHIVE")
	if path == "" {
		t.Skip("requires disposable block archive")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var archive struct {
		Blocks []struct {
			Height   int64
			DataHash string `json:"data_hash"`
			Txs      [][]byte
			Codes    []uint32
		}
	}
	if err := json.Unmarshal(raw, &archive); err != nil {
		t.Fatal(err)
	}
	var success, failed int
	for i, block := range archive.Blocks {
		txs := make(cmt.Txs, len(block.Txs))
		for j, rawTx := range block.Txs {
			txs[j] = cmt.Tx(rawTx)
		}
		root := txs.Hash()
		if block.Height != int64(i+2) || len(block.Codes) != len(txs) || hex.EncodeToString(root) != block.DataHash {
			t.Fatalf("invalid archived block %d", block.Height)
		}
		for j, tx := range txs {
			proof := txs.Proof(j)
			if !bytes.Equal(proof.Data, tx) || proof.Validate(root) != nil {
				t.Fatalf("proof rejected at %d/%d", block.Height, j)
			}
			proof.Data = append(bytes.Clone(tx), 0)
			if proof.Validate(root) == nil {
				t.Fatalf("changed TX accepted at %d/%d", block.Height, j)
			}
			if block.Codes[j] == 0 {
				success++
			} else {
				failed++
			}
		}
	}
	if len(archive.Blocks) != 100 || success != 10 || failed != 10 {
		t.Fatalf("unexpected drill coverage: %d blocks, %d successes, %d failures", len(archive.Blocks), success, failed)
	}
}
