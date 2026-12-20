package study

import (
	"fmt"
	"math/big"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// Candidate checks a hypothetical registration threshold, not SDK admission.
func Candidate(history lock.History, now int64, minimum uint64) (uint64, error) {
	balance, err := lock.Replay(history, now)
	if err != nil || minimum == 0 || balance.Validator < minimum {
		return 0, fmt.Errorf("invalid history or insufficient validator allocation")
	}
	return balance.Validator, nil
}

// Rules are explicit scenario inputs. Durations use seconds and rates use
// basis points over the whole term. Reserve is dedicated to this one position.
type Rules struct {
	Unbond, Cooldown int64
	BonusBPS         map[int]uint64
}

type Action struct {
	At        int64
	Kind      string
	Validator string
	Reduction uint64
}

type Position struct {
	Validator                     string
	Status                        string
	Principal, Lost, Paid, Bonus  uint64
	Reserve                       uint64
	Matures, CanMove, WithdrawAt int64
}

const maxTime = int64(1<<63 - 1)

// ProjectPosition replays one entire synthetic delegation. A reduction is
// an externally supplied loss scenario, never inferred from RPC observations.
func ProjectPosition(amount, reserve uint64, years int, rules Rules, events []Action) (Position, error) {
	rate, ok := rules.BonusBPS[years]
	if !ok || (years != 1 && years != 3 && years != 5 && years != 7) ||
		rate > 10000 || amount == 0 || rules.Unbond <= 0 || rules.Cooldown <= 0 || len(events) == 0 {
		return Position{}, fmt.Errorf("invalid term or rules")
	}
	term := int64(years) * lock.Year
	p := Position{Principal: amount, Reserve: reserve}
	var last int64
	for i, e := range events {
		if e.At <= 0 || e.At < last || p.Status == "paid" ||
			(e.Kind != "reduce" && e.Reduction != 0) ||
			(e.Kind != "delegate" && e.Kind != "move" && e.Validator != "") {
			return Position{}, fmt.Errorf("invalid event %d", i)
		}
		last = e.At
		switch e.Kind {
		case "delegate":
			if i != 0 || e.Validator == "" || e.At > maxTime-term {
				return Position{}, fmt.Errorf("invalid delegation")
			}
			p.Status, p.Validator, p.Matures = "active", e.Validator, e.At+term
		case "move":
			if p.Status != "active" || e.Validator == "" || e.Validator == p.Validator ||
				e.At < p.CanMove || e.At > maxTime-rules.Cooldown {
				return Position{}, fmt.Errorf("invalid redelegation")
			}
			p.Validator, p.CanMove = e.Validator, e.At+rules.Cooldown
		case "reduce":
			if p.Status == "" || e.Reduction == 0 || e.Reduction > p.Principal ||
				(p.Status == "unbonding" && e.At >= p.WithdrawAt) {
				return Position{}, fmt.Errorf("invalid reduction")
			}
			p.Principal -= e.Reduction
			p.Lost += e.Reduction
		case "unbond":
			if p.Status != "active" || e.At < p.Matures || e.At < p.CanMove || e.At > maxTime-rules.Unbond {
				return Position{}, fmt.Errorf("invalid unbond")
			}
			p.Status, p.WithdrawAt = "unbonding", e.At+rules.Unbond
		case "withdraw":
			if p.Status != "unbonding" || e.At < p.WithdrawAt {
				return Position{}, fmt.Errorf("invalid withdrawal")
			}
			b := new(big.Int).Mul(new(big.Int).SetUint64(p.Principal), new(big.Int).SetUint64(rate))
			p.Bonus = min(reserve, b.Quo(b, big.NewInt(10000)).Uint64())
			p.Reserve -= p.Bonus
			p.Status, p.Paid, p.Principal = "paid", p.Principal, 0
		default:
			return Position{}, fmt.Errorf("unknown event %d", i)
		}
	}
	return p, nil
}
