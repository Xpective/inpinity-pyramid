// Package merkle contains an independent dense test oracle only.
package merkle

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

type hash = [32]byte

func tagged(tag byte, data ...[]byte) hash {
	buf := []byte{'I', 'S', 'B', 'P', 0, tag}
	for _, part := range data {
		buf = append(buf, part...)
	}
	return sha256.Sum256(buf)
}

func fold(nodes []hash, tag byte) hash {
	for len(nodes) > 1 {
		for i := 0; i < len(nodes); i += 2 {
			nodes[i/2] = tagged(tag, nodes[i][:], nodes[i+1][:])
		}
		nodes = nodes[:len(nodes)/2]
	}
	return nodes[0]
}

func TestDenseStudyVectors(t *testing.T) {
	data, err := os.ReadFile("vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Count int
		Group int
		Root  string
	}
	if err := json.Unmarshal(data, &cases); err != nil || len(cases) != 9 {
		t.Fatalf("invalid vectors: %v", err)
	}
	be := binary.BigEndian
	for _, v := range cases {
		if v.Group < 1 || v.Group > 32 || v.Group&(v.Group-1) != 0 || v.Count < 0 || v.Count > 8192*v.Group {
			t.Fatal("invalid study profile")
		}
		outer := make([]hash, 8192)
		for batch := range outer {
			size := min(v.Group, v.Count-batch*v.Group)
			if size <= 0 {
				outer[batch] = tagged(4)
				continue
			}
			inner := make([]hash, v.Group)
			for j := range inner {
				if j >= size {
					inner[j] = tagged(2)
					continue
				}
				index := be.AppendUint32(nil, uint32(batch*v.Group+j))
				tx := sha256.Sum256(index)
				inner[j] = tagged(0, index, tx[:])
			}
			root := fold(inner, 1)
			outer[batch] = tagged(3, be.AppendUint16(nil, uint16(batch)), []byte{byte(size)}, root[:])
		}
		tree := fold(outer, 5)
		got := tagged(6, be.AppendUint16(nil, 7), []byte("study-1"), bytes.Repeat([]byte{0x11}, 32),
			be.AppendUint64(nil, 42), bytes.Repeat([]byte{0x22}, 32), []byte{byte(v.Group)},
			be.AppendUint32(nil, uint32(v.Count)), tree[:])
		if hex.EncodeToString(got[:]) != v.Root {
			t.Errorf("count %d group %d: unexpected root %x", v.Count, v.Group, got)
		}
	}
}
