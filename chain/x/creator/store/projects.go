package store

import (
	"encoding/hex"
	"fmt"
 "maps"
	"regexp"
	"slices"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
)

var (
	handle  = regexp.MustCompile("^[a-z][a-z0-9]{2,23}$")
	account = regexp.MustCompile("^[0-9a-f]{40}$")
)

// ProjectAction uses separate namespaces. Only bind takes a creator name.
type ProjectAction struct {
	Kind, Project, Creator, Member, Role string
	Denom string `json:",omitempty"` // explicit charter selection on bind; legacy events omit it
	Evidence string `json:",omitempty"`
	Publication *Publication `json:",omitempty"`
}

// ProjectEvent records the original pending charter once, at binding.
type ProjectEvent struct {
	At     int64
	Actor  string
	Action ProjectAction
	Bound  *registry.Project
}

type ProjectView struct {
	Creator    string
	Project    registry.Project
	Roles      map[string]string
	ArchivedAt int64
	Controller string
	Nominee    string
	ProposedAt int64
	Objections map[string]Objection
	Heads map[string]string
	Revisions map[string]Publication
}

type directory struct {
	names, owners, denoms map[string]string
	current               map[string]string
	projects              map[string]*ProjectView
	last                  map[string]int64
 lastSlots map[uint64]int64
 multi bool
}

func (d directory) apply(e ProjectEvent) error {
	a := e.Action
	if (a.Kind != "bind" && a.Denom != "") || (a.Kind != "publish" && a.Publication != nil) || (a.Kind != "object" && a.Evidence != "") || !account.MatchString(e.Actor) || !handle.MatchString(a.Project) || e.At <= 0 ||
		(a.Kind != "grant" && a.Role != "") || (a.Kind != "grant" && a.Kind != "revoke" && a.Kind != "nominate" && a.Kind != "escalate" && a.Member != "") {
		return fmt.Errorf("invalid project action")
	}
	v := d.projects[a.Project]
	if a.Kind == "bind" {
		p := e.Bound
		if v != nil || (!d.multi && d.current[e.Actor] != "") || p == nil || !handle.MatchString(a.Creator) || p.Charter.Creator != e.Actor ||
			p.Status != "pending" || p.OpenedAt > e.At || d.denoms[p.Charter.Denom] != "" || (a.Denom != "" && a.Denom != p.Charter.Denom) ||
			(d.names[a.Creator] != "" && d.names[a.Creator] != e.Actor) ||
			(d.owners[e.Actor] != "" && d.owners[e.Actor] != a.Creator) {
			return fmt.Errorf("invalid or occupied binding")
		}
		d.names[a.Creator], d.owners[e.Actor], d.denoms[p.Charter.Denom] = e.Actor, a.Creator, a.Project
		if !d.multi {d.current[e.Actor] = a.Project}
 if d.multi {for _,existing:=range d.projects{if existing.ArchivedAt==0 && existing.Project.Slot==p.Slot{return fmt.Errorf("slot already bound")}}}
		d.projects[a.Project] = &ProjectView{Creator: a.Creator, Project: *p, Controller: e.Actor,
			Objections: make(map[string]Objection), Roles: make(map[string]string)}
		return nil
	}
	if v == nil || e.Bound != nil || a.Creator != "" || v.ArchivedAt != 0 {
		return fmt.Errorf("invalid project reference")
	}
	p := &v.Project
	own := e.Actor == v.Controller
	switch a.Kind {
	case "publish":
		return v.publish(e)
	case "nominate", "cancel", "accept":
		return v.rotate(e)
	case "object", "withdraw", "escalate":
		return v.challenge(e)
	}
	switch {
	case a.Kind == "activate" && own && p.Status == "pending":
		p.Status = "active"
	case a.Kind == "pause" && (own || v.Roles[e.Actor] == "pauser") && p.Status == "active":
		p.Status = "paused"
	case a.Kind == "resume" && own && p.Status == "paused":
		p.Status = "active"
	case a.Kind == "dispute" && v.Roles[e.Actor] == "reviewer" && (p.Status == "active" || p.Status == "paused"):
		v.freeze()
	case a.Kind == "archive" && own && p.Status == "paused":
		p.Status, v.ArchivedAt = "archived", e.At
		clear(v.Roles)
		for who, o := range v.Objections {
			if o.Status == "open" {
				o.Status, o.UpdatedAt = "archived", e.At
				v.Objections[who] = o
			}
		}
		v.Nominee, v.ProposedAt = "", 0
		delete(d.current, p.Charter.Creator)
		d.last[p.Charter.Creator] = e.At
 d.lastSlots[p.Slot]=e.At
	case a.Kind == "grant" && own && p.Status != "disputed" && account.MatchString(a.Member) &&
		a.Member != e.Actor && a.Member != v.Nominee && v.Objections[a.Member].Status != "open" && v.Roles[a.Member] == "" && len(v.Roles) < 16 &&
		(a.Role == "pauser" || a.Role == "reviewer"):
		v.Roles[a.Member] = a.Role
	case a.Kind == "revoke" && own && v.Roles[a.Member] != "":
		delete(v.Roles, a.Member)
	default:
		return fmt.Errorf("forbidden action or state transition")
	}
	return nil
}

