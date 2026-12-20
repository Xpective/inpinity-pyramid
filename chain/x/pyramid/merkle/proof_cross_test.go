package merkle

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The Python reference is run separately; Go's ordinary test suite has no
// Python runtime dependency. CI explicitly supplies the generated vector file.
func TestDraftProofPythonCrossCheck(t *testing.T) {
	path := os.Getenv("INPINITY_PROOF_VECTORS")
	if path == "" {
		t.Skip("set INPINITY_PROOF_VECTORS to the independently generated vector file")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Schema          string `json:"schema"`
		ProofVersion    uint32 `json:"proof_version"`
		EncodingVersion uint32 `json:"encoding_version"`
		MerkleStatus    string `json:"merkle_status"`
		Identity        struct {
			Rows      uint64 `json:"complete_rows"`
			Count     uint64 `json:"slot_count"`
			Root      string `json:"genesis_slot_root"`
			PiLength  uint64 `json:"pi_digits_length"`
			PhiLength uint64 `json:"phi_digits_length"`
			PiHash    string "json:\"pi_digits_sha256\""
			PhiHash   string "json:\"phi_digits_sha256\""
		} `json:"identity"`
		Vectors []struct {
			Row      uint64   `json:"row"`
			Position uint64   `json:"position"`
			Pi       byte     `json:"pi"`
			Phi      byte     `json:"phi"`
			Siblings []string `json:"siblings"`
		} `json:"vectors"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const rootHex = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
	root := mustHash(t, rootHex)
	id := fixture.Identity
	if fixture.Schema != "inpinity.genesis-guard.v1" ||
		fixture.MerkleStatus != "DRAFT_NOT_FROZEN" ||
		fixture.ProofVersion != DraftProofVersion || fixture.EncodingVersion != DraftEncodingVersion ||
		id.Root != rootHex || id.Count != MaxProofSlots || id.Rows != 1000 ||
		id.PiLength != MaxProofSlots-1 || id.PhiLength != MaxProofSlots-1 {
		t.Fatal("unexpected proof fixture descriptor")
	}
	dir := filepath.Join("..", "..", "..", "..", "artifacts", "genesis")
	pi := readGzipDigits(t, filepath.Join(dir, "pi_dec.bin.gz"))
	phi := readGzipDigits(t, filepath.Join(dir, "phi_dec.bin.gz"))
	piHash, phiHash := sha256.Sum256(pi[:MaxProofSlots-1]), sha256.Sum256(phi[:MaxProofSlots-1])
	if id.PiHash != hex.EncodeToString(piHash[:]) || id.PhiHash != hex.EncodeToString(phiHash[:]) {
		t.Fatal("stored digit identity differs")
	}
	tree, err := BuildGenesisProofTree(pi, phi, id.Count, root)
	if err != nil {
		t.Fatal(err)
	}
	coords := []Coordinate{{1, 1}, {2, 1}, {2, 2}, {500, 500}, {1000, 1000}, {1000, 1999}}
	if len(fixture.Vectors) != len(coords) {
		t.Fatal("unexpected vector count")
	}
	for i, v := range fixture.Vectors {
		c := Coordinate{v.Row, v.Position}
		if c != coords[i] {
			t.Fatal("unexpected vector coordinate")
		}
		p, err := tree.Proof(c)
		if err != nil {
			t.Fatal(err)
		}
		if p.Pi != v.Pi || p.Phi != v.Phi || len(p.Siblings) != len(v.Siblings) {
			t.Fatal("Go/Python slot or path length mismatch")
		}
		for j, sibling := range v.Siblings {
			if sibling != hex.EncodeToString(p.Siblings[j][:]) {
				t.Fatalf("Go/Python path mismatch at %v level %d", c, j)
			}
			p.Siblings[j] = mustHash(t, sibling)
		}
		if err := VerifyGenesisProof(p, root, id.Count); err != nil {
			t.Fatal(err)
		}
		t.Logf("PASS Python/Go slot (%d,%d), Pi=%d Phi=%d, %d siblings",
			c.Row, c.Position, p.Pi, p.Phi, len(p.Siblings))
	}
}
