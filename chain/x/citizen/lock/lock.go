// Package lock replays synthetic whole-INPI allocations. No bank or SDK writes.
package lock

import (
	"fmt"
	"regexp"
)

const (
	Minimum uint64 = 1000
	Year    int64  = 365 * 86400
)

var account = regexp.MustCompile("^[0-9a-f]{40}$")

type Purpose string

const (
	Citizen   Purpose = "citizen"
	Validator Purpose = "validator"
)

type Event struct {
	At      int64
	Purpose Purpose
	Amount  uint64
	Release bool
}

// History is one account's complete ordered fixture with a fixed starting budget.
// Equal timestamps retain slice order, including momentary interruptions.
type History struct {
	Owner  string
	Budget uint64
	Events []Event
}

type Balance struct {
	Free, Citizen, Validator uint64
	Since                    int64
	Eligible                 bool
}

// Replay treats releases as immediately free only in this allocation study.
// Actual unbonding, slashing and bank denomination rules remain undecided.
func Replay(h History, now int64) (Balance, error) {
	if now <= 0 || !account.MatchString(h.Owner) {
		return Balance{}, fmt.Errorf("invalid owner or time")
	}
	state := Balance{Free: h.Budget}
	var previous int64
	for i, event := range h.Events {
		if event.At <= 0 || event.At < previous || event.At > now || event.Amount == 0 {
			return Balance{}, fmt.Errorf("invalid event %d", i)
		}
		previous = event.At
		var held *uint64
		switch event.Purpose {
		case Citizen:
			held = &state.Citizen
		case Validator:
			held = &state.Validator
		default:
			return Balance{}, fmt.Errorf("unknown purpose at event %d", i)
		}
		// Moving units between partitions preserves Budget, even at MaxUint64.
		if event.Release {
			if event.Amount > *held {
				return Balance{}, fmt.Errorf("release exceeds allocation at event %d", i)
			}
			*held -= event.Amount
			state.Free += event.Amount
		} else {
			if event.Amount > state.Free {
				return Balance{}, fmt.Errorf("insufficient free units at event %d", i)
			}
			state.Free -= event.Amount
			*held += event.Amount
		}
		if state.Citizen < Minimum {
			state.Since = 0
		} else if state.Since == 0 {
			state.Since = event.At
		}
	}
	state.Eligible = state.Since > 0 && now-state.Since >= Year
	return state, nil
}