// Replay permissions in order and reconcile both live and retired charters.
func (g Genesis) directory() (directory, error) {
	d := directory{current: map[string]string{}, names: map[string]string{}, owners: map[string]string{}, denoms: map[string]string{},
		projects: map[string]*ProjectView{}, last: map[string]int64{},lastSlots:map[uint64]int64{},multi:g.Registry.Version==registry.MultiVersion}
	if len(g.Actions) == 0 {
 if len(g.Evidence.LastArchivedSlots)!=0{return d,fmt.Errorf("orphan slot archive index")}
		return d, nil
	}
	// Replay the claim history once for all original charters.
	var bindings registry.Snapshot
	for _, e := range g.Actions {
		if e.Bound != nil {
			bindings.Projects = append(bindings.Projects, *e.Bound)
		}
	}
	view, err := registry.HistoricalContext(g.Evidence, bindings)
	if err != nil {
		return d, err
	}
	view.LastArchived, view.Unavailable = d.last, map[string]bool{}
	var previous int64
	for i, e := range g.Actions {
		if e.At < previous || e.At > g.Evidence.Now {
			return d, fmt.Errorf("invalid event time at %d", i)
		}
		if e.Bound != nil {
			// Check the original charter against its claim, lock and preceding cooldown.
			old := registry.Snapshot{Version: 1, Projects: []registry.Project{*e.Bound}}
			bindingView:=view
 if d.multi{bindingView.LastArchived=map[string]int64{e.Bound.Charter.Creator:d.lastSlots[e.Bound.Slot]}}
 if _, err := registry.Migrate(bindingView, old); err != nil {
				return d, err
			}
		}
		if err := d.apply(e); err != nil {
			return d, fmt.Errorf("event %d: %w", i, err)
		}
		previous = e.At
	}
	live := make(map[string]registry.Project)
	for _, p := range g.Registry.Projects {
		live[p.Charter.Denom] = p
	}
	for _, v := range d.projects {
		c := v.Project.Charter
		if v.ArchivedAt != 0 {
			if !g.Evidence.Unavailable[c.Denom] || g.Evidence.LastArchived[c.Creator] != d.last[c.Creator] {
				return d, fmt.Errorf("archive evidence mismatch")
			}
		} else if live[c.Denom] != v.Project {
			return d, fmt.Errorf("project replay mismatch")
		}
	}
 if d.multi && !maps.Equal(g.Evidence.LastArchivedSlots,d.lastSlots){return d,fmt.Errorf("slot archive index mismatch")}
 if !d.multi && len(g.Evidence.LastArchivedSlots)!=0{return d,fmt.Errorf("unexpected slot archive index")}
	return d, nil
}

// Manage is an isolated SDK fixture. The harness supplies the authenticated actor.
func (s Store) Manage(ctx sdk.Context, actor sdk.AccAddress, actions ...ProjectAction) error {
	cache, publish := ctx.CacheContext()
	g, err := s.load(cache)
	if err != nil {
		return err
	}
	at, id := ctx.BlockTime().Unix(), hex.EncodeToString(actor)
	if at < g.Evidence.Now || len(actions) == 0 || len(actions) > 32 {
		return fmt.Errorf("invalid project batch")
	}
	d, err := g.directory()
	if err != nil {
		return err
	}
	g.Evidence.Now = at
	for _, a := range actions {
		e := ProjectEvent{At: at, Actor: id, Action: a}
		if a.Kind == "bind" {
 if d.multi && a.Denom=="" {return fmt.Errorf("multi bind requires explicit denomination")}
			for _, p := range g.Registry.Projects {
				if p.Charter.Creator == id && (a.Denom == "" || a.Denom == p.Charter.Denom) {
					if e.Bound != nil { return fmt.Errorf("ambiguous charter selection") }
					copyOfProject := p
					e.Bound = &copyOfProject
				}
			}
		}
		if err := d.apply(e); err != nil {
			return err
		}
		p := d.projects[a.Project].Project
		c := p.Charter
		i := slices.IndexFunc(g.Registry.Projects, func(q registry.Project) bool { return q.Charter.Denom == c.Denom })
		if i < 0 {
			return fmt.Errorf("missing reserved project")
		}
		if p.Status == "archived" {
			g.Registry.Projects = slices.Delete(g.Registry.Projects, i, i+1)
			delete(g.Registry.ByOwner, c.Creator)
			delete(g.Registry.ByDenom, c.Denom)
			g.Evidence.LastArchived[c.Creator], g.Evidence.Unavailable[c.Denom] = at, true
 if d.multi {if g.Evidence.LastArchivedSlots==nil{g.Evidence.LastArchivedSlots=map[uint64]int64{}};g.Evidence.LastArchivedSlots[p.Slot]=at}
		} else {
			g.Registry.Projects[i] = p
		}
		g.Actions = append(g.Actions, e)
	}
 if d.multi {view,e:=registry.HistoricalContext(g.Evidence,g.Registry);if e!=nil{return e};g.Registry,e=registry.RebuildMulti(view,g.Registry.Projects);if e!=nil{return e}}
	if err := s.save(cache, g); err != nil {
		return err
	}
	publish()
	return nil
}

