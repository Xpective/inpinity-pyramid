package geometry

// MaxFlowerRing is an explicit V1 engineering bound. The complete lattice
// count 1+3*k*(k+1) fits uint64 for every supported ring.
const MaxFlowerRing uint64 = (1 << 31) - 1

type FlowerCell struct {
	Index uint64 `json:"index,string"`
	Ring uint64 `json:"ring,string"`
	Q int64 `json:"q,string"`
	T int64 `json:"t,string"`
}

// FlowerCellCount counts the full hexagonal disk, including the origin.
func FlowerCellCount(ring uint64) (uint64, error) {
	if ring > MaxFlowerRing {
		return 0, ErrFlowerProjection
	}
	return 1 + 3*ring*(ring+1), nil
}

func flowerAxialAbs(x int64) uint64 {
	if x < 0 {
		return uint64(-x)
	}
	return uint64(x)
}

// FlowerCellAt maps integer axial coordinates into an append-only ring
// order. The exact Cartesian position is ((2*q+t)/2, t*sqrt(3)/2).
// The lattice index is a separate address space, NOT a Pyramid slot.
func FlowerCellAt(q, t int64) (FlowerCell, error) {
	limit := int64(MaxFlowerRing)
	if q < -limit || q > limit || t < -limit || t > limit {
		return FlowerCell{}, ErrFlowerProjection
	}
	k := max(flowerAxialAbs(q), flowerAxialAbs(t), flowerAxialAbs(q+t))
	if k > MaxFlowerRing {
		return FlowerCell{}, ErrFlowerProjection
	}
	if k == 0 {
		return FlowerCell{}, nil
	}
	r := int64(k)
	var side, step int64
	switch {
	case q == r && t <= 0 && t > -r:
		side, step = 0, -t
	case t == -r && q > 0:
		side, step = 1, r-q
	case q+t == -r && q <= 0 && q > -r:
		side, step = 2, -q
	case q == -r && t >= 0 && t < r:
		side, step = 3, t
	case t == r && q < 0:
		side, step = 4, q+r
	case q+t == r && q >= 0 && q < r:
		side, step = 5, q
	default:
		return FlowerCell{}, ErrFlowerProjection
	}
	start, _ := FlowerCellCount(k-1)
	return FlowerCell{Index: start+uint64(side)*k+uint64(step), Ring:k, Q:q, T:t}, nil
}

// FlowerCellFromIndex is random access, with no preceding-ring allocation.
func FlowerCellFromIndex(index uint64) (FlowerCell, error) {
	limit, _ := FlowerCellCount(MaxFlowerRing)
	if index >= limit {
		return FlowerCell{}, ErrFlowerProjection
	}
	if index == 0 {
		return FlowerCell{}, nil
	}
	lo, hi := uint64(0), MaxFlowerRing
	for lo+1 < hi {
		m := lo+(hi-lo)/2
		count, _ := FlowerCellCount(m)
		if index < count {
			hi=m
		} else {
			lo=m
		}
	}
	start, _ := FlowerCellCount(hi-1)
	side, step := (index-start)/hi, int64((index-start)%hi)
	k := int64(hi)
	corners := [6][2]int64{{k,0},{k,-k},{0,-k},{-k,0},{-k,k},{0,k}}
	dirs := [6][2]int64{{0,-1},{-1,0},{-1,1},{0,1},{1,0},{1,-1}}
	q,t := corners[side][0]+step*dirs[side][0], corners[side][1]+step*dirs[side][1]
	return FlowerCellAt(q,t)
}
