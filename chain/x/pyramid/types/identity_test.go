package types

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
)

func testGenesisIdentityV1() GenesisIdentity {
	piHash := sha256.Sum256([]byte("pi-test-digits"))
	phiHash := sha256.Sum256([]byte("phi-test-digits"))
	manifestHash := sha256.Sum256([]byte("{\"schema_version\":1}\n"))
	root := make([]byte, sha256.Size)
	for i := range root {
		root[i] = byte(i)
	}

	return GenesisIdentity{
		IdentityVersion:      GenesisIdentityVersionV1,
		GenesisSchemaVersion: 1,
		ChainID:              "inpinity-1",
		MerkleSpecID:         "draft-merkle-v1",
		GenesisSlotRoot:      root,
		CompleteRows:         1000,
		SlotCount:            1_000_000,
		PiDigitsLength:       999_999,
		PiDigitsSHA256:       piHash[:],
		PhiDigitsLength:      999_999,
		PhiDigitsSHA256:      phiHash[:],
		ManifestSHA256:       manifestHash[:],
	}
}

func TestGenesisIdentityV1CanonicalFingerprintVector(t *testing.T) {
	identity := testGenesisIdentityV1()

	canonical, err := identity.CanonicalBytes()
	require.NoError(t, err)
	require.Len(t, canonical, 228)

	fingerprint, err := identity.Fingerprint()
	require.NoError(t, err)
	require.Equal(
		t,
		"47f9eb74b7f882eaab401ab9a91e02f5f1316479768dab5e4afdadc3e3a43592",
		hex.EncodeToString(fingerprint[:]),
	)
}

func TestGenesisIdentityFingerprintBindsEveryInput(t *testing.T) {
	base := testGenesisIdentityV1()
	expected, err := base.Fingerprint()
	require.NoError(t, err)

	mutations := []func(*GenesisIdentity){
		func(i *GenesisIdentity) { i.ChainID = "inpinity-test-1" },
		func(i *GenesisIdentity) { i.MerkleSpecID = "draft-merkle-v2" },
		func(i *GenesisIdentity) { i.GenesisSlotRoot[0] ^= 1 },
		func(i *GenesisIdentity) {
			i.CompleteRows++
			i.SlotCount = i.CompleteRows * i.CompleteRows
			i.PiDigitsLength = i.SlotCount - 1
			i.PhiDigitsLength = i.SlotCount - 1
		},
		func(i *GenesisIdentity) { i.PiDigitsSHA256[0] ^= 1 },
		func(i *GenesisIdentity) { i.PhiDigitsSHA256[0] ^= 1 },
		func(i *GenesisIdentity) { i.ManifestSHA256[0] ^= 1 },
	}
	for index, mutate := range mutations {
		candidate := testGenesisIdentityV1()
		mutate(&candidate)
		actual, err := candidate.Fingerprint()
		require.NoError(t, err, "mutation %d must remain structurally valid", index)
		require.NotEqual(t, expected, actual, "mutation %d must change fingerprint", index)
	}
}

func TestGenesisIdentityRejectsInvalidInputs(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*GenesisIdentity)
	}{
		{"unsupported identity version", func(i *GenesisIdentity) { i.IdentityVersion = 2 }},
		{"empty Chain-ID", func(i *GenesisIdentity) { i.ChainID = "" }},
		{"empty Merkle spec", func(i *GenesisIdentity) { i.MerkleSpecID = "" }},
		{"short root", func(i *GenesisIdentity) { i.GenesisSlotRoot = []byte{1} }},
		{"short manifest hash", func(i *GenesisIdentity) { i.ManifestSHA256 = []byte{1} }},
		{"wrong geometry", func(i *GenesisIdentity) { i.SlotCount++ }},
		{"wrong digit length", func(i *GenesisIdentity) { i.PiDigitsLength-- }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			identity := testGenesisIdentityV1()
			test.mutate(&identity)
			_, err := identity.CanonicalBytes()
			require.ErrorIs(t, err, ErrInvalidGenesisIdentity)
		})
	}
}
