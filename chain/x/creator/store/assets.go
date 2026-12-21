package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"

	"github.com/xpective/inpinity-pyramid/chain/x/creator/media"
)

// The fixture pins the published Pyramid dataset. No external I/O during replay.
const AssetRoot = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"

type Disclosure struct {
	Human string
	Tools []string
}

type Revision struct {
	ChainID, Root, Project, Denom string
	Slot                         uint64
	Asset                        string
	Number                       uint64
	Previous                     string
	Parents                      []string
	Content                      media.Content
	SubmittedBy, License         string
	Assistance                   *Disclosure
}

type Witness struct {
	Evidence             string
	PublicKey, Signature []byte
}

type Publication struct {
	Revision             Revision
	Witnesses            []Witness
	PublicKey, Signature []byte
}

func label(s string, max int) bool {
	return len(s) > 0 && len(s) <= max && utf8.ValidString(s) &&
		strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}

func (r Revision) ID() string {
	data, _ := json.Marshal(r)
	sum := sha256.Sum256(append([]byte("inpinity.asset.revision.v1\x00"), data...))
	return hex.EncodeToString(sum[:])
}

// Witnesses sign the precise revision and their own evidence reference.
func (r Revision) WitnessBytes(evidence string) []byte {
	return []byte("inpinity.asset.witness.v1\x00" + r.ID() + "\x00" + evidence)
}

// The controller also commits to the complete set of witness statements.
func (p Publication) SignBytes() []byte {
	data, _ := json.Marshal(p.Witnesses)
	return append([]byte("inpinity.asset.publish.v1\x00"+p.Revision.ID()+"\x00"), data...)
}

func assetSigner(key, sig, message []byte) string {
	if len(key) != 33 || (key[0] != 2 && key[0] != 3) || len(sig) != 64 {
		return ""
	}
	pub := &secp256k1.PubKey{Key: key}
	if !pub.VerifySignature(message, sig) {
		return ""
	}
	return hex.EncodeToString(pub.Address())
}

func (p Publication) verify(controller string) error {
	r := p.Revision
	if !label(r.ChainID, 64) || r.Root != AssetRoot || !handle.MatchString(r.Asset) ||
		!r.Content.Valid() || !label(r.SubmittedBy, 120) || !label(r.License, 256) ||
		len(r.Parents) > 8 || len(p.Witnesses) > 8 || len(p.Witnesses) == 1 {
		return fmt.Errorf("invalid publication metadata")
	}
	if a := r.Assistance; a != nil {
		if !label(a.Human, 512) || len(a.Tools) > 8 {
			return fmt.Errorf("invalid disclosure")
		}
		for _, tool := range a.Tools {
			if !label(tool, 80) {
				return fmt.Errorf("invalid tool declaration")
			}
		}
	}
	seen := map[string]bool{controller: true}
	var last string
	for _, w := range p.Witnesses {
		if !evidenceDigest.MatchString(w.Evidence) || w.Evidence <= last {
			return fmt.Errorf("expected distinct ordered evidence")
		}
		id := assetSigner(w.PublicKey, w.Signature, r.WitnessBytes(w.Evidence))
		if id == "" || seen[id] {
			return fmt.Errorf("invalid or repeated witness")
		}
		seen[id], last = true, w.Evidence
	}
	if assetSigner(p.PublicKey, p.Signature, p.SignBytes()) != controller {
		return fmt.Errorf("invalid controller attestation")
	}
	return nil
}

func (v *ProjectView) publish(e ProjectEvent) error {
	p := e.Action.Publication
	if p == nil || e.Actor != v.Controller || v.Project.Status != "active" {
		return fmt.Errorf("unauthorized publication")
	}
	r := p.Revision
	if r.Project != e.Action.Project || r.Denom != v.Project.Charter.Denom || r.Slot != v.Project.Slot {
		return fmt.Errorf("project origin mismatch")
	}
	head := v.Heads[r.Asset]
	if r.Previous != head || r.Number != v.Revisions[head].Revision.Number+1 {
		return fmt.Errorf("revision gap or stale predecessor")
	}
	if len(r.Parents) > 8 {
		return fmt.Errorf("too many sources")
	}
	var last string
	for _, source := range r.Parents {
		if _, ok := v.Revisions[source]; !ok || source <= last || source == head {
			return fmt.Errorf("unknown or duplicate source")
		}
		last = source
	}
	if err := p.verify(v.Controller); err != nil {
		return err
	}
	if v.Heads == nil {
		v.Heads = make(map[string]string)
		v.Revisions = make(map[string]Publication)
	}
	id := r.ID()
	v.Heads[r.Asset], v.Revisions[id] = id, *p
	return nil
}
