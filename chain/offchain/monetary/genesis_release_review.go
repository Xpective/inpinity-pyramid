package monetary

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

const GenesisReleaseSchema = "inpinity.genesis-matching-staging.review.v1"

// Only the matching reserve can be staged. No arbitrary wallet, exchange
// deposit, LP redemption, or restricted-reserve withdrawal is authorized.
// This detached review never moves funds or certifies a quote receipt.
type GenesisReleasePolicy struct {
	Schema, ChainID, GenesisHash, AllocationHash, LiquidityPolicyHash, RosterHash string
	MatchingAccount, RestrictedAccount, StagingAccount                            string
	Initial, Restricted, PerTx                                                    string
	StartOrdinal                                                                  uint64
}
type GenesisReleaseOrder struct {
	PolicyHash, QuoteReceiptHash, PoolEvidenceHash, Units string
	Nonce, ValidFrom, Deadline                            uint64
}
type GenesisReleaseState struct {
	PolicyHash, Staged     string
	NextNonce, LastOrdinal uint64
}
type GenesisReleaseBalances struct{ Matching, Restricted, Staging, Supply string }

func BuildGenesisReleasePolicy(m GenesisAllocationManifest, allocationPin string, base LiquidityPolicyManifest, roster LiquidityObservationRoster, staging, perTx string, start uint64) (GenesisReleasePolicy, error) {
	var empty GenesisReleasePolicy
	ap, e := GenesisAllocationPin(m)
	if e != nil || ap != allocationPin {
		return empty, fmt.Errorf("allocation pin mismatch")
	}
	bp, e := LiquidityPolicyManifestPin(base)
	if e != nil || base.Version != PlannedLiquidityPolicyVersion || bp != m.PolicyHash || base.Identity.ChainID != m.ChainID || base.Identity.GenesisHash != m.GenesisHash {
		return empty, fmt.Errorf("base policy mismatch")
	}
	rp, e := LiquidityRosterPin(roster)
	if e != nil {
		return empty, e
	}
	if !liquidityCustodyPattern.MatchString(staging) || staging == base.Identity.LPCustody || start == 0 {
		return empty, fmt.Errorf("invalid staging identity")
	}
	p := GenesisReleasePolicy{Schema: GenesisReleaseSchema, ChainID: m.ChainID, GenesisHash: m.GenesisHash, AllocationHash: ap, LiquidityPolicyHash: bp, RosterHash: rp, StagingAccount: staging, Restricted: "0", PerTx: perTx, StartOrdinal: start}
	for _, row := range m.Accounts {
		if row.Address == staging {
			return empty, fmt.Errorf("staging aliases Genesis account")
		}
		switch row.Role {
		case "matching":
			p.MatchingAccount, p.Initial = row.Address, row.Units
		case "restricted":
			p.RestrictedAccount, p.Restricted = row.Address, row.Units
		}
	}
	n, e := budgetInt(perTx)
	if e != nil || n.Sign() == 0 {
		return empty, fmt.Errorf("invalid staging limit")
	}
	initial, _ := budgetInt(p.Initial)
	if n.Cmp(initial) > 0 {
		return empty, fmt.Errorf("staging limit exceeds allocation")
	}
	return p, nil
}

func GenesisReleasePolicyPin(p GenesisReleasePolicy) (string, error) {
	// The caller must compare this policy to one independently rebuilt from
	// the pinned allocation, v2 policy and governance roster. Hashing alone
	// does not authenticate a policy or prove custody of its addresses.
	if p.Schema != GenesisReleaseSchema || !liquidityID.MatchString(p.ChainID) || !liquidityHash.MatchString(p.GenesisHash) || !liquidityHash.MatchString(p.AllocationHash) || !liquidityHash.MatchString(p.LiquidityPolicyHash) || !liquidityHash.MatchString(p.RosterHash) || p.StartOrdinal == 0 {
		return "", fmt.Errorf("invalid release policy")
	}
	if !liquidityCustodyPattern.MatchString(p.MatchingAccount) || !liquidityCustodyPattern.MatchString(p.StagingAccount) || p.MatchingAccount == p.StagingAccount {
		return "", fmt.Errorf("invalid release accounts")
	}
	i, e := budgetInt(p.Initial)
	if e != nil || i.Sign() == 0 {
		return "", fmt.Errorf("invalid initial reserve")
	}
	plan, e := PlannedGenesisFunding()
	if e != nil {
		return "", e
	}
	max, _ := budgetInt(plan.InitialMatchingCeiling)
	if i.Cmp(max) > 0 {
		return "", fmt.Errorf("initial reserve ceiling")
	}
	r, e := budgetInt(p.Restricted)
	if e != nil {
		return "", e
	}
	target, _ := budgetInt(plan.GenesisTotal)
	if budgetAdd(i, r).Cmp(target) > 0 {
		return "", fmt.Errorf("reserve total exceeds Genesis")
	}
	if r.Sign() == 0 {
		if p.RestrictedAccount != "" {
			return "", fmt.Errorf("unexpected restricted account")
		}
	} else if !liquidityCustodyPattern.MatchString(p.RestrictedAccount) || p.RestrictedAccount == p.StagingAccount || p.RestrictedAccount == p.MatchingAccount {
		return "", fmt.Errorf("restricted account alias")
	}
	t, e := budgetInt(p.PerTx)
	if e != nil || t.Sign() == 0 || t.Cmp(i) > 0 {
		return "", fmt.Errorf("invalid per transfer limit")
	}
	raw, e := liquidityBytes(GenesisReleaseSchema+"\x00", p)
	if e != nil {
		return "", e
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:]), nil
}

