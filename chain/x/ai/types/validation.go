package types

import (
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxIDBytes     = 64
	MaxNameBytes   = 128
	MaxFormatBytes = 64
	MaxURIBytes    = 512
	HashBytes      = 32
)

func ValidateID(s string) error {
	if len(s) == 0 || len(s) > MaxIDBytes {
		return fmt.Errorf("%w: invalid ID length", ErrInvalidInput)
	}
	for i, c := range []byte(s) {
		alnum := c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
		if !alnum && (i == 0 || c != '-' && c != '_' && c != '.') {
			return fmt.Errorf("%w: invalid ID character", ErrInvalidInput)
		}
	}
	return nil
}

func ValidateHash(b []byte) error {
	if len(b) != HashBytes {
		return fmt.Errorf("%w: expected 32-byte commitment", ErrInvalidInput)
	}
	return nil
}

func validateText(s string, max int, optional bool) error {
	if len(s) > max || !utf8.ValidString(s) || (!optional && strings.TrimSpace(s) == "") {
		return fmt.Errorf("%w: invalid text", ErrInvalidInput)
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return fmt.Errorf("%w: control character", ErrInvalidInput)
		}
	}
	return nil
}

func ValidateArtifact(hash []byte, size uint64, format, uri string, root []byte) error {
	if err := ValidateHash(hash); err != nil {
		return err
	}
	if err := ValidateHash(root); err != nil {
		return err
	}
	if size == 0 {
		return fmt.Errorf("%w: empty artifact", ErrInvalidInput)
	}
	if err := validateText(format, MaxFormatBytes, false); err != nil {
		return err
	}
	return validateText(uri, MaxURIBytes, true)
}

// ValidateRegisterModel checks payload shape, not signer authorization.
func ValidateRegisterModel(m *MsgRegisterModel) error {
	if m == nil {
		return ErrInvalidInput
	}
	if err := ValidateID(m.ModelId); err != nil {
		return err
	}
	if err := validateText(m.Name, MaxNameBytes, false); err != nil {
		return err
	}
	return ValidateArtifact(m.ArtifactSha256, m.ArtifactSizeBytes, m.ArtifactFormat, m.ArtifactUri, m.StateRoot)
}

// ValidateUpdateModelState checks payload shape; the keeper must check stored state and authority.
func ValidateUpdateModelState(m *MsgUpdateModelState) error {
	if m == nil {
		return ErrInvalidInput
	}
	if err := ValidateID(m.ModelId); err != nil {
		return err
	}
	if err := ValidateID(m.EventId); err != nil {
		return err
	}
	if m.ExpectedCurrentVersion == 0 || m.ExpectedCurrentVersion == math.MaxUint64 {
		return ErrVersionConflict
	}
	for _, h := range [][]byte{m.DatasetCommitmentSha256, m.CurriculumSha256, m.ProvenanceSha256} {
		if err := ValidateHash(h); err != nil {
			return err
		}
	}
	return ValidateArtifact(m.ArtifactSha256, m.ArtifactSizeBytes, m.ArtifactFormat, m.ArtifactUri, m.NewStateRoot)
}
