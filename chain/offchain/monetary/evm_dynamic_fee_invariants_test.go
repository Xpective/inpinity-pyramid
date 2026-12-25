package monetary

import (
	"math/big"
	"strconv"
	"testing"
)

func TestEVMDynamicFeeAccountingIdentities(t *testing.T) {
	for cap := uint64(1); cap <= 16; cap++ {
		for base := uint64(0); base <= cap; base++ {
			for tip := uint64(0); tip <= cap; tip++ {
				if base == 0 && tip == 0 {
					continue
				}
				for _, used := range []uint64{1, 17, 100} {
					q, err := ReviewEVMDynamicFee(100, used, strconv.FormatUint(cap, 10), strconv.FormatUint(tip, 10), strconv.FormatUint(base, 10))
					if err != nil {
						t.Fatal(err)
					}
					effectiveTip := tip
					if effectiveTip > cap-base {
						effectiveTip = cap - base
					}
					price := base + effectiveTip
					want := EVMDynamicFeeQuote{
						strconv.FormatUint(100*cap, 10), strconv.FormatUint(used*price, 10),
						strconv.FormatUint(100*cap-used*price, 10), strconv.FormatUint(price, 10),
						strconv.FormatUint(used*base, 10), strconv.FormatUint(used*effectiveTip, 10),
					}
					if q != want {
						t.Fatalf("cap=%d base=%d tip=%d gas=%d: got %+v want %+v", cap, base, tip, used, q, want)
					}
				}
			}
		}
	}
	// Largest allowed quote: exact uint256 maximum, no truncation.
	max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)).String()
	q, err := ReviewEVMDynamicFee(1, 1, max, max, "0")
	if err != nil || q != (EVMDynamicFeeQuote{max, max, "0", max, "0", max}) {
		t.Fatal(q, err)
	}
}
