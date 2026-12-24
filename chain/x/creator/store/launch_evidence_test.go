package store

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

func TestSignedLaunchEvidenceBinding(t *testing.T) {
	f, a := secp256k1.GenPrivKey(), secp256k1.GenPrivKey()
	o := policy.LaunchOrigin{Kind: policy.OriginPublic, ChainID: "fixture-1", GenesisHash: strings.Repeat("a",64), Owner: owner, Project: "atlas", At: 10, Height: 2}
	i := policy.LaunchIntent{Terms: policy.LaunchTerms{Origin:o, Subdenom:"atlas", Denom:"factory/"+owner+"/atlas", Cap:"1000", Decimals:6, Operation:strings.Repeat("b",64), ValidUntilHeight:20}, FundingRef:strings.Repeat("c",64), ApprovalRef:strings.Repeat("d",64)}
	auth := LaunchEvidenceAuthorities{hex.EncodeToString(f.PubKey().Address()),hex.EncodeToString(a.PubKey().Address())}
	terms, err := policy.LaunchTermsPin(i.Terms)
	require.NoError(t, err)
	sign := func(k *secp256k1.PrivKey, s LaunchEvidenceStatement) SignedLaunchEvidence {
		t.Helper()
		raw, err := s.SignBytes()
		require.NoError(t, err)
		sig, err := k.Sign(raw)
		require.NoError(t, err)
		return SignedLaunchEvidence{s,k.PubKey().Bytes(),sig}
	}
	fund := sign(f,LaunchEvidenceStatement{LaunchEvidenceVersion,LaunchFundingRole,terms,i.FundingRef,5})
	approve := sign(a,LaunchEvidenceStatement{LaunchEvidenceVersion,LaunchApprovalRole,terms,i.ApprovalRef,6})
	require.NoError(t, ReviewSignedLaunchEvidence(i,10,auth,fund,approve))
	require.Error(t, ReviewSignedLaunchEvidence(i,5,auth,fund,approve))
	require.Error(t, ReviewSignedLaunchEvidence(i,21,auth,fund,approve))
	require.Error(t, ReviewSignedLaunchEvidence(i,10,auth,approve,fund))
	require.Error(t, ReviewSignedLaunchEvidence(i,10,LaunchEvidenceAuthorities{auth.FundingReviewer,auth.FundingReviewer},fund,approve))
	require.Error(t, ReviewSignedLaunchEvidence(i,10,LaunchEvidenceAuthorities{owner,auth.ApprovalReviewer},fund,approve))
	require.Error(t, ReviewSignedLaunchEvidence(i,10,LaunchEvidenceAuthorities{auth.ApprovalReviewer,auth.FundingReviewer},fund,approve))
	for _, edit := range []func(*policy.LaunchIntent){
		func(x *policy.LaunchIntent){x.Terms.Cap="1001"},
		func(x *policy.LaunchIntent){x.Terms.Origin.Project="nova"},
		func(x *policy.LaunchIntent){x.Terms.Origin.GenesisHash=strings.Repeat("e",64)},
		func(x *policy.LaunchIntent){x.Terms.Operation=strings.Repeat("e",64)},
		func(x *policy.LaunchIntent){x.FundingRef=strings.Repeat("e",64)},
		func(x *policy.LaunchIntent){x.ApprovalRef=x.FundingRef},
	}{
		bad:=i;edit(&bad)
		require.Error(t,ReviewSignedLaunchEvidence(bad,10,auth,fund,approve))
	}
	bad:=fund
	bad.Signature=append([]byte(nil),fund.Signature...)
	bad.Signature[0]^=1
	require.Error(t,ReviewSignedLaunchEvidence(i,10,auth,bad,approve))
	bad=fund;bad.PublicKey=a.PubKey().Bytes()
	require.Error(t,ReviewSignedLaunchEvidence(i,10,auth,bad,approve))
	bad=fund;bad.Statement.ObservedHeight=7
	require.Error(t,ReviewSignedLaunchEvidence(i,10,auth,bad,approve))
	old:=fund.Statement;old.ObservedHeight=1
	require.Error(t,ReviewSignedLaunchEvidence(i,10,auth,sign(f,old),approve))
	// A repeated read is deliberately not consumption of an authorization.
	require.NoError(t, ReviewSignedLaunchEvidence(i,10,auth,fund,approve))
}
