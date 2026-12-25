package keeper

import "fmt"

// Plan persistent writes using the existing four-key derivation. A shared
// forward/reverse transaction binding must be wholly present or absent.
// A partial pair is corruption, not an opportunity to silently repair it.
func planPersistentExecutionPoints(r Receipt, read func(string) (string, bool)) ([]executionPoint, error) {
	pending, err := planExecutionPointWrites(r, read)
	if err != nil {
		return nil, err
	}
	shared := 0
	for _, p := range pending {
		if p.shared {
			shared++
		}
	}
	if shared == 1 {
		return nil, fmt.Errorf("partial execution transaction binding")
	}
	return pending, nil
}

// A lookup re-derives the exact position from the authoritative receipt,
// including the two shared transaction bindings. Missing rows fail closed.
func verifyExecutionReceiptPoints(r Receipt, requested string, read func(string) (string, bool)) error {
	points, err := executionPoints(r)
	if err != nil || len(points) != 4 {
		return fmt.Errorf("signed execution receipt required")
	}
	if requested != points[0].key && requested != points[1].key {
		return fmt.Errorf("execution lookup identity mismatch")
	}
	for _, p := range points {
		if value, found := read(p.key); !found || value != p.value {
			return fmt.Errorf("execution receipt point mismatch")
		}
	}
	return nil
}
