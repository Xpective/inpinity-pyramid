package replay

import "errors"

// RegisterCompactClosure commits both independently verified closure records
// in one child cache. This is historical evidence registration only; it
// does not validate keeper provenance or authorize a claim payout. The
// caller must provide a genuine isolated cache from the same parent store.
// A duplicate of either identity must discard every staged write.
func RegisterCompactClosure(begin func() (KV, func()), expected Hash, count uint64, pair [2]Record) (Hash, uint64, error) {
	if pair[0].Kind != "claim-keeper-close" || pair[1].Kind != "claim-journal-close" || pair[0].ID == pair[1].ID || pair[0].Evidence != pair[1].Evidence {
		return Hash{}, 0, errors.New("closure pair scope")
	}
	for _, r := range pair {
		if _, err := key(r); err != nil {
			return Hash{}, 0, err
		}
	}
	root, n := expected, count
	err := WithEconomicCache(begin, func(s KV) error {
		for _, r := range pair {
			var err error
			root, n, err = StageCompactInsert(s, root, n, r)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Hash{}, 0, err
	}
	return root, n, nil
}
