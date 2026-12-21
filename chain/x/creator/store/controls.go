package store

import (
	"fmt"
	"regexp"
)

// Fixture seconds. The original slot, lock and charter never change hands.
const (
	RotationDelay  = 24 * 60 * 60
	RotationExpiry = 7 * RotationDelay
)

func (v *ProjectView) rotate(e ProjectEvent) error {
	a := e.Action
	if v.Project.Status == "disputed" {
		return fmt.Errorf("project frozen")
	}
	switch a.Kind {
	case "nominate":
		if e.Actor != v.Controller || v.Nominee != "" || !account.MatchString(a.Member) ||
			a.Member == e.Actor || v.Objections[a.Member].Status == "open" || v.Roles[a.Member] != "" {
			return fmt.Errorf("invalid nomination")
		}
		v.Nominee, v.ProposedAt = a.Member, e.At
		return nil
	case "cancel":
		if e.Actor != v.Controller || v.Nominee == "" {
			return fmt.Errorf("invalid cancellation")
		}
	case "accept":
		elapsed := e.At - v.ProposedAt
		if e.Actor != v.Nominee || elapsed < RotationDelay || elapsed >= RotationExpiry {
			return fmt.Errorf("invalid rotation acceptance")
		}
		v.Controller = e.Actor
		clear(v.Roles)
	default:
		return fmt.Errorf("unknown rotation")
	}
	v.Nominee, v.ProposedAt = "", 0
	return nil
}

type Objection struct {
	Slot       uint64
	Evidence   string
	OpenedAt   int64
	Status     string
	UpdatedAt  int64
	ReviewedBy string
}

var evidenceDigest = regexp.MustCompile("^[0-9a-f]{64}$")

func (v *ProjectView) freeze() {
	v.Project.Status = "disputed"
	v.Nominee, v.ProposedAt = "", 0
}

// Objections reference the bound slot. Only a separate reviewer may freeze it.
func (v *ProjectView) challenge(e ProjectEvent) error {
	a := e.Action
	if v.Project.Status != "active" && v.Project.Status != "paused" {
		return fmt.Errorf("project not open to review")
	}
	who := e.Actor
	if a.Kind == "escalate" {
		who = a.Member
	}
	o, exists := v.Objections[who]
	switch a.Kind {
	case "object":
		if exists || len(v.Objections) >= 64 || !evidenceDigest.MatchString(a.Evidence) ||
			who == v.Controller || who == v.Nominee || who == v.Project.Charter.Creator || v.Roles[who] != "" {
			return fmt.Errorf("invalid objection")
		}
		o = Objection{Slot: v.Project.Slot, Evidence: a.Evidence, OpenedAt: e.At, Status: "open"}
	case "withdraw":
		if o.Status != "open" {
			return fmt.Errorf("no open objection")
		}
		o.Status = "withdrawn"
	case "escalate":
		if o.Status != "open" || who == e.Actor || v.Roles[e.Actor] != "reviewer" ||
			e.Actor == v.Project.Charter.Creator {
			return fmt.Errorf("invalid reviewer or case")
		}
		o.Status, o.ReviewedBy = "escalated", e.Actor
		v.freeze()
	default:
		return fmt.Errorf("unknown challenge")
	}
	o.UpdatedAt = e.At
	v.Objections[who] = o
	return nil
}
