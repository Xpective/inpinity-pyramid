package rarity

import (
	"fmt"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

const PolicyV1 = "v1.0-axis-neutral"
const MaxScoreV1 = PiMirrorWeight + PhiMirrorWeight + PiPhiMatchWeight + KnownPatternWeight +
	EdgeSlotWeight + ConsecutiveMatchWeight + CrossConstantRunWeight

type Contribution struct {
	Feature string `json:"feature"`
	Active bool `json:"active"`
	Points uint32 `json:"points"`
}

type DNA struct {
	Index uint64 `json:"index"`
	Row uint64 `json:"row"`
	Position uint64 `json:"position"`
	Pi byte `json:"pi"`
	Phi byte `json:"phi"`
	Score uint32 `json:"score"`
	Tier Tier `json:"tier"`
	LegacyScore uint32 `json:"legacy_score"`
	LegacyTier Tier `json:"legacy_tier"`
	Features []Contribution `json:"features"`
}

// ScoreV1 retains historical non-axis weights without granting rights.
// Each flag is evaluated exactly once; row-level scores are excluded.
func ScoreV1(f SlotFeatures) (SlotRarity, []Contribution) {
	parts:=[]Contribution{
		{"AXIS_ANCHOR",f.AxisAnchor,0},
		{"PI_MIRROR",f.PiMirror,PiMirrorWeight},
		{"PHI_MIRROR",f.PhiMirror,PhiMirrorWeight},
		{"PI_PHI_MATCH",f.PiPhiMatch,PiPhiMatchWeight},
		{"KNOWN_PATTERN",f.KnownPattern,KnownPatternWeight},
		{"EDGE_SLOT",f.EdgeSlot,EdgeSlotWeight},
		{"CONSECUTIVE_MATCH",f.ConsecutiveMatch,ConsecutiveMatchWeight},
		{"CROSS_CONSTANT_RUN",f.CrossConstantRun,CrossConstantRunWeight},
	}
	var total uint32
	for i:=range parts {
		if !parts[i].Active {parts[i].Points=0}
		total+=parts[i].Points
	}
	return SlotRarity{Score:total,Tier:TierForScore(total),SpecVersion:PolicyV1},parts
}

func AnalyzeV1(index uint64, pi,phi []byte) (DNA,error) {
	if len(pi)!=len(phi) || len(pi)>999999 || index>uint64(len(pi)) {
		return DNA{},ErrInsufficientDigits
	}
	row,pos:=geometry.FromGlobalIndex(index)
	a,err:=AnalyzeSlot(row,pos,pi,phi)
	if err!=nil {return DNA{},err}
	score,parts:=ScoreV1(a.Features)
	return DNA{Index:index,Row:row,Position:pos,Pi:a.PiDigit,Phi:a.PhiDigit,
		Score:score.Score,Tier:score.Tier,LegacyScore:a.Rarity.Score,LegacyTier:a.Rarity.Tier,Features:parts},nil
}

type CensusV1 struct {
	Slots uint64 `json:"slots"`
	Tiers map[Tier]uint64 `json:"tiers"`
	LegacyTiers map[Tier]uint64 `json:"legacy_tiers"`
	FeatureCounts map[string]uint64 `json:"feature_counts"`
	ScoreCounts map[uint32]uint64 `json:"score_counts"`
	CombinationCounts map[uint8]uint64 `json:"combination_counts"`
	ChangedScores uint64 `json:"changed_scores"`
	ChangedTiers uint64 `json:"changed_tiers"`
}

func CountV1(rows uint64,pi,phi []byte) (CensusV1,error) {
	if rows==0 || rows>1000 || uint64(len(pi))!=rows*rows-1 || len(pi)!=len(phi) {
		return CensusV1{},fmt.Errorf("invalid complete Genesis profile")
	}
	c:=CensusV1{Slots:rows*rows,Tiers:map[Tier]uint64{},LegacyTiers:map[Tier]uint64{},
		FeatureCounts:map[string]uint64{},ScoreCounts:map[uint32]uint64{},CombinationCounts:map[uint8]uint64{}}
	for _,t:=range []Tier{TierNormal,TierNotable,TierRare,TierUltraRare} {c.Tiers[t]=0;c.LegacyTiers[t]=0}
	_, features := ScoreV1(SlotFeatures{})
	for _, f := range features { c.FeatureCounts[f.Feature] = 0 }
	for index:=uint64(0);index<c.Slots;index++ {
		d,err:=AnalyzeV1(index,pi,phi)
		if err!=nil {return CensusV1{},err}
		c.Tiers[d.Tier]++
		c.LegacyTiers[d.LegacyTier]++
		c.ScoreCounts[d.Score]++
		var mask uint8
		for i,f:=range d.Features {
			if f.Active {c.FeatureCounts[f.Feature]++;mask|=1<<i}
		}
		c.CombinationCounts[mask]++
		if d.Score!=d.LegacyScore {c.ChangedScores++}
		if d.Tier!=d.LegacyTier {c.ChangedTiers++}
	}
	return c,nil
}

type SearchPage struct {
	Items []DNA `json:"items"`
	Next *uint64 `json:"next"`
	Scanned uint64 `json:"scanned"`
}

// SearchV1 scans at most 10,000 candidates and returns at most 100 results.
// A non-null cursor means more candidates remain, even for an empty page.
func SearchV1(start uint64,tier,feature string,min,max uint32,pi,phi []byte) (SearchPage,error) {
	if len(pi)!=len(phi)||len(pi)>999999||start>uint64(len(pi))||min>max||max>MaxScoreV1 {
		return SearchPage{},fmt.Errorf("invalid search bounds")
	}
	if tier!="all" && tier!=string(TierNormal)&&tier!=string(TierNotable)&&tier!=string(TierRare)&&tier!=string(TierUltraRare) {
		return SearchPage{},fmt.Errorf("invalid tier")
	}
	known:=feature=="all"
	_,parts:=ScoreV1(SlotFeatures{})
	for _,f:=range parts {if f.Feature==feature {known=true}}
	if !known {return SearchPage{},fmt.Errorf("invalid feature")}
	p:=SearchPage{Items:make([]DNA,0)}
	count:=uint64(len(pi))+1
	i:=start
	for ;i<count&&p.Scanned<10000&&len(p.Items)<100;i++ {
		d,err:=AnalyzeV1(i,pi,phi)
		if err!=nil {return SearchPage{},err}
		p.Scanned++
		if (tier!="all"&&string(d.Tier)!=tier)||d.Score<min||d.Score>max {continue}
		match:=feature=="all"
		for _,f:=range d.Features {if f.Feature==feature&&f.Active {match=true}}
		if match {p.Items=append(p.Items,d)}
	}
	if i<count {p.Next=&i}
	return p,nil
}
