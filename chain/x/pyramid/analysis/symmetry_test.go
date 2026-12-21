package analysis

import (
	"bytes"
	"testing"
)

func TestSymmetryRowAndCensus(t *testing.T) {
	pi,phi:=[]byte("141"),[]byte("618")
	r,err:=ObserveRow(2,pi,phi)
	if err!=nil || r.Pi!="141" || r.Phi!="618" || len(r.PiMirrorLeft)!=1 ||
		r.PiMirrorLeft[0]!=1 || len(r.PhiMirrorLeft)!=0 || len(r.PiPhiMatches)!=0 {
		t.Fatalf("row 2: %+v %v",r,err)
	}
	c,err:=CountGenesis(2,pi,phi)
	if err!=nil || c.Slots!=4 || c.MirrorPairs!=1 || c.PiMirrorMatches!=1 ||
		c.PhiMirrorMatches!=0 || c.PiPalindromes!=1 || c.PhiPalindromes!=0 {
		t.Fatalf("census: %+v %v",c,err)
	}
	changed,err:=ObserveRow(2,[]byte("142"),phi)
	if err!=nil || changed.Fingerprint==r.Fingerprint {t.Fatal("fingerprint drift not detected")}
	if _,err:=ObserveRow(1001,pi,phi);err==nil {t.Fatal("virtual row accepted")}
	if _,err:=CountGenesis(2,pi,[]byte("61x"));err==nil {t.Fatal("invalid digits accepted")}
}

func TestSymmetryMillionSynthetic(t *testing.T) {
	pi:=bytes.Repeat([]byte("1"),999999)
	phi:=bytes.Repeat([]byte("1"),999999)
	c,err:=CountGenesis(1000,pi,phi)
	if err!=nil || c.Slots!=1000000 || c.MirrorPairs!=499500 ||
		c.PiMirrorMatches!=499500 || c.PhiMirrorMatches!=499500 ||
		c.PiPhiMatches!=999999 || c.PiPalindromes!=999 || c.PhiPalindromes!=999 {
		t.Fatalf("million census: %+v %v",c,err)
	}
}
