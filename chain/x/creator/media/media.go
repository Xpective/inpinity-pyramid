// Package media handles content-addressed files outside the SDK.
package media

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

const MaxBytes int64 = 1 << 30

type Content struct {
	Version   int
	Algorithm string
	Digest    string
	Format    string
	Bytes     int64
}

var (
	digest = regexp.MustCompile("^[0-9a-f]{64}$")
	format = regexp.MustCompile("^[a-z0-9][a-z0-9.+-]{0,31}/[a-z0-9][a-z0-9.+-]{0,63}$")
)

func (c Content) Valid() bool {
	return c.Version == 1 && c.Algorithm == "sha256" && digest.MatchString(c.Digest) &&
		format.MatchString(c.Format) && c.Bytes > 0 && c.Bytes <= MaxBytes
}

// Verify reads at most one byte beyond the declared length.
func (c Content) Verify(r io.Reader) error {
	if !c.Valid() {
		return fmt.Errorf("invalid content metadata")
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(r, c.Bytes+1))
	if err != nil {
		return err
	}
	if n != c.Bytes || hex.EncodeToString(h.Sum(nil)) != c.Digest {
		return fmt.Errorf("content length or digest mismatch")
	}
	return nil
}

// Put uses a private, operator-owned directory. Publish without replacing
// existing objects, even if an earlier object is corrupt.
func Put(dir, mime string, r io.Reader) (Content, error) {
	if !format.MatchString(mime) {
		return Content{}, fmt.Errorf("invalid media type")
	}
	f, err := os.CreateTemp(dir, ".asset-*")
	if err != nil {
		return Content{}, err
	}
	defer os.Remove(f.Name())
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, MaxBytes+1))
	closeErr := f.Close()
	if err != nil {
		return Content{}, err
	}
	if closeErr != nil {
		return Content{}, closeErr
	}
	c := Content{1, "sha256", hex.EncodeToString(h.Sum(nil)), mime, n}
	if !c.Valid() {
		return Content{}, fmt.Errorf("invalid file length")
	}
	if err := os.Link(f.Name(), filepath.Join(dir, c.Digest)); err != nil {
		if !os.IsExist(err) {
			return Content{}, err
		}
		if err := c.Check(dir); err != nil {
			return Content{}, err
		}
	}
	return c, nil
}

func (c Content) Check(dir string) error {
	if !c.Valid() {
		return fmt.Errorf("invalid content metadata")
	}
	path := filepath.Join(dir, c.Digest)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != c.Bytes {
		return fmt.Errorf("missing or invalid media object")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return c.Verify(f)
}
