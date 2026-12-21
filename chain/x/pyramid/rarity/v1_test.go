package rarity

import (
	"bytes"
	"testing"
)

func TestV1PolicyEveryFlagCombination(t *testing.T) {
	if MaxScoreV1 != 225 { t.Fatalf("max score: %d", MaxScoreV1) }
	for m:=0;m<256;m++ {
		f:=SlotFeatures{AxisAnchor:m&1!=0,PiMirror:m&2!=0,PhiMirror:m&4!=0,PiPhiMatch:m&8!=0,
			KnownPattern:m&16!=0,EdgeSlot:m&32!=0,ConsecutiveMatch:m&64!=0,CrossConstantRun:m&128!=0}
		legacy:=ScoreSlot(f)
		got,parts:=ScoreV1(f)
		want:=legacy.Score
		if f.AxisAnchor {want-=AxisAnchorWeight}
		var sum uint32
		for _,p:=range parts {sum+=p.Points}
		if got.Score!=want||got.Score!=sum||got.Tier!=TierForScore(want)||parts[0].Points!=0||got.SpecVersion!=PolicyV1 {
			t.Fatalf("mask %d: %+v",m,got)
		}
	}
}

func TestV1CensusAndSearch(t *testing.T) {
	pi,phi:=[]byte("141"),[]byte("618")
	c,err:=CountV1(2,pi,phi)
	if err!=nil||c.Slots!=4||c.ChangedScores!=2||c.FeatureCounts["PI_MIRROR"]!=2 {t.Fatalf("%+v %v",c,err)}
	p,err:=SearchV1(0,"all","PI_MIRROR",0,MaxScoreV1,pi,phi)
	if err!=nil||len(p.Items)!=2||p.Items[0].Index!=1||p.Items[1].Index!=3||p.Next!=nil {t.Fatalf("%+v %v",p,err)}
	if _,err:=AnalyzeV1(4,pi,phi);err==nil {t.Fatal("virtual slot accepted")}
	if _,err:=SearchV1(0,"all","unknown",0,MaxScoreV1,pi,phi);err==nil {t.Fatal("invalid filter accepted")}
	p,err=SearchV1(0,"all","all",0,MaxScoreV1,bytes.Repeat([]byte("1"),10200),bytes.Repeat([]byte("1"),10200))
	if err!=nil||len(p.Items)!=100||p.Next==nil||*p.Next!=100 {t.Fatalf("pagination: %+v %v",p,err)}
}