// Project returns a detached view, including retired projects.
func (s Store) Project(ctx sdk.Context, name string) (ProjectView, error) {
	g, err := s.load(ctx)
	if err != nil {
		return ProjectView{}, err
	}
	d, err := g.directory()
	if err != nil {
		return ProjectView{}, err
	}
	if v := d.projects[name]; v != nil {
		return *v, nil
	}
	return ProjectView{}, fmt.Errorf("unknown project")
}

// TokenAuthorityReview binds an active registered charter to the current
// original claimant/controller. It is not a tokenfactory record, mint
// permission, or bank-supply statement. The future atomic SDK handler must
// independently authenticate the signer and enforce denom uniqueness and
// the actual tokenfactory state. Rotation does not transfer token rights.
type TokenAuthorityReview struct {
 ChainID, Root, Project, Owner, Denom, Cap string
 Slot uint64
 Decimals uint8
 Height int64
}

// reviewTokenAuthority checks the existing registry and claim history; it
// deliberately rejects rotated controllers until token-admin migration has
// its own approved protocol. No changes to the project or claim store.
func(s Store) reviewTokenAuthority(ctx sdk.Context, actor sdk.AccAddress, project,denom string)(TokenAuthorityReview,error){
 var empty TokenAuthorityReview
 if len(actor)!=20||ctx.ChainID()==""||ctx.BlockHeight()<=0||!handle.MatchString(project){
  return empty,fmt.Errorf("invalid token review context")
 }
 g,err:=s.load(ctx);if err!=nil{return empty,err}
 if ctx.BlockTime().Unix()<g.Evidence.Now{return empty,fmt.Errorf("stale token review context")}
 d,err:=g.directory();if err!=nil{return empty,err}
 v:=d.projects[project]
 id:=hex.EncodeToString(actor)
 if v==nil||v.Project.Status!="active"||v.ArchivedAt!=0||v.Nominee!=""||
  v.Controller!=id||v.Project.Charter.Creator!=id||v.Project.Charter.Denom!=denom||
  !registryOwns(g.Registry,id,denom)||g.Registry.ByDenom[denom]!=v.Project.Slot{
  return empty,fmt.Errorf("token charter not eligible")
 }
 claims,err:=g.validate();if err!=nil{return empty,err}
 if claim,ok:=claims[v.Project.Slot];!ok||claim.Owner!=id{return empty,fmt.Errorf("token claim mismatch")}
 return TokenAuthorityReview{ChainID:ctx.ChainID(),Root:AssetRoot,Project:project,Owner:id,
  Denom:denom,Cap:v.Project.Charter.Cap,Slot:v.Project.Slot,Decimals:v.Project.Charter.Decimals,
  Height:ctx.BlockHeight()},nil
}

// ReviewTokenAuthority is the funded read-only fixture bridge. Rechecks
// current escrow coverage, rather than treating historical claims as
// perpetual authorization. The actor is authenticated by the future host,
// not by this method. No Create/Mint/Send or store writes occur here.
func(k Keeper) ReviewTokenAuthority(ctx sdk.Context,deposits escrow.Keeper,actor sdk.AccAddress,project,denom string)(TokenAuthorityReview,error){
 var empty TokenAuthorityReview
 if _,err:=deposits.Eligible(ctx,actor);err!=nil{return empty,err}
 return k.Store.reviewTokenAuthority(ctx,actor,project,denom)
}

func registryOwns(s registry.Snapshot,owner,denom string)bool{
 if s.Version==registry.MultiVersion{return slices.Contains(s.ByOwnerSet[owner],denom)}
 return s.ByOwner[owner]==denom
}
