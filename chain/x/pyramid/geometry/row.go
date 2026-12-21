package geometry

// RowBounds describes a complete row using inclusive, zero-based indices.
// It never stores slots or implies that the row is committed by Genesis.
type RowBounds struct {
	Row        uint64
	Width      uint64
	FirstIndex uint64
	LastIndex  uint64
}

// DescribeRow returns both inclusive endpoints without computing row*row,
// which would overflow for the final indexable row (2^32).
func DescribeRow(row uint64) (RowBounds, error) {
	width, err := PositionCount(row)
	if err != nil {
		return RowBounds{}, err
	}
	first, err := GlobalIndex(row, 1)
	if err != nil {
		return RowBounds{}, err
	}
	last, err := GlobalIndex(row, width)
	if err != nil {
		return RowBounds{}, err
	}
	return RowBounds{Row: row, Width: width, FirstIndex: first, LastIndex: last}, nil
}
