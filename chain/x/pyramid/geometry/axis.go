package geometry

// IsAxis is the common geometric predicate. Invalid coordinates are not axes.
// Axis identity alone has no allocation, reward, or consensus significance.
func IsAxis(row, position uint64) bool {
	return row != 0 && row == position && row <= maxUint64/2+1
}

// AxisRelations describes indexable geometric relationships. Adjacent axes
// refer to mathematical rows, not necessarily committed Genesis coordinates.
// Null navigation targets indicate the edge of the uint64 index space.
type AxisRelations struct {
	Distance          int64   `json:"axis_distance,string"`
	Side              string  `json:"side"`
	AxisIndex         uint64  `json:"axis_index,string"`
	MirrorIndex       uint64  `json:"mirror_index,string"`
	PreviousAxisIndex *uint64 `json:"previous_axis_index,string"`
	NextAxisIndex     *uint64 `json:"next_axis_index,string"`
}

// DescribeAxis reuses the canonical slot and mirror mapping. Converting to
// int64 is safe after GlobalIndex succeeds: row <= 2^32, position < 2^33.
func DescribeAxis(row, position uint64) (AxisRelations, error) {
	if _, err := GlobalIndex(row, position); err != nil {
		return AxisRelations{}, err
	}
	axis, err := GlobalIndex(row, row)
	if err != nil {
		return AxisRelations{}, err
	}
	mirror, err := MirrorPosition(row, position)
	if err != nil {
		return AxisRelations{}, err
	}
	twin, err := GlobalIndex(row, mirror)
	if err != nil {
		return AxisRelations{}, err
	}
	out := AxisRelations{Distance: int64(position)-int64(row), Side: "axis",
		AxisIndex: axis, MirrorIndex: twin}
	if out.Distance < 0 {
		out.Side = "left"
	} else if out.Distance > 0 {
		out.Side = "right"
	}
	if row > 1 {
		previous, err := GlobalIndex(row-1, row-1)
		if err != nil {
			return AxisRelations{}, err
		}
		out.PreviousAxisIndex = &previous
	}
	if row < 1<<32 {
		next, err := GlobalIndex(row+1, row+1)
		if err != nil {
			return AxisRelations{}, err
		}
		out.NextAxisIndex = &next
	}
	return out, nil
}
