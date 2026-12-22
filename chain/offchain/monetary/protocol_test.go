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
