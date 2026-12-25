package monetary

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// NativeInvariantClaimChange extends the existing diagnostic journal.
// Cycle identifies an opening occurrence, not the owning keeper's stable
// claim key. A Citizen can legitimately lock again after a refund.
// Within an independently anchored segment, stale settlements for a
// previous occurrence must not settle a new identical claim.
type NativeInvariantClaimChange struct {
	Kind  string
	Claim NativeCustodyClaim
	Units string
	Cycle string
}

// NativeClaimCycleID binds an occurrence to its checkpoint (sequence zero)
// or to the previous journal pin and positive funding sequence. The
// initial checkpoint seeds already-open claims; the identifier is scoped
// to the reviewed segment, not a proof of pre-segment creation history.
func NativeClaimCycleID(previous string, sequence uint64, claim NativeCustodyClaim) (string, error) {
	if !validCheckpointHash(previous) {
		return "", fmt.Errorf("claim cycle anchor")
	}
	if _, err := nativeCustodyClaimAmount(claim); err != nil {
		return "", err
	}
	raw, err := json.Marshal(struct {
		Previous string
		Sequence uint64
		Claim    NativeCustodyClaim
	}{previous, sequence, claim})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(append([]byte("inpinity.native-claim.cycle.v1\x00"), raw...))
	return hex.EncodeToString(sum[:]), nil
}

// Funding and settlement have one canonical transfer; reserve and expiry
// have none. This avoids counting entitlement changes as new money.
func validateNativeInvariantClaim(e NativeInvariantEntry) error {
	c := e.Claim
	if c == nil {
		return nil
	}
	if !validCheckpointHash(c.Cycle) {
		return fmt.Errorf("claim journal scope")
	}
	total, err := nativeCustodyClaimAmount(c.Claim)
	if err != nil {
		return err
	}
	units, err := evmNativeInt(c.Units)
	if err != nil || units.Sign() == 0 || units.Cmp(total) > 0 {
		return fmt.Errorf("claim journal amount")
	}
	// Rarity binds existing reserve coins, or releases an expired full
	// entitlement. These operations have no fabricated owner transfer.
	if c.Kind=="reserve"||c.Kind=="expire"{
		if c.Claim.Module!="rarity"||c.Units!=c.Claim.Units||len(e.Transfers)!=0||len(e.Observed)!=1{return fmt.Errorf("Rarity journal scope")}
		if _,ok:=e.Observed[c.Claim.Custody];!ok{return fmt.Errorf("Rarity journal observation")}
		if c.Kind=="reserve"{
			cycle,err:=NativeClaimCycleID(e.Previous,e.Sequence,c.Claim)
			if err!=nil||cycle!=c.Cycle{return fmt.Errorf("Rarity journal opening")}
		}
		return nil
	}
	if len(e.Transfers)!=1{return fmt.Errorf("claim journal transfer scope")}
	move := EVMNativeTransfer{From: c.Claim.Owner, To: c.Claim.Custody, Amount: c.Units}
	switch c.Kind {
	case "fund":
		cycle, err := NativeClaimCycleID(e.Previous, e.Sequence, c.Claim)
		if err != nil || c.Cycle != cycle || c.Units != c.Claim.Units {
			return fmt.Errorf("claim journal opening")
		}
	case "settle":
		move.From, move.To = move.To, move.From
	default:
		return fmt.Errorf("claim journal kind")
	}
	if e.Transfers[0] != move {
		return fmt.Errorf("claim journal transfer mismatch")
	}
	return nil
}

// Replay has already checked sequence, predecessor and entry pin.
// The index is private to replay; a rejected archive exposes no index.
func applyNativeInvariantEntry(x *NativeCustodyReviewIndex, cycles map[string]string, e NativeInvariantEntry) error {
	c := e.Claim
	if c == nil {
		return x.ApplyTransfers(e.Supply, e.Transfers, e.Observed)
	}
	switch c.Kind {
	case "fund":
		if _, exists := cycles[c.Claim.ID]; exists {
			return fmt.Errorf("claim occurrence already open")
		}
		if err := x.ApplyClaimFunding(e.Supply, c.Claim, e.Observed); err != nil {
			return err
		}
		cycles[c.Claim.ID] = c.Cycle
	case "reserve":
		if _,exists:=cycles[c.Claim.ID];exists{return fmt.Errorf("claim occurrence already open")}
		if err:=x.ApplyRarityReservation(e.Supply,c.Claim,e.Observed);err!=nil{return err}
		cycles[c.Claim.ID]=c.Cycle
	case "expire":
		if cycles[c.Claim.ID]!=c.Cycle{return fmt.Errorf("stale claim occurrence")}
		if err:=x.ApplyRarityExpiry(e.Supply,c.Claim,e.Observed);err!=nil{return err}
		delete(cycles,c.Claim.ID)
	case "settle":
		if cycles[c.Claim.ID] != c.Cycle {
			return fmt.Errorf("stale claim occurrence")
		}
		if err := x.ApplyClaimSettlement(e.Supply, c.Claim, c.Units, e.Observed); err != nil {
			return err
		}
		if _, exists := x.claims[c.Claim.ID]; !exists {
			delete(cycles, c.Claim.ID)
		}
	default:
		return fmt.Errorf("claim journal kind")
	}
	return nil
}
