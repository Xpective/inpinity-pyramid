// Package study models a fixed reward budget with exact fractions.
// It never changes consensus power, staking balances or reward distribution.
package study

import (
	"fmt"
	"math/big"
)

// Scenario uses whole INPI. Others excludes this validator and its delegators.
type Scenario struct {
	Self, Delegated, Others, Pool uint64
	CommissionBPS                 uint64
}

// Fractions are exact rational strings. StakeShare is not observed BFT power.
type Result struct {
	StakeShare, SelfRatio, Gross, SelfReward, Commission, DelegatorNet, OperatorNet string
	AtLeastThird                                                                  bool
}

func Evaluate(s Scenario) (Result, error) {
	if s.Self == 0 || s.CommissionBPS > 10000 {
		return Result{}, fmt.Errorf("invalid self stake or commission")
	}
	units := func(n uint64) *big.Rat { return new(big.Rat).SetUint64(n) }
	own := units(s.Self)
	group := new(big.Rat).Add(own, units(s.Delegated))
	total := new(big.Rat).Add(group, units(s.Others))
	share := new(big.Rat).Quo(group, total)
	ratio := new(big.Rat).Quo(own, group)
	gross := new(big.Rat).Mul(units(s.Pool), share)
	self := new(big.Rat).Mul(gross, ratio)
	delegated := new(big.Rat).Sub(gross, self)
	commission := new(big.Rat).Mul(delegated, big.NewRat(int64(s.CommissionBPS), 10000))
	return Result{
		StakeShare:   share.RatString(),
		SelfRatio:    ratio.RatString(),
		Gross:        gross.RatString(),
		SelfReward:   self.RatString(),
		Commission:   commission.RatString(),
		DelegatorNet: new(big.Rat).Sub(delegated, commission).RatString(),
		OperatorNet:  new(big.Rat).Add(self, commission).RatString(),
		AtLeastThird: share.Cmp(big.NewRat(1, 3)) >= 0,
	}, nil
}
