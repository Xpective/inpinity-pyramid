package types

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"unicode/utf8"
)

const (
	// GenesisIdentityVersionV1 identifies the canonical fingerprint encoding below.
	GenesisIdentityVersionV1 uint32 = 1
	genesisIdentityDomain           = "INPFINITY-PYRAMID-IDENTITY\x00"
)

var ErrInvalidGenesisIdentity = errors.New("invalid Pyramid genesis identity")

// GenesisIdentity is an off-chain identity record for one deployment's
// canonical Pyramid genesis. ChainID and ManifestSHA256 are supplied by the
// deployment/auditor; all other values must be derived from validated genesis
// state. This record is not consensus state and does not authenticate itself.
type GenesisIdentity struct {
	IdentityVersion      uint32
	GenesisSchemaVersion uint32
	ChainID              string
	MerkleSpecID         string
	GenesisSlotRoot      []byte
	CompleteRows         uint64
	SlotCount            uint64
	PiDigitsLength       uint64
	PiDigitsSHA256       []byte
	PhiDigitsLength      uint64
	PhiDigitsSHA256      []byte
	ManifestSHA256       []byte
}

// CanonicalBytes returns the language-independent v1 binary encoding.
//
// Encoding: domain bytes; uint32 big-endian identity version; uint32
// big-endian Genesis schema version; two UTF-8 strings each prefixed by a
// uint32 big-endian byte length; 32-byte root; uint64 big-endian rows and
// slots; then, for Pi and Phi, uint64 big-endian exact stored-byte length
// followed by the 32-byte SHA-256; finally the 32-byte SHA-256 of the exact
// raw manifest.json bytes. The fingerprint field is deliberately absent.
func (i GenesisIdentity) CanonicalBytes() ([]byte, error) {
	if err := i.Validate(); err != nil {
		return nil, err
	}

	var out bytes.Buffer
	out.WriteString(genesisIdentityDomain)
	writeU32(&out, i.IdentityVersion)
	writeU32(&out, i.GenesisSchemaVersion)
	writeString(&out, i.ChainID)
	writeString(&out, i.MerkleSpecID)
	out.Write(i.GenesisSlotRoot)
	writeU64(&out, i.CompleteRows)
	writeU64(&out, i.SlotCount)
	writeU64(&out, i.PiDigitsLength)
	out.Write(i.PiDigitsSHA256)
	writeU64(&out, i.PhiDigitsLength)
	out.Write(i.PhiDigitsSHA256)
	out.Write(i.ManifestSHA256)
	return out.Bytes(), nil
}

// Validate checks structural and current v1 Genesis invariants. It does not
// recompute the Merkle root or verify the manifest; callers must build this
// record from independently validated inputs.
func (i GenesisIdentity) Validate() error {
	if i.IdentityVersion != GenesisIdentityVersionV1 {
		return fmt.Errorf("%w: unsupported identity version %d", ErrInvalidGenesisIdentity, i.IdentityVersion)
	}
	if i.GenesisSchemaVersion == 0 {
		return fmt.Errorf("%w: Genesis schema version must be positive", ErrInvalidGenesisIdentity)
	}
	if !validIdentityString(i.ChainID) {
		return fmt.Errorf("%w: Chain-ID must be non-empty valid UTF-8", ErrInvalidGenesisIdentity)
	}
	if !validIdentityString(i.MerkleSpecID) {
		return fmt.Errorf("%w: Merkle specification ID must be non-empty valid UTF-8", ErrInvalidGenesisIdentity)
	}
	if len(i.GenesisSlotRoot) != sha256.Size {
		return fmt.Errorf("%w: Genesis root must contain 32 bytes", ErrInvalidGenesisIdentity)
	}
	if len(i.PiDigitsSHA256) != sha256.Size || len(i.PhiDigitsSHA256) != sha256.Size {
		return fmt.Errorf("%w: Pi and Phi SHA-256 values must contain 32 bytes", ErrInvalidGenesisIdentity)
	}
	if len(i.ManifestSHA256) != sha256.Size {
		return fmt.Errorf("%w: manifest SHA-256 must contain 32 bytes", ErrInvalidGenesisIdentity)
	}
	if i.CompleteRows == 0 || i.CompleteRows > math.MaxUint64/i.CompleteRows {
		return fmt.Errorf("%w: complete row count is invalid", ErrInvalidGenesisIdentity)
	}
	if i.CompleteRows*i.CompleteRows != i.SlotCount {
		return fmt.Errorf("%w: slot count must equal complete rows squared", ErrInvalidGenesisIdentity)
	}
	if i.SlotCount == 0 || i.PiDigitsLength != i.SlotCount-1 || i.PhiDigitsLength != i.SlotCount-1 {
		return fmt.Errorf("%w: stored Pi and Phi lengths must each equal slot count minus one", ErrInvalidGenesisIdentity)
	}
	return nil
}

// Fingerprint returns the SHA-256 digest of CanonicalBytes.
func (i GenesisIdentity) Fingerprint() ([sha256.Size]byte, error) {
	canonical, err := i.CanonicalBytes()
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	return sha256.Sum256(canonical), nil
}

func validIdentityString(value string) bool {
	return value != "" && utf8.ValidString(value) && uint64(len(value)) <= math.MaxUint32
}

func writeU32(out *bytes.Buffer, value uint32) {
	var encoded [4]byte
	binary.BigEndian.PutUint32(encoded[:], value)
	out.Write(encoded[:])
}

func writeU64(out *bytes.Buffer, value uint64) {
	var encoded [8]byte
	binary.BigEndian.PutUint64(encoded[:], value)
	out.Write(encoded[:])
}

func writeString(out *bytes.Buffer, value string) {
	writeU32(out, uint32(len(value)))
	out.WriteString(value)
}
