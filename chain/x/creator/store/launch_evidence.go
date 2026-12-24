package store

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

const LaunchEvidenceVersion = "inpinity.creator.launch-evidence.v1"

const (
	LaunchFundingRole = "funding"
	LaunchApprovalRole = "approval"
)

// LaunchEvidenceStatement attests to one exact terms digest and stable
// evidence reference. Reference identifies the underlying observation,
// not this signature. Funding settlement, finality and source ownership
// must be checked by the authorized reviewer against authoritative data.
type LaunchEvidenceStatement struct {
	Domain, Role, TermsPin, Reference string
	ObservedHeight uint64
}

// Reuse the existing package digest format; launch references also reject zero.
func validLaunchEvidenceDigest(s string) bool {
	return evidenceDigest.MatchString(s) &&
		s != "0000000000000000000000000000000000000000000000000000000000000000"
}

func (s LaunchEvidenceStatement) SignBytes() ([]byte, error) {
	if s.Domain != LaunchEvidenceVersion ||
		(s.Role != LaunchFundingRole && s.Role != LaunchApprovalRole) ||
		!validLaunchEvidenceDigest(s.TermsPin) || !validLaunchEvidenceDigest(s.Reference) || s.ObservedHeight == 0 {
		return nil, fmt.Errorf("invalid launch evidence statement")
	}
	return json.Marshal(s)
}

type SignedLaunchEvidence struct {
	Statement LaunchEvidenceStatement
	PublicKey, Signature []byte
}

// LaunchEvidenceAuthorities is a trusted host fixture configuration, not
// a signed transaction field or a production reviewer registry.
type LaunchEvidenceAuthorities struct {
	FundingReviewer, ApprovalReviewer string
}

func verifyLaunchStatement(p SignedLaunchEvidence, role, terms, ref, reviewer string, originHeight, height uint64) error {
	s := p.Statement
	if s.Role != role || s.TermsPin != terms || s.Reference != ref ||
		s.ObservedHeight < originHeight || s.ObservedHeight > height {
		return fmt.Errorf("launch evidence context mismatch")
	}
	if len(p.PublicKey) != 33 || (p.PublicKey[0] != 2 && p.PublicKey[0] != 3) || len(p.Signature) != 64 {
		return fmt.Errorf("invalid launch evidence signature encoding")
	}
	pub := &secp256k1.PubKey{Key: p.PublicKey}
	raw, err := s.SignBytes()
	if err != nil { return err }
	if hex.EncodeToString(pub.Address()) != reviewer || !pub.VerifySignature(raw, p.Signature) {
		return fmt.Errorf("unauthorized launch evidence signature")
	}
	return nil
}

// ReviewSignedLaunchEvidence authenticates two independently configured
// reviewers' signatures. It does NOT prove funds were transferred, prevent
// replay, consume authority, or grant a launch. The host must reconstruct
// origin, pin trusted reviewer policy, verify underlying evidence and use
// existing factory history in the same cache as eventual registration.
func ReviewSignedLaunchEvidence(intent policy.LaunchIntent, height uint64, authorities LaunchEvidenceAuthorities, funding, approval SignedLaunchEvidence) error {
	if err := policy.MatchLaunchIntent(intent, intent, height); err != nil { return err }
	owner := intent.Terms.Origin.Owner
	if !account.MatchString(authorities.FundingReviewer) || !account.MatchString(authorities.ApprovalReviewer) ||
		authorities.FundingReviewer == owner || authorities.ApprovalReviewer == owner ||
		authorities.FundingReviewer == authorities.ApprovalReviewer || intent.FundingRef == intent.ApprovalRef {
		return fmt.Errorf("independent launch reviewers required")
	}
	terms, err := policy.LaunchTermsPin(intent.Terms)
	if err != nil { return err }
	if err := verifyLaunchStatement(funding, LaunchFundingRole, terms, intent.FundingRef, authorities.FundingReviewer, intent.Terms.Origin.Height, height); err != nil {
		return err
	}
	return verifyLaunchStatement(approval, LaunchApprovalRole, terms, intent.ApprovalRef, authorities.ApprovalReviewer, intent.Terms.Origin.Height, height)
}
