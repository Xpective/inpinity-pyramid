package policy

import (
	"fmt"
	"math/big"
	"regexp"
)

const MonitorVersion = "inpinity.creator-security.study.v1"
const ObservationMaxAge int64 = 3600

var monitorUnits = regexp.MustCompile("^(0|[1-9][0-9]{0,77})$")

// EconomicSnapshot contains explicitly prequalified synthetic observations.
// Empty amount strings mean unknown; zero is an observed zero. The same
// project, revision, source and native precision must bind an hourly pair.
type EconomicSnapshot struct {
	Project, Revision, Source, Evidence string
	At, LaunchedAt, LockedUntil int64
	Decimals uint8
	Supply, CreatorUnits, NativeReserve, NominalReserve, LockedLP, TotalLP string
	Minted, Burned string // claimed interval flows ending at At
}

type SecurityReport struct {
	Schema string `json:"schema"`
	Status string `json:"status"`
	Project string `json:"project"`
	PassportStatus string `json:"passport_status"`
	PassportScore *uint8 `json:"passport_score"`
	Checks map[string]*bool `json:"checks"`
	Source string `json:"source"`
	ObservedAt int64 `json:"observed_at"`
	Stale bool `json:"stale"`
	ReviewRequired bool `json:"review_required"`
	AutomaticSanction bool `json:"automatic_sanction"`
	Authenticated bool `json:"authenticated"`
}

func monitorAmount(s string)(*big.Int,error){
	if s==""{return nil,nil}
	if !monitorUnits.MatchString(s){return nil,fmt.Errorf("invalid amount")}
	v,ok:=new(big.Int).SetString(s,10)
	if !ok||v.BitLen()>256{return nil,fmt.Errorf("amount exceeds uint256")}
	return v,nil
}

func monitorSnapshot(s EconomicSnapshot,now int64)(map[string]*big.Int,error){
	if !riskID.MatchString(s.Project)||!riskID.MatchString(s.Source)||
		!revisionPattern.MatchString(s.Revision)||!revisionPattern.MatchString(s.Evidence)||
		s.At<=0||s.At>now||s.LaunchedAt<0||s.LaunchedAt>s.At||s.LockedUntil<0||s.Decimals>36{
		return nil,fmt.Errorf("invalid observation context")
	}
	values:=map[string]*big.Int{}
	for k,raw:=range map[string]string{"supply":s.Supply,"creator":s.CreatorUnits,"reserve":s.NativeReserve,
		"nominal":s.NominalReserve,"locked":s.LockedLP,"lp":s.TotalLP,"minted":s.Minted,"burned":s.Burned}{
		v,err:=monitorAmount(raw);if err!=nil{return nil,err};values[k]=v
	}
	for _,pair:=range [][2]string{{"creator","supply"},{"locked","lp"}}{
		a,b:=values[pair[0]],values[pair[1]]
		if a!=nil&&b!=nil&&a.Cmp(b)>0{return nil,fmt.Errorf("amount exceeds total")}
	}
	return values,nil
}

