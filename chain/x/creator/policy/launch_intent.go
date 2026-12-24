package policy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

const LaunchTermsVersion = "inpinity.creator.launch-terms.v1"
const LaunchIntentVersion = "inpinity.creator.launch-intent.v1"

// LaunchTerms binds an exact proposed zero-supply charter and expiry.
// Operation is a unique host-derived launch operation reference. This
// format does not reserve the denomination or consume the operation.
type LaunchTerms struct {
	Origin LaunchOrigin
	Subdenom, Denom, Cap string
	Decimals uint8
	Operation string
	ValidUntilHeight uint64
}

// LaunchIntent references two independently authenticated observations.
// Both must bind the exact LaunchTermsPin. Neither is verified by this
// pure format; never accept caller-supplied references as authorization.
type LaunchIntent struct {
	Terms LaunchTerms
	FundingRef, ApprovalRef string
}

func launchHash(domain string, value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil { return "", err }
	h := sha256.Sum256(append([]byte(domain+"\x00"), raw...))
	return hex.EncodeToString(h[:]), nil
}

func LaunchTermsPin(t LaunchTerms) (string, error) {
	origin, err := LaunchOriginPin(t.Origin)
	if err != nil { return "", err }
	if !originDigest(t.Operation) || t.ValidUntilHeight < t.Origin.Height {
		return "", fmt.Errorf("invalid launch operation or expiry")
	}
	// Reuse the factory namespace and numeric checks without pretending
	// that a public origin owns a Pyramid claim.
	record := factory.Record{Denom: t.Denom, Creator: t.Origin.Owner, Subdenom: t.Subdenom,
		Decimals: t.Decimals, Cap: t.Cap, GrossMinted: "0", Burned: "0"}
	if err := factory.ValidateRecord(record, "0"); err != nil { return "", err }
	return launchHash(LaunchTermsVersion, struct {
		OriginPin, Subdenom, Denom, Cap string
		Decimals uint8
		Operation string
		ValidUntilHeight uint64
	}{origin, t.Subdenom, t.Denom, t.Cap, t.Decimals, t.Operation, t.ValidUntilHeight})
}

func LaunchIntentPin(i LaunchIntent) (string, error) {
	terms, err := LaunchTermsPin(i.Terms)
	if err != nil { return "", err }
	if !originDigest(i.FundingRef) || !originDigest(i.ApprovalRef) {
		return "", fmt.Errorf("missing or noncanonical launch evidence references")
	}
	return launchHash(LaunchIntentVersion, struct {
		TermsPin, FundingRef, ApprovalRef string
	}{terms, i.FundingRef, i.ApprovalRef})
}

// MatchLaunchIntent rejects stale or altered intent fields. Expected must
// be reconstructed from authenticated origin and independent approvals,
// not the candidate itself. Actual funding, authorization, replay and
// lifetime count checks still belong to the atomic SDK registration.
func MatchLaunchIntent(expected, candidate LaunchIntent, height uint64) error {
	a, err := LaunchIntentPin(expected)
	if err != nil { return err }
	b, err := LaunchIntentPin(candidate)
	if err != nil { return err }
	if a != b || height < expected.Terms.Origin.Height || height > expected.Terms.ValidUntilHeight {
		return fmt.Errorf("launch intent mismatch or expired")
	}
	return nil
}
