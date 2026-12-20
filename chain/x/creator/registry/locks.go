package registry

import (
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

// OpenWithLocks derives eligibility from complete upstream fixtures and
// disregards any prefilled eligibility flags. It cannot issue or change claims.
func OpenWithLocks(ctx Context, s Snapshot, requests []Request, histories map[string]lock.History) (Snapshot, error) {
	ctx.Eligible = make(map[string]bool)
	for _, request := range requests {
		if _, seen := ctx.Eligible[request.Caller]; seen {
			continue
		}
		h, ok := histories[request.Caller]
		if !ok || h.Owner != request.Caller {
			return s, fmt.Errorf("missing or mismatched lock history")
		}
		balance, err := lock.Replay(h, ctx.Now)
		if err != nil {
			return s, err
		}
		ctx.Eligible[h.Owner] = balance.Eligible
	}
	return OpenBatch(ctx, s, requests)
}
