// Read-only joint DEC-002/007/008 candidate. Not wired to SDK consensus.
package monetary

import (
	"fmt"
	"math/big"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

const ProtocolCandidateVersion = "inpinity.protocol.candidate.v1"

// ProtocolPoint describes hypothetical committed heights, not proofs.
// A global geometric reference is not ownership, a verified digit or a claim.
type ProtocolPoint struct {
	Status string
	Ordinal, Row, Position, Epoch uint64
	Scheduled, Issued *big.Int
}

// ProtocolAt compares a first-committed-block start against a one-block delay.
// The caller supplies the normalized positive initial height and the explicit
// candidate start. Heights are signed int64, as in the SDK. No defaults,
// clock, transaction count, RPC, mutable cursor, or live state are involved.
// Issued is a hypothetical gross-cap-limited delta, not a balance.
func ProtocolAt(height, initialHeight, startHeight int64, genesis *big.Int) (ProtocolPoint, error) {
	if height < 1 || initialHeight < 1 || startHeight < initialHeight ||
		startHeight-initialHeight > 1 || genesis == nil ||
		genesis.Sign() < 0 || genesis.Cmp(capUnits) > 0 {
		return ProtocolPoint{}, fmt.Errorf("invalid protocol candidate inputs")
	}
	out := ProtocolPoint{Scheduled: new(big.Int), Issued: new(big.Int)}
	if height < initialHeight {
		out.Status = "before_chain"
		return out, nil
	}
	if height < startHeight {
		out.Status = "before_start"
		return out, nil
	}
	out.Ordinal = uint64(height-startHeight)+1
	out.Row, out.Position = geometry.FromGlobalIndex(out.Ordinal-1)
	out.Status = "extension_unverified"
	if out.Ordinal <= 1000000 {
		out.Status = "genesis_reference"
	}
	out.Epoch = Epoch(out.Ordinal)
	out.Scheduled = Reward(out.Ordinal)
	previous := Project(out.Ordinal-1, genesis)
	remaining := new(big.Int).Sub(capUnits, previous.Gross)
	out.Issued.Set(out.Scheduled)
	if out.Issued.Cmp(remaining) > 0 {
		out.Issued.Set(remaining)
	}
	return out, nil
}

const MaxProtocolWindow = 4096

// ProtocolWindowReview is a bounded, read-only projection of an inclusive
// height range. It is not a committed-block proof, payout, or replay journal.
type ProtocolWindowReview struct {
 Blocks, GenesisReferences, ExtensionReferences, RewardBlocks uint64
 GrossBefore, GrossAfter, Issued *big.Int
}

// ProtocolWindow uses exactly one candidate point per height, without any
// transaction, sub-batch, or caller-provided reward count as an input.
func ProtocolWindow(first, last, initialHeight, startHeight int64, genesis *big.Int) (ProtocolWindowReview, error) {
 if first < 1 || last < first || first < initialHeight || last-first >= MaxProtocolWindow {
  return ProtocolWindowReview{}, fmt.Errorf("invalid protocol window")
 }
 begin, err := ProtocolAt(first, initialHeight, startHeight, genesis)
 if err != nil { return ProtocolWindowReview{}, err }
 beforeOrdinal := begin.Ordinal
 if beforeOrdinal > 0 { beforeOrdinal-- }
 out := ProtocolWindowReview{GrossBefore: Project(beforeOrdinal, genesis).Gross, Issued: new(big.Int)}
 for h := first; ; h++ {
  p, err := ProtocolAt(h, initialHeight, startHeight, genesis)
  if err != nil { return ProtocolWindowReview{}, err }
  out.Blocks++
  switch p.Status {
  case "genesis_reference": out.GenesisReferences++
  case "extension_unverified": out.ExtensionReferences++
  }
  if p.Issued.Sign() > 0 { out.RewardBlocks++ }
  out.Issued.Add(out.Issued, p.Issued)
  if h == last {
   out.GrossAfter = Project(p.Ordinal, genesis).Gross
   break // avoid signed height overflow at MaxInt64
  }
 }
 if new(big.Int).Sub(out.GrossAfter, out.GrossBefore).Cmp(out.Issued) != 0 {
  return ProtocolWindowReview{}, fmt.Errorf("protocol window gross delta mismatch")
 }
 return out, nil
}
