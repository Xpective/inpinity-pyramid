package replay

import "errors"

// CompactBlockPolicy is a conservative admission estimate, not a proven
// worst-case gas bound. The host must enforce a real shared block gas meter.
// SafetyReserve is protected for non-economic work, BatchOverhead is charged
// once per batch, and PerRecord is the externally selected review allowance.
type CompactBlockPolicy struct {
	SafetyReserve, BatchOverhead, PerRecord uint64
}

// PlanCompactBlockBatch never subtracts below zero or multiplies before
// proving the result fits the remaining allowance. It does not reserve gas
// itself; the caller must use the current meter and a single atomic cache.
func PlanCompactBlockBatch(limit, consumed uint64, p CompactBlockPolicy, requested int) (int, uint64, error) {
	if limit == 0 || consumed > limit || p.PerRecord == 0 || p.SafetyReserve >= limit || p.BatchOverhead >= limit || requested < 1 || requested > CompactBatchRecordLimit {
		return 0, 0, errors.New("invalid block capacity input")
	}
	remaining := limit - consumed
	if remaining <= p.SafetyReserve || remaining-p.SafetyReserve <= p.BatchOverhead {
		return 0, 0, nil
	}
	available := remaining - p.SafetyReserve - p.BatchOverhead
	n := uint64(requested)
	if slots := available / p.PerRecord; slots < n {
		n = slots
	}
	if n == 0 {
		return 0, 0, nil
	}
	return int(n), p.BatchOverhead + n*p.PerRecord, nil
}