func Monitor(c PassportContext, events []PassportEvent, cur EconomicSnapshot, prev *EconomicSnapshot)(SecurityReport,error){
	var out SecurityReport
	if cur.Project!=c.Project||cur.Revision!=c.Revision{return out,fmt.Errorf("passport and observation identity mismatch")}
	p,err:=ReplayPassport(c,events)
	if err!=nil{return out,err}
	v,err:=monitorSnapshot(cur,c.Now)
	if err!=nil{return out,err}
	out=SecurityReport{Schema:MonitorVersion,Status:"SYNTHETIC_OFFLINE_ONLY",Project:c.Project,
		PassportStatus:p.Status,Source:cur.Source,ObservedAt:cur.At,
		Checks:map[string]*bool{"age_under_48h":nil,"liquidity_under_100_inpi":nil,"creator_over_90pct":nil,
			"supply_change_over_half":nil,"supply_flow_mismatch":nil,"reserve_shortfall":nil,"lp_lock_insufficient":nil},
		Stale:c.Now-cur.At>ObservationMaxAge}
	if p.HasScore{score:=p.Score;out.PassportScore=&score}
	set:=func(k string,b bool){out.Checks[k]=&b;if b{out.ReviewRequired=true}}
	var old map[string]*big.Int
	if prev!=nil{
		if prev.Project!=cur.Project||prev.Revision!=cur.Revision||prev.Source!=cur.Source||
			prev.Decimals!=cur.Decimals||prev.At>=cur.At||prev.Evidence==cur.Evidence||
			prev.LaunchedAt!=cur.LaunchedAt{return SecurityReport{},fmt.Errorf("incomparable hourly observation")}
		old,err=monitorSnapshot(*prev,c.Now)
		if err!=nil{return SecurityReport{},err}
	}
	if out.Stale{out.ReviewRequired=true;return out,nil}
	if cur.LaunchedAt>0{set("age_under_48h",cur.At-cur.LaunchedAt<48*3600)}
	if v["reserve"]!=nil{
		threshold:=new(big.Int).Exp(big.NewInt(10),big.NewInt(int64(cur.Decimals)),nil)
		threshold.Mul(threshold,big.NewInt(100))
		set("liquidity_under_100_inpi",v["reserve"].Cmp(threshold)<0)
	}
	if v["supply"]!=nil&&v["supply"].Sign()>0&&v["creator"]!=nil{
		l:=new(big.Int).Mul(v["creator"],big.NewInt(10))
		r:=new(big.Int).Mul(v["supply"],big.NewInt(9))
		set("creator_over_90pct",l.Cmp(r)>0)
	}
	if v["reserve"]!=nil&&v["nominal"]!=nil{set("reserve_shortfall",v["reserve"].Cmp(v["nominal"])<0)}
	// This is an explicitly labelled fixture warning, not a required
	// production LP fraction. No lock is insufficient; partial lock is
	// a review signal only; independently owned LP must not be seized.
	if v["locked"]!=nil&&v["lp"]!=nil&&v["lp"].Sign()>0{
  // A known zero expiry with no locked shares is a negative observation,
  // not a missing value. A positive locked balance without expiry remains
  // unknown rather than being cleared.
  if v["locked"].Sign()==0{set("lp_lock_insufficient",true)}else if cur.LockedUntil>0{
		set("lp_lock_insufficient",cur.LockedUntil<=c.Now||v["locked"].Cmp(v["lp"])<0)
  }
	}
	if prev!=nil&&cur.At-prev.At==3600&&old["supply"]!=nil&&v["supply"]!=nil{
		if old["supply"].Sign()>0{
			delta:=new(big.Int).Sub(v["supply"],old["supply"])
			delta.Abs(delta).Mul(delta,big.NewInt(2))
			set("supply_change_over_half",delta.Cmp(old["supply"])>0)
		}
		if v["minted"]!=nil&&v["burned"]!=nil{
			want:=new(big.Int).Add(old["supply"],v["minted"])
			want.Sub(want,v["burned"])
			set("supply_flow_mismatch",want.Cmp(v["supply"])!=0)
		}
	}
	// Unknown evidence must not produce an all-clear.
	for _,b:=range out.Checks{if b==nil{out.ReviewRequired=true}}
	if !p.HasScore||p.OpenAppeal{out.ReviewRequired=true}
	return out,nil
}

// MonitorDemo is the source of the checked-in, read-only explorer fixture.
// It deliberately has no approved passport score and no real wallet data.
func MonitorDemo()(SecurityReport,error){
	a:="aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	b:="bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	c:="cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	ctx:=PassportContext{Project:"example-project",Owner:"fixture-owner",Revision:a,Now:7201,Start:1,LockedSince:1,LockedUntil:2*Year+1}
	old:=EconomicSnapshot{Project:ctx.Project,Revision:a,Source:"fixture-source",Evidence:b,At:3601,LaunchedAt:1,Decimals:6,Supply:"1000"}
	cur:=EconomicSnapshot{Project:ctx.Project,Revision:a,Source:old.Source,Evidence:c,At:7201,LaunchedAt:1,Decimals:6,
		Supply:"1600",CreatorUnits:"1500",NativeReserve:"50000000",NominalReserve:"200000000",
		LockedLP:"25",TotalLP:"100",LockedUntil:8000,Minted:"600",Burned:"0"}
	return Monitor(ctx,nil,cur,&old)
}
