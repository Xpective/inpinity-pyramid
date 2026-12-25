package monetary

import "testing"

func TestEVMDynamicFeeCaps(t *testing.T) {
	for _, row := range []struct {
		cap, tip, base string
		want           EVMDynamicFeeQuote
	}{
		{"10", "3", "4", EVMDynamicFeeQuote{"1000", "147", "853", "7", "84", "63"}},
		{"5", "3", "4", EVMDynamicFeeQuote{"500", "105", "395", "5", "84", "21"}},
		{"5", "0", "4", EVMDynamicFeeQuote{"500", "84", "416", "4", "84", "0"}},
	} {
		q, e := ReviewEVMDynamicFee(100, 21, row.cap, row.tip, row.base)
		if e != nil || q != row.want {
			t.Fatal(q, e)
		}
	}
	for _, row := range []struct {
		limit, used    uint64
		cap, tip, base string
	}{
		{0, 0, "5", "1", "1"}, {100, 101, "5", "1", "1"}, {100, 0, "5", "1", "1"},
		{100, 1, "5", "6", "1"}, {100, 1, "5", "1", "6"}, {100, 1, "05", "1", "1"},
		{100, 1, "5", "0", "0"}, {2, 1, "115792089237316195423570985008687907853269984665640564039457584007913129639935", "1", "1"},
	} {
		if _, e := ReviewEVMDynamicFee(row.limit, row.used, row.cap, row.tip, row.base); e == nil {
			t.Fatal("invalid quote", row)
		}
	}
}
