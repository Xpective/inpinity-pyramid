package replay

import (
	"errors"
	"math/bits"
)

// Bitmap flags non-default siblings in depth order. Canonical encoding
// rejects redundant empty siblings and truncated or trailing bytes.
func Compress(p Proof) []byte {
	out := make([]byte, 32)
	for d := 0; d < 256; d++ {
		if p[d] != empty[d+1] {
			out[d/8] |= 1 << uint(7-d%8)
			out = append(out, p[d][:]...)
		}
	}
	return out
}
func Expand(raw []byte) (Proof, error) {
	var p Proof
	if len(raw) < 32 || len(raw) > 32+8192 {
		return p, errors.New("proof size")
	}
	count := 0
	for _, v := range raw[:32] {
		count += bits.OnesCount8(v)
	}
	if len(raw) != 32+32*count {
		return p, errors.New("proof length")
	}
	off := 32
	for d := 0; d < 256; d++ {
		p[d] = empty[d+1]
		if raw[d/8]&(1<<uint(7-d%8)) != 0 {
			copy(p[d][:], raw[off:off+32])
			off += 32
			if p[d] == empty[d+1] {
				return Proof{}, errors.New("redundant default sibling")
			}
		}
	}
	return p, nil
}
func InsertCompressed(root Hash, r Record, raw []byte) (Hash, error) {
	p, e := Expand(raw)
	if e != nil {
		return Hash{}, e
	}
	return Insert(root, r, p)
}
