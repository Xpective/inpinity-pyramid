package merkle

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestFreezeCandidateCorpus(t *testing.T) {
	raw, err := os.ReadFile("testdata/freeze_candidate_v1.json")
	if err != nil { t.Fatal(err) }
	type vector struct { Preimage, SHA256 string }
	var fixture struct {
		Descriptor map[string]any
		DescriptorSHA256 string `json:"descriptor_sha256"`
		Leaves []struct {
			vector
			Row, Position string
			Pi, Phi byte
		}
		Padding vector
		Internal []vector
		Roots []string
	}
	if err := json.Unmarshal(raw, &fixture); err != nil { t.Fatal(err) }
	if len(fixture.Leaves)!=6 || len(fixture.Internal)!=2 || len(fixture.Roots)!=5 { t.Fatal("corpus size") }
	encoded, err := json.Marshal(fixture.Descriptor)
	pin := sha256.Sum256(encoded)
	if err != nil || hex.EncodeToString(pin[:]) != "657b30fcd1bcf7c0984663a1964253c59f70d4f4c6f5d2812b0a63854cff0a2f" ||
		fixture.DescriptorSHA256 != hex.EncodeToString(pin[:]) {
		t.Fatal("descriptor drift")
	}
	check := func(v vector, pre []byte, actual Hash) {
		t.Helper()
		if hex.EncodeToString(pre)!=v.Preimage || hex.EncodeToString(actual[:])!=v.SHA256 ||
			sha256.Sum256(pre)!=actual { t.Fatal("preimage/hash drift", v) }
	}
	var leaves []Hash
	for _, v := range fixture.Leaves {
		row, e1 := strconv.ParseUint(v.Row,10,64)
		pos, e2 := strconv.ParseUint(v.Position,10,64)
		if e1!=nil || e2!=nil { t.Fatal("coordinate encoding") }
		actual, err := SlotLeafHash(row,pos,v.Pi,v.Phi)
		if err!=nil { t.Fatal(err) }
		pre := append([]byte(slotDomain), make([]byte,18)...)
		binary.BigEndian.PutUint64(pre[len(slotDomain):],row)
		binary.BigEndian.PutUint64(pre[len(slotDomain)+8:],pos)
		pre[len(pre)-2],pre[len(pre)-1]=v.Pi,v.Phi
		check(v.vector,pre,actual)
		leaves=append(leaves,actual)
	}
	check(fixture.Padding,[]byte(paddingDomain),PaddingHash())
	for i := 0; i<2; i++ {
		a,b := leaves[i],leaves[1-i]
		pre := append([]byte(internalDomain),a[:]...)
		pre = append(pre,b[:]...)
		check(fixture.Internal[i],pre,internalHash(a,b))
	}
	if fixture.Internal[0].SHA256==fixture.Internal[1].SHA256 { t.Fatal("child order") }
	for i, root := range fixture.Roots {
		actual, err := MerkleRoot(leaves[:i+1],uint64(i+1))
		if err!=nil || hex.EncodeToString(actual[:])!=root { t.Fatal("tree vector",i,err) }
	}
	if _,err := SlotLeafHash(uint64(1)<<63|1,1,0,0); err==nil { t.Fatal("overflow row accepted") }
}
