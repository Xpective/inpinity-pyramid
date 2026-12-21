// recoverylog seals an ordered drill transcript with an ephemeral Ed25519 key.
// Verification requires a public key and terminal hash from outside the log.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

var phases = [...]string{"peers", "history", "snapshot", "lineage", "reexport"}

type entry struct {
	Phase, Evidence, Previous, Signature string
}

type book struct {
	Public  string  `json:"public"`
	Entries []entry `json:"entries"`
	Head    string  `json:"head"`
}

func message(e entry) []byte {
	return []byte("inpinity.recoverylog.v1\x00" + e.Phase + "\x00" + e.Evidence + "\x00" + e.Previous)
}

func link(e entry) string {
	sum := sha256.Sum256(append(message(e), e.Signature...))
	return hex.EncodeToString(sum[:])
}

func validHash(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == sha256.Size && hex.EncodeToString(b) == s
}

func seal(values []string) (book, error) {
	if len(values) != len(phases) {
		return book{}, fmt.Errorf("incomplete drill")
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return book{}, err
	}
	b := book{Public: hex.EncodeToString(pub)}
	for i, value := range values {
		if !validHash(value) {
			return book{}, fmt.Errorf("invalid evidence at %d", i)
		}
		e := entry{Phase: phases[i], Evidence: value, Previous: b.Head}
		e.Signature = hex.EncodeToString(ed25519.Sign(key, message(e)))
		b.Entries = append(b.Entries, e)
		b.Head = link(e)
	}
	return b, nil
}

func verify(b book, public, head string) error {
	if !validHash(public) || public != b.Public || len(b.Entries) != len(phases) {
		return fmt.Errorf("wrong signer or length")
	}
	pub, _ := hex.DecodeString(public)
	prev := ""
	for i, e := range b.Entries {
		sig, err := hex.DecodeString(e.Signature)
		if err != nil || hex.EncodeToString(sig) != e.Signature || e.Phase != phases[i] ||
			e.Previous != prev || !validHash(e.Evidence) || !ed25519.Verify(pub, message(e), sig) {
			return fmt.Errorf("invalid incident entry %d", i)
		}
		prev = link(e)
	}
	if prev != b.Head || prev != head {
		return fmt.Errorf("wrong terminal hash")
	}
	return nil
}

func run(args []string, in io.Reader, out io.Writer) error {
	raw, err := io.ReadAll(io.LimitReader(in, 16385))
	if err != nil || len(raw) > 16384 {
		return fmt.Errorf("invalid input")
	}
	if len(args) == 1 && args[0] == "seal" {
		var values []string
		if err := json.Unmarshal(raw, &values); err != nil {
			return err
		}
		b, err := seal(values)
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(b)
	}
	if len(args) == 3 && args[0] == "verify" {
		var b book
		if err := json.Unmarshal(raw, &b); err != nil {
			return err
		}
		canonical, err := json.Marshal(b)
		if err != nil || !bytes.Equal(canonical, bytes.TrimSpace(raw)) {
			return fmt.Errorf("expected canonical transcript")
		}
		return verify(b, args[1], args[2])
	}
	return fmt.Errorf("usage: recoverylog seal | recoverylog verify PUBLIC HEAD")
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
