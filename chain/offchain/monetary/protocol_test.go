package monetary

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"strconv"
	"testing"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/reference"
)

func TestJointProtocolVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/protocol_v1.json")
	if err != nil { t.Fatal(err) }
	var fixture struct {
		Schema string
		Points []struct {
			Height, Initial, Start, Genesis, Status, Ordinal, Row, Position, Epoch, Scheduled, Issued string
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil { t.Fatal(err) }
	if fixture.Schema != ProtocolCandidateVersion || len(fixture.Points) != 17 { t.Fatal("fixture contract") }
	parse := func(s string) int64 {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil { t.Fatal(err) }
		return v
	}
	for _, v := range fixture.Points {
		genesis, ok := new(big.Int).SetString(v.Genesis, 10)
		if !ok { t.Fatal("genesis encoding") }
		h, i, start := parse(v.Height), parse(v.Initial), parse(v.Start)
		p, err := ProtocolAt(h, i, start, genesis)
		if err != nil { t.Fatal(err) }
		if p.Status != v.Status || fmt.Sprint(p.Ordinal) != v.Ordinal ||
			fmt.Sprint(p.Row) != v.Row || fmt.Sprint(p.Position) != v.Position ||
			fmt.Sprint(p.Epoch) != v.Epoch || p.Scheduled.String() != v.Scheduled ||
			p.Issued.String() != v.Issued { t.Fatalf("point %+v: %+v", v, p) }
		if p.Status == "genesis_reference" {
			s, status, err := reference.ModelA(uint64(h), uint64(start))
			if err != nil || status != reference.Reference ||
				s.Index != p.Ordinal || s.Row != p.Row || s.Position != p.Position {
				t.Fatal("legacy Genesis reference drift", v)
			}
		}
		// Re-derive in isolation, independent of order or prior calls.
		q, err := ProtocolAt(h, i, start, genesis)
		if err != nil || q.Ordinal != p.Ordinal || q.Issued.Cmp(p.Issued) != 0 { t.Fatal("replay drift") }
	}
}

func TestJointProtocolRejectsInvalidInputs(t *testing.T) {
	for _, a := range [][3]int64{{0,1,1},{1,0,1},{1,2,1},{1,1,3},{-1,1,1},{math.MaxInt64,math.MaxInt64,1}} {
		if _, err := ProtocolAt(a[0], a[1], a[2], new(big.Int)); err == nil { t.Fatal("accepted", a) }
	}
	for _, genesis := range []*big.Int{nil,big.NewInt(-1),new(big.Int).Add(capUnits,big.NewInt(1))} {
		if _, err := ProtocolAt(1,1,1,genesis); err == nil { t.Fatal("accepted genesis", genesis) }
	}
}

func TestProtocolWindowBoundaries(t *testing.T) {
 b := int64(Boundary(1).Uint64())
 for _, v := range []struct {
  name string
  first, last, initial, start int64
  genesis *big.Int
  references, extensions, rewards uint64
  issued *big.Int
 }{
  {"first block", 100, 102, 100, 100, new(big.Int), 3, 0, 3, new(big.Int).Mul(initial,big.NewInt(3))},
  {"delayed start", 100, 102, 100, 101, new(big.Int), 2, 0, 2, new(big.Int).Mul(initial,big.NewInt(2))},
  {"genesis boundary", 999999, 1000002, 1, 1, new(big.Int), 2, 2, 4, new(big.Int).Mul(initial,big.NewInt(4))},
  {"delayed genesis boundary", 1000000, 1000003, 1, 2, new(big.Int), 2, 2, 4, new(big.Int).Mul(initial,big.NewInt(4))},
  {"halving boundary", b, b+1, 1, 1, new(big.Int), 0, 2, 2, new(big.Int).Quo(new(big.Int).Mul(initial,big.NewInt(3)),big.NewInt(2))},
  {"partial cap", 1, 3, 1, 1, new(big.Int).Sub(capUnits,new(big.Int).Add(initial,big.NewInt(1))), 3, 0, 2, new(big.Int).Add(initial,big.NewInt(1))},
  {"full cap", 1, 3, 1, 1, new(big.Int).Set(capUnits), 3, 0, 0, new(big.Int)},
  {"max height", math.MaxInt64-1, math.MaxInt64, 1, 1, new(big.Int), 0, 2, 0, new(big.Int)},
  {"delayed max height", math.MaxInt64-1, math.MaxInt64, math.MaxInt64-1, math.MaxInt64, new(big.Int), 1, 0, 1, new(big.Int).Set(initial)},
 } {
  t.Run(v.name,func(t *testing.T){
   g := new(big.Int).Set(v.genesis)
   p,err := ProtocolWindow(v.first,v.last,v.initial,v.start,g)
   if err!=nil {t.Fatal(err)}
   if p.Blocks!=uint64(v.last-v.first+1)||p.GenesisReferences!=v.references||p.ExtensionReferences!=v.extensions||p.RewardBlocks!=v.rewards||p.Issued.Cmp(v.issued)!=0||g.Cmp(v.genesis)!=0 {t.Fatalf("window mismatch: %+v",p)}
   again,err:=ProtocolWindow(v.first,v.last,v.initial,v.start,g)
   if err!=nil||again.Issued.Cmp(p.Issued)!=0||again.GrossBefore.Cmp(p.GrossBefore)!=0||again.GrossAfter.Cmp(p.GrossAfter)!=0 {t.Fatal("replay drift")}
   if v.first<v.last {
    left,err:=ProtocolWindow(v.first,v.first,v.initial,v.start,g);if err!=nil{t.Fatal(err)}
    right,err:=ProtocolWindow(v.first+1,v.last,v.initial,v.start,g);if err!=nil{t.Fatal(err)}
    if left.GrossAfter.Cmp(right.GrossBefore)!=0||new(big.Int).Add(left.Issued,right.Issued).Cmp(p.Issued)!=0{t.Fatal("restart window mismatch")}
   }
  })
 }
}

func TestProtocolWindowRejectsInvalidInputs(t *testing.T) {
 for _,v:=range [][4]int64{{0,1,1,1},{2,1,1,1},{1,2,2,2},{1,MaxProtocolWindow+1,1,1},{1,2,1,3},{1,2,0,1}}{
  if _,err:=ProtocolWindow(v[0],v[1],v[2],v[3],new(big.Int));err==nil{t.Fatal("accepted invalid window",v)}
 }
 if _,err:=ProtocolWindow(1,1,1,1,nil);err==nil{t.Fatal("accepted nil genesis")}
}
