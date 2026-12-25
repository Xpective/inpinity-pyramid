package keeper

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// Inputs from the trusted header/checkpoint observer, separate from the
// untrusted proof collector. Time is the Unix time of the state block.
type PrincipalAnchor struct {
	Identity monetary.NativeCheckpointIdentity
	Unix int64
	Pin string
}

type PrincipalEvidence struct {
	Bank NativeBankEvidence
	Profile, History, Binding MonetaryStateValue
}

// VerifyPrincipalWindow replays an already registered owner's fixed
// principal. This bounded profile accepts at most one lifecycle change
// per height and no unrelated bank movements. It is not a light client,
// a proof of all other owners' claims or authorization to pay a refund.
func VerifyPrincipalWindow(owner sdk.AccAddress, anchors []PrincipalAnchor, frames []PrincipalEvidence) error {
	if len(owner) != 20 || bytes.Equal(owner, make([]byte, 20)) || len(anchors) < 2 ||
		len(anchors) > 16 || len(anchors) != len(frames) {
		return fmt.Errorf("principal window scope")
	}
	profile, history, binding, _, _, err := escrow.UniqueProofKeys(owner)
	if err != nil {
		return err
	}
	who := hex.EncodeToString(owner)
	claim := monetary.NativeCustodyClaim{ID: "citizen/"+who, Module: "citizen", Owner: who,
		Custody: hex.EncodeToString(escrow.NativeVault(owner)), Units: lock.NativeDepositUnits}
	var prev monetary.NativeCheckpointReview
	for i, frame := range frames {
		a := anchors[i]
		id := a.Identity
		if a.Unix <= 0 || len(frame.Bank.Accounts) > 4096 {
			return fmt.Errorf("principal frame scope")
		}
		if i > 0 {
			p := anchors[i-1]
			if id.ChainID != p.Identity.ChainID || id.GenesisHash != p.Identity.GenesisHash ||
				id.StateHeight < 2 || id.StateHeight-1 != p.Identity.StateHeight ||
				id.AppHash == p.Identity.AppHash || a.Unix < p.Unix {
				return fmt.Errorf("principal frame continuity")
			}
		}
		bank, err := VerifyNativeCustodyBank(id, frame.Bank)
		if err != nil {
			return fmt.Errorf("principal bank at %d: %w", id.StateHeight, err)
		}
		root, _ := hex.DecodeString(id.AppHash) // checked by VerifyNativeCustodyBank
		for _, row := range []struct {
			key []byte
			proof MonetaryStateValue
			max int
		}{{profile, frame.Profile, 128}, {history, frame.History, 8*lock.NativeHistoryLimit}, {binding, frame.Binding, 20}} {
			if err = monetaryMembership(root, escrow.NativeFixtureStore, row.key, row.proof, row.max); err != nil {
				return fmt.Errorf("principal membership at %d: %w", id.StateHeight, err)
			}
		}
		if string(frame.Profile.Value) != id.ChainID || !bytes.Equal(frame.Binding.Value, owner) {
			return fmt.Errorf("principal vault binding")
		}
		raw := frame.History.Value
		h, balance, err := lock.NativeHistory(who, raw, a.Unix)
		if err != nil || len(h.Events) == 0 {
			return fmt.Errorf("invalid registered principal history")
		}
		digest := sha256.Sum256(raw)
		state := monetary.NativePrecompileSnapshot{Bank: bank, ModuleStateHash: hex.EncodeToString(digest[:])}
		if balance.Citizen == lock.Minimum {
			state.Claims = []monetary.NativeCustodyClaim{claim}
		} else if balance.Citizen != 0 {
			return fmt.Errorf("unexpected principal amount")
		}
		point := monetary.NativeCheckpointReview{BankIdentity: id, ClaimsIdentity: id, State: state}
		if err = monetary.VerifyNativeCheckpoint(point, id, a.Pin); err != nil {
			return fmt.Errorf("principal checkpoint at %d: %w", id.StateHeight, err)
		}
		if i > 0 {
			old := frames[i-1].History.Value
			switch {
			case bytes.Equal(old, raw):
				err = monetary.ReviewEVMNativeConservation(prev.State.Bank, bank, nil)
			case len(raw) == len(old)+8 && bytes.HasPrefix(raw, old):
				event := h.Events[len(h.Events)-1]
				if event.At != a.Unix {
					return fmt.Errorf("principal event time")
				}
				direction := 1
				if event.Release {
					direction = -1
				}
				err = monetary.ReviewNativePrincipalStep(prev, point, anchors[i-1].Pin, a.Pin, claim, direction)
			default:
				return fmt.Errorf("non-append-only principal history")
			}
			if err != nil {
				return fmt.Errorf("principal transition at %d: %w", id.StateHeight, err)
			}
		}
		prev = point
	}
	return nil
}

// VerifyPrincipalCycleWindow derives the active opening provenance at
// each fully verified frame. Empty strings mean released principal.
// No ID is returned if any membership, checkpoint or transition fails.
// Upstream finality and the trusted anchor sequence are still required.
func VerifyPrincipalCycleWindow(owner sdk.AccAddress, anchors []PrincipalAnchor, frames []PrincipalEvidence) ([]string, error) {
	if err := VerifyPrincipalWindow(owner, anchors, frames); err != nil {
		return nil, err
	}
	out := make([]string, len(frames))
	who := hex.EncodeToString(owner)
	for i, frame := range frames {
		a := anchors[i]
		n := len(frame.History.Value)/8
		if n%2 == 0 {
			continue
		}
		pin, err := lock.NativeClaimCycleProvenance(a.Identity.ChainID, a.Identity.GenesisHash, who, frame.History.Value, a.Unix, n)
		if err != nil {
			return nil, err
		}
		out[i] = pin
	}
	return out, nil
}