func NewGenesisReleaseState(p GenesisReleasePolicy, expectedPin string) (GenesisReleaseState, error) {
	pin, e := GenesisReleasePolicyPin(p)
	if e != nil || pin != expectedPin {
		return GenesisReleaseState{}, fmt.Errorf("release policy pin mismatch")
	}
	return GenesisReleaseState{PolicyHash: pin, Staged: "0", NextNonce: 1}, nil
}

func GenesisReleaseOrderBytes(o GenesisReleaseOrder) ([]byte, error) {
	n, e := budgetInt(o.Units)
	if e != nil || n.Sign() == 0 || !liquidityHash.MatchString(o.PolicyHash) || !liquidityHash.MatchString(o.QuoteReceiptHash) || !liquidityHash.MatchString(o.PoolEvidenceHash) || o.Nonce == 0 || o.Nonce == ^uint64(0) || o.ValidFrom == 0 || o.Deadline < o.ValidFrom || o.Deadline-o.ValidFrom > 100 {
		return nil, fmt.Errorf("invalid release order")
	}
	return liquidityBytes(GenesisReleaseSchema+"/order\x00", o)
}

// Reconcile a hypothetical transfer into a segregated staging account.
// Staging is intentionally nonspendable in this phase: its full balance
// must equal cumulative staged principal. Actual LP settlement, a receipt
// registry, enforced custody and atomic storage remain separate obligations.
// No quote receipt is authenticated by this function; the hashes bind the
// signers' intent only. Replaying a detached snapshot is not prevented.
func ReviewGenesisStaging(p GenesisReleasePolicy, expectedPin string, roster LiquidityObservationRoster, prior GenesisReleaseState, o GenesisReleaseOrder, sigs []LiquidityObservationSignature, ordinal uint64, before, after GenesisReleaseBalances) (GenesisReleaseState, error) {
	deny := func(reason string) (GenesisReleaseState, error) {
		return prior, fmt.Errorf("Genesis staging: %s", reason)
	}
	pin, e := GenesisReleasePolicyPin(p)
	if e != nil || pin != expectedPin || prior.PolicyHash != pin || o.PolicyHash != pin {
		return deny("policy mismatch")
	}
	rp, e := LiquidityRosterPin(roster)
	if e != nil || rp != p.RosterHash || len(sigs) < roster.Threshold || len(sigs) > len(roster.Keys) {
		return deny("governance roster")
	}
	raw, e := GenesisReleaseOrderBytes(o)
	if e != nil || o.Nonce != prior.NextNonce || ordinal < p.StartOrdinal || ordinal < o.ValidFrom || ordinal > o.Deadline || ordinal < prior.LastOrdinal {
		return deny("nonce or validity")
	}
	allowed := map[string]bool{}
	for _, k := range roster.Keys {
		allowed[k] = true
	}
	for _, s := range sigs {
		if !allowed[s.PublicKey] {
			return deny("unknown or duplicate signer")
		}
		delete(allowed, s.PublicKey)
		key, _ := hex.DecodeString(s.PublicKey)
		sig, e := hex.DecodeString(s.Signature)
		if e != nil || len(sig) != ed25519.SignatureSize || hex.EncodeToString(sig) != s.Signature || !ed25519.Verify(ed25519.PublicKey(key), raw, sig) {
			return deny("signature")
		}
	}
	staged, e := budgetInt(prior.Staged)
	if e != nil || prior.NextNonce == 0 || (prior.NextNonce == 1 && (staged.Sign() != 0 || prior.LastOrdinal != 0)) || (prior.NextNonce > 1 && (staged.Sign() == 0 || prior.LastOrdinal < p.StartOrdinal)) {
		return deny("invalid prior state")
	}
	initial, _ := budgetInt(p.Initial)
	limit, _ := budgetInt(p.PerTx)
	n, _ := budgetInt(o.Units)
	count := new(big.Int).SetUint64(prior.NextNonce - 1)
	if staged.Cmp(count) < 0 || staged.Cmp(new(big.Int).Mul(count, limit)) > 0 {
		return deny("prior nonce and amount mismatch")
	}
	if staged.Cmp(initial) > 0 || n.Cmp(limit) > 0 || n.Cmp(budgetSub(initial, staged)) > 0 {
		return deny("insufficient matching capacity")
	}
	next := budgetAdd(staged, n)
	for _, b := range []GenesisReleaseBalances{before, after} {
		sum := new(big.Int)
		for _, v := range []string{b.Matching, b.Restricted, b.Staging} {
			x, e := budgetInt(v)
			if e != nil {
				return deny("balance")
			}
			sum.Add(sum, x)
		}
		supply, e := budgetInt(b.Supply)
		if e != nil || sum.Cmp(supply) > 0 || supply.Cmp(capUnits) > 0 || b.Restricted != p.Restricted {
			return deny("reserve coverage")
		}
	}
	if before.Supply != after.Supply || before.Staging != staged.String() || before.Matching != budgetSub(initial, staged).String() || after.Staging != next.String() || after.Matching != budgetSub(initial, next).String() {
		return deny("bank delta mismatch")
	}
	return GenesisReleaseState{PolicyHash: pin, Staged: next.String(), NextNonce: prior.NextNonce + 1, LastOrdinal: ordinal}, nil
}
