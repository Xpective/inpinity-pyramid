package merkle

import (
	"path/filepath"
	"testing"
)

func smallProofTree(t *testing.T) (*GenesisProofTree, Hash) {
	t.Helper()
	root := mustHash(t, "3b0de0e9d4329457a107a9d7a53dfc6bf4898961604a9fc9a6aaf1e2b46755b1")
	tree, err := BuildGenesisProofTree([]byte("141"), []byte("618"), 3, root)
	if err != nil {
		t.Fatal(err)
	}
	return tree, root
}

func TestDraftProofSmallAndPadding(t *testing.T) {
	tree, root := smallProofTree(t)
	proofs, err := tree.ProofBatch([]Coordinate{{1, 1}, {2, 1}, {2, 2}})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range proofs {
		if err := VerifyGenesisProof(p, root, 3); err != nil {
			t.Fatal(err)
		}
	}
	if proofs[2].Siblings[0] != PaddingHash() || proofs[2].Pi != 4 || proofs[2].Phi != 1 {
		t.Fatal("wrong final real leaf or padding sibling")
	}
	if _, err := tree.Proof(Coordinate{2, 3}); err == nil {
		t.Fatal("padding is not a real slot")
	}
}

func TestDraftProofSingleLeaf(t *testing.T) {
	root, err := GenesisRoot(nil, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := BuildGenesisProofTree(nil, nil, 1, root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := tree.Proof(Coordinate{1, 1})
	if err != nil || len(p.Siblings) != 0 {
		t.Fatalf("unexpected single-leaf proof: %v", err)
	}
	if err := VerifyGenesisProof(p, root, 1); err != nil {
		t.Fatal(err)
	}
}

func TestDraftProofMutationRejected(t *testing.T) {
	tree, root := smallProofTree(t)
	p, err := tree.Proof(Coordinate{2, 2})
	if err != nil {
		t.Fatal(err)
	}
	mutations := []func(*GenesisProof){
		func(p *GenesisProof) { p.Pi = 5 },
		func(p *GenesisProof) { p.Phi = 10 },
		func(p *GenesisProof) { p.Coordinate.Position = 1 },
		func(p *GenesisProof) { p.Coordinate.Row = ^uint64(0) },
		func(p *GenesisProof) { p.SlotCount = 4 },
		func(p *GenesisProof) { p.Root[0] ^= 1 },
		func(p *GenesisProof) { p.ProofVersion++ },
		func(p *GenesisProof) { p.EncodingVersion++ },
		func(p *GenesisProof) { p.Siblings[0][0] ^= 1 },
		func(p *GenesisProof) { p.Siblings = p.Siblings[:1] },
		func(p *GenesisProof) { p.Siblings[0], p.Siblings[1] = p.Siblings[1], p.Siblings[0] },
	}
	for i, mutate := range mutations {
		bad := p
		bad.Siblings = append([]Hash(nil), p.Siblings...)
		mutate(&bad)
		if err := VerifyGenesisProof(bad, root, 3); err == nil {
			t.Fatalf("mutation %d accepted", i)
		}
	}
	if err := VerifyGenesisProof(p, root, 4); err == nil {
		t.Fatal("untrusted slot count accepted")
	}
}

func TestDraftProofBoundedBuildAndBatch(t *testing.T) {
	tree, root := smallProofTree(t)
	for _, count := range []uint64{0, MaxProofSlots + 1, ^uint64(0)} {
		if _, err := BuildGenesisProofTree(nil, nil, count, root); err == nil {
			t.Fatal("invalid capacity accepted")
		}
	}
	if _, err := BuildGenesisProofTree(nil, nil, 3, root); err == nil {
		t.Fatal("missing digits accepted")
	}
	if _, err := BuildGenesisProofTree([]byte("x4"), []byte("61"), 3, root); err == nil {
		t.Fatal("invalid digits accepted")
	}
	if _, err := BuildGenesisProofTree([]byte("24"), []byte("61"), 3, root); err == nil {
		t.Fatal("incorrect root accepted")
	}
	for _, batch := range [][]Coordinate{
		nil, make([]Coordinate, MaxProofBatch+1), {{1, 1}, {1, 1}}, {{1, 1}, {2, 3}},
	} {
		if got, err := tree.ProofBatch(batch); err == nil || got != nil {
			t.Fatal("invalid batch did not fail atomically")
		}
	}
}

func TestDraftProofCopiesInputsAndOutputs(t *testing.T) {
	pi, phi := []byte("14"), []byte("61")
	root, err := GenesisRoot(pi, phi, 3)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := BuildGenesisProofTree(pi, phi, 3, root)
	if err != nil {
		t.Fatal(err)
	}
	pi[1], phi[1] = '9', '9'
	p, err := tree.Proof(Coordinate{2, 2})
	if err != nil {
		t.Fatal(err)
	}
	p.Siblings[0][0] ^= 1
	again, err := tree.Proof(Coordinate{2, 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyGenesisProof(again, root, 3); err != nil {
		t.Fatal(err)
	}
}

func TestDraftProofProductionGenesis(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "..", "artifacts", "genesis")
	pi := readGzipDigits(t, filepath.Join(dir, "pi_dec.bin.gz"))
	phi := readGzipDigits(t, filepath.Join(dir, "phi_dec.bin.gz"))
	root := mustHash(t, "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356")
	tree, err := BuildGenesisProofTree(pi, phi, MaxProofSlots, root)
	if err != nil {
		t.Fatal(err)
	}
	coords := []Coordinate{{1, 1}, {2, 1}, {500, 500}, {1000, 1000}, {1000, 1999}}
	proofs, err := tree.ProofBatch(coords)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range proofs {
		if p.Coordinate != coords[i] || len(p.Siblings) != 20 {
			t.Fatal("wrong coordinate or proof depth")
		}
		if err := VerifyGenesisProof(p, root, MaxProofSlots); err != nil {
			t.Fatal(err)
		}
	}
}
