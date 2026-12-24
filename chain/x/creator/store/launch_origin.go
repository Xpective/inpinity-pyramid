package store

import (
	"encoding/hex"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

// ReviewProjectOrigin reconstructs a read-only identity from the existing
// validated store. The host independently supplies the canonical network
// genesis hash and a trusted SDK context. No caller-supplied slot, time,
// height, or root is accepted. This fixture is not a consensus proof,
// signed message, launch admission, or grant of any economic rights.
func (s Store) ReviewProjectOrigin(ctx sdk.Context, owner sdk.AccAddress, name, kind, genesisHash string) (policy.LaunchOrigin, error) {
	var empty policy.LaunchOrigin
	if len(owner) != 20 || !handle.MatchString(name) || ctx.ChainID() == "" || ctx.BlockHeight() <= 0 {
		return empty, fmt.Errorf("invalid origin review context")
	}
	g, err := s.load(ctx)
	if err != nil { return empty, err }
	if ctx.BlockTime().Unix() < g.Evidence.Now { return empty, fmt.Errorf("stale origin review context") }
	id := hex.EncodeToString(owner)
	o := policy.LaunchOrigin{Kind: kind, ChainID: ctx.ChainID(), GenesisHash: genesisHash, Owner: id, Project: name}
	switch kind {
	case policy.OriginPublic:
		found := false
		for _, d := range g.Drafts {
			if d.Owner == id && d.Name == name {
				if d.ChainID != ctx.ChainID() || d.Height > ctx.BlockHeight() { return empty, fmt.Errorf("draft context mismatch") }
				o.At, o.Height, o.TxIndex, o.MsgIndex = d.CreatedAt, uint64(d.Height), d.TxIndex, d.MsgIndex
				found = true
				break
			}
		}
		if !found { return empty, fmt.Errorf("unknown public draft") }
	case policy.OriginPyramid:
		d, err := g.directory()
		if err != nil { return empty, err }
		v := d.projects[name]
		if v == nil || v.Project.Charter.Creator != id { return empty, fmt.Errorf("unknown original pyramid project") }
		// The original claim, not the current controller or archive
		// status, determines the provenance position. The existing
		// journal and registry were validated by load.
		found := false
		for _, tx := range g.Evidence.Transactions {
			if tx.Failed || tx.Owner != id { continue }
			for _, m := range tx.Messages {
				slot, err := m.ID()
				if err != nil || slot != v.Project.Slot { continue }
				if found || tx.Height > uint64(ctx.BlockHeight()) || tx.Time > v.Project.OpenedAt {
					return empty, fmt.Errorf("claim origin context mismatch")
				}
				o.At, o.Height, o.TxIndex, o.MsgIndex = tx.Time, tx.Height, tx.Index, m.Index
				o.PyramidRoot, o.Slot = AssetRoot, slot
				found = true
			}
		}
		if !found { return empty, fmt.Errorf("missing original claim") }
	default:
		return empty, fmt.Errorf("unknown origin kind")
	}
	if _, err := policy.LaunchOriginPin(o); err != nil { return empty, err }
	return o, nil
}
