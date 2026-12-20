// Package registry joins the draft creator and tokenfactory policies in memory.
// It consumes trusted test fixtures, never authenticates users or writes chain state.
package registry

import (
	"fmt"
	"maps"
	"slices"

	creator "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
	factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

const Version = 2

// Claim is an upstream observation, not a way to acquire a slot.
type Claim struct {
	Owner string
	At    int64
}

// Context is supplied by the test harness, separately from requests.
// Unavailable includes retired and externally occupied denominations.
type Context struct {
	Now          int64
	Claims       map[uint64]Claim
	Eligible     map[string]bool
	LastArchived map[string]int64
	Unavailable  map[string]bool
}

type Request struct {
	Caller   string
	Slot     uint64
	Name     string
	Cap      string
	Decimals uint8
}

// Project preserves the original creation charter, not current bank supply.
type Project struct {
	Slot     uint64
	OpenedAt int64
	Status   string
	Charter  factory.Record
}

type Snapshot struct {
	Version  int
	Projects []Project
	ByOwner  map[string]string
	ByDenom  map[string]uint64
}

func claimFor(ctx Context, owner string, slot uint64) (Claim, error) {
	claim, ok := ctx.Claims[slot]
	if !ok || slot == 0 || slot > 1_000_000 || claim.Owner != owner ||
		claim.At <= 0 || claim.At > ctx.Now {
		return Claim{}, fmt.Errorf("invalid claim reference for slot %d", slot)
	}
	return claim, nil
}

func rebuild(ctx Context, projects []Project) (Snapshot, error) {
	if ctx.Now <= 0 || ctx.Claims == nil || ctx.Unavailable == nil || ctx.LastArchived == nil {
		return Snapshot{}, fmt.Errorf("missing registry context")
	}
	next := Snapshot{Version, slices.Clone(projects), make(map[string]string), make(map[string]uint64)}
	for i, p := range projects {
		switch p.Status {
		case "pending", "active", "paused", "disputed":
		default:
			return Snapshot{}, fmt.Errorf("unknown reservation state at %d", i)
		}
		c := p.Charter
		claim, err := claimFor(ctx, c.Creator, p.Slot)
		if err != nil {
			return Snapshot{}, err
		}
		// Current eligibility can change after creation. Audit historical
		// timing and ownership without granting present-day permissions.
		last := ctx.LastArchived[c.Creator]
		if last < 0 || p.OpenedAt > ctx.Now || p.OpenedAt < claim.At ||
			p.OpenedAt-max(claim.At, last) < creator.Wait {
			return Snapshot{}, fmt.Errorf("invalid opening time at %d", i)
		}
		view := factory.CreatorView{ClaimOwner: claim.Owner, ActiveDenom: next.ByOwner[c.Creator],
			DenomExists: ctx.Unavailable[c.Denom] || next.ByDenom[c.Denom] != 0}
		want, err := factory.Create(c.Creator, c.Subdenom, c.Cap, c.Decimals, view)
		if err != nil || want != c {
			return Snapshot{}, fmt.Errorf("invalid or duplicate creation charter at %d", i)
		}
		next.ByOwner[c.Creator] = c.Denom
		next.ByDenom[c.Denom] = p.Slot
	}
	return next, nil
}

// Migrate accepts only the unindexed synthetic v1 representation.
func Migrate(ctx Context, old Snapshot) (Snapshot, error) {
	if old.Version != 1 || old.ByOwner != nil || old.ByDenom != nil {
		return Snapshot{}, fmt.Errorf("expected unindexed v1 snapshot")
	}
	return rebuild(ctx, old.Projects)
}

func Check(ctx Context, s Snapshot) error {
	if s.Version != Version || s.ByOwner == nil || s.ByDenom == nil {
		return fmt.Errorf("expected indexed v2 snapshot")
	}
	want, err := rebuild(ctx, s.Projects)
	if err != nil {
		return err
	}
	if !maps.Equal(s.ByOwner, want.ByOwner) || !maps.Equal(s.ByDenom, want.ByDenom) {
		return fmt.Errorf("registry index mismatch")
	}
	return nil
}

// OpenBatch returns the original snapshot on any failure. A successful result
// owns its slices and indexes and does not change the supplied observations.
func OpenBatch(ctx Context, s Snapshot, requests []Request) (Snapshot, error) {
	if err := Check(ctx, s); err != nil {
		return s, err
	}
	if len(requests) == 0 || ctx.Eligible == nil {
		return s, fmt.Errorf("missing requests or lifecycle observations")
	}
	next := Snapshot{Version, slices.Clone(s.Projects), maps.Clone(s.ByOwner), maps.Clone(s.ByDenom)}
	for i, req := range requests {
		claim, err := claimFor(ctx, req.Caller, req.Slot)
		if err != nil {
			return s, fmt.Errorf("request %d: %w", i, err)
		}
		active := next.ByOwner[req.Caller]
		last := ctx.LastArchived[req.Caller]
		if last < 0 || last > ctx.Now {
			return s, fmt.Errorf("request %d: invalid archive time", i)
		}
		// A newer claim already imposes the later waiting deadline.
		if last < claim.At {
			last = 0
		}
		err = creator.CanOpen(creator.CreationView{
			Now: ctx.Now, ClaimAt: claim.At, LastArchivedAt: last,
			CitizenEligible: ctx.Eligible[req.Caller], HasReservedProject: active != "",
		})
		if err != nil {
			return s, fmt.Errorf("request %d: %w", i, err)
		}
		denom, err := factory.Denom(req.Caller, req.Name)
		if err != nil {
			return s, fmt.Errorf("request %d: %w", i, err)
		}
		record, err := factory.Create(req.Caller, req.Name, req.Cap, req.Decimals, factory.CreatorView{
			ClaimOwner: claim.Owner, ActiveDenom: active,
			DenomExists: ctx.Unavailable[denom] || next.ByDenom[denom] != 0,
		})
		if err != nil {
			return s, fmt.Errorf("request %d: %w", i, err)
		}
		next.Projects = append(next.Projects, Project{req.Slot, ctx.Now, "pending", record})
		next.ByOwner[req.Caller] = denom
		next.ByDenom[denom] = req.Slot
	}
	if err := Check(ctx, next); err != nil {
		return s, err
	}
	return next, nil
}
