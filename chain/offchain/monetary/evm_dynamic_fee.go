package monetary

import (
	"fmt"
	"math/big"
)

// EVMDynamicFeeQuote models EIP-1559 price caps using an independently
// supplied base price. The test profile routes the full charge to the
// native collector; it does not prescribe Ethereum base-fee burn policy.
type EVMDynamicFeeQuote struct {
	Maximum, Charged, Unused, EffectivePrice, BasePortion, TipPortion string
}

func ReviewEVMDynamicFee(limit, used uint64, cap, tip, base string) (EVMDynamicFeeQuote, error) {
	if limit == 0 || used == 0 || used > limit {
		return EVMDynamicFeeQuote{}, fmt.Errorf("invalid gas use")
	}
	c, e := evmNativeInt(cap)
	if e != nil {
		return EVMDynamicFeeQuote{}, e
	}
	t, e := evmNativeInt(tip)
	if e != nil {
		return EVMDynamicFeeQuote{}, e
	}
	b, e := evmNativeInt(base)
	if e != nil {
		return EVMDynamicFeeQuote{}, e
	}
	if c.Sign() == 0 || t.Cmp(c) > 0 || b.Cmp(c) > 0 {
		return EVMDynamicFeeQuote{}, fmt.Errorf("invalid dynamic fee caps")
	}
	effectiveTip := new(big.Int).Sub(c, b)
	if effectiveTip.Cmp(t) > 0 {
		effectiveTip.Set(t)
	}
	price := new(big.Int).Add(b, effectiveTip)
	if price.Sign() == 0 {
		return EVMDynamicFeeQuote{}, fmt.Errorf("zero effective fee outside rehearsal")
	}
	max := new(big.Int).Mul(c, new(big.Int).SetUint64(limit))
	if max.BitLen() > 256 {
		return EVMDynamicFeeQuote{}, fmt.Errorf("gas fee overflow")
	}
	gas := new(big.Int).SetUint64(used)
	charge := new(big.Int).Mul(price, gas)
	return EVMDynamicFeeQuote{max.String(), charge.String(), new(big.Int).Sub(max, charge).String(), price.String(), new(big.Int).Mul(b, gas).String(), new(big.Int).Mul(effectiveTip, gas).String()}, nil
}
