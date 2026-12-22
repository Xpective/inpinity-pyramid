package celestial

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

const EphemerisSchema = "inpinity.celestial.ephemeris.v1"
const TemporalSchema = "inpinity.celestial.temporal-map.v1"
const EphemerisProfile = "geocentric-icrf-astrometric-tt-j2000-seconds-v1"
const maxEphemerisRows = 35000
// Engineering bound, not an assertion of ephemeris availability.
const maxEpochSeconds int64 = 400000000000

// Time is integer TT seconds relative to JD 2451545.0 TT. No conversion
// from UTC, block height, or local time is implicit. This is a fixed
// geocentric astrometric profile, not a local visible-sky prediction.
type EphemerisManifest struct {
	Schema string `json:"schema"`
	Profile string `json:"profile"`
	DatasetID string `json:"dataset_id"`
	Revision uint64 `json:"revision,string"`
	PreviousSHA256 string `json:"previous_sha256"`
	SourceURL string `json:"source_url"`
	SourceRevision string `json:"source_revision"`
	Evidence string `json:"evidence"`
	License string `json:"license"`
	Bytes uint64 `json:"bytes,string"`
	SHA256 string `json:"sha256"`
}

func (m EphemerisManifest) Digest() (string,error) {
	if m.Schema!=EphemerisSchema || m.Profile!=EphemerisProfile ||
		!idPattern.MatchString(m.DatasetID) || m.Revision==0 ||
		(m.Revision==1 && m.PreviousSHA256!="") ||
		(m.Revision>1 && !validDigest(m.PreviousSHA256)) ||
		!validURL(m.SourceURL) || !validText(m.SourceRevision,96) ||
		(m.Evidence!="synthetic-test" && m.Evidence!="normalized-unreviewed") ||
		!validText(m.License,96) || m.Bytes==0 || m.Bytes>maxSourceBytes ||
		!validDigest(m.SHA256) {
		return "",fmt.Errorf("invalid ephemeris manifest")
	}
	raw,err:=json.Marshal(m)
	if err!=nil{return "",err}
	return digest(EphemerisSchema,raw),nil
}

func VerifyEphemerisSuccessor(old EphemerisManifest,trusted string,next EphemerisManifest)error{
	pin,err:=old.Digest()
	if err!=nil || pin!=trusted || old.Revision==^uint64(0) ||
		next.DatasetID!=old.DatasetID || next.Revision!=old.Revision+1 ||
		next.PreviousSHA256!=pin {return fmt.Errorf("ephemeris lineage")}
	_,err=next.Digest()
	return err
}

type EphemerisSample struct {
	BodyID string `json:"body_id"`
	RAMAS uint64 `json:"ra_mas,string"`
	DecMAS int64 `json:"dec_mas,string"`
}

type ephemerisFrame struct {
	seconds int64
	samples []EphemerisSample
}

// IDs are NAIF target-center codes (not planetary-system barycenters).
// Canonical lexical order; exactly these seven targets in V1.
var wanderingIDs = [...]string{"naif:10","naif:199","naif:299","naif:301","naif:499","naif:599","naif:699"}
var ephemerisHeader = []string{"tt_seconds_j2000","body_id","ra_mas","dec_mas"}

func parseEphemeris(m EphemerisManifest,trusted string,raw []byte)([]ephemerisFrame,error){
	pin,err:=m.Digest()
	if err!=nil || pin!=trusted || uint64(len(raw))!=m.Bytes || rawSHA256(raw)!=m.SHA256 {
		return nil,fmt.Errorf("ephemeris pin or bytes mismatch")
	}
	rows,err:=parseSourceCSV(raw,ephemerisHeader,maxEphemerisRows)
	if err!=nil{return nil,err}
	if len(rows)%len(wanderingIDs)!=0{return nil,fmt.Errorf("incomplete ephemeris frame")}
	frames:=make([]ephemerisFrame,0,len(rows)/len(wanderingIDs))
	for i,r:=range rows {
		sec,e1:=strconv.ParseInt(r[0],10,64)
		ra,e2:=strconv.ParseUint(r[2],10,64)
		dec,e3:=strconv.ParseInt(r[3],10,64)
		if e1!=nil || e2!=nil || e3!=nil ||
			strconv.FormatInt(sec,10)!=r[0] || strconv.FormatUint(ra,10)!=r[2] ||
			strconv.FormatInt(dec,10)!=r[3] || sec< -maxEpochSeconds || sec>maxEpochSeconds ||
			ra>=geometry.SkyTurnMAS || dec< -poleMAS || dec>poleMAS ||
			r[1]!=wanderingIDs[i%len(wanderingIDs)] {
			return nil,fmt.Errorf("invalid ephemeris row %d",i)
		}
		if i%len(wanderingIDs)==0 {
			if len(frames)>0 && sec<=frames[len(frames)-1].seconds{return nil,fmt.Errorf("unordered ephemeris time")}
			frames=append(frames,ephemerisFrame{seconds:sec,samples:make([]EphemerisSample,0,len(wanderingIDs))})
		}
		f:=&frames[len(frames)-1]
		if f.seconds!=sec{return nil,fmt.Errorf("mixed ephemeris times")}
		f.samples=append(f.samples,EphemerisSample{r[1],ra,dec})
	}
	return frames,nil
}

// EphemerisAt requires a recorded exact timestamp. No nearest-neighbor
// substitution, extrapolation or interpolation masquerades as a measurement.
func EphemerisAt(m EphemerisManifest,trusted string,raw []byte,seconds int64)([]EphemerisSample,error){
	f,err:=parseEphemeris(m,trusted,raw)
	if err!=nil{return nil,err}
	i:=sort.Search(len(f),func(i int)bool{return f[i].seconds>=seconds})
	if i==len(f)||f[i].seconds!=seconds{return nil,fmt.Errorf("ephemeris time unavailable")}
	return f[i].samples,nil
}

type ProjectedBody struct {
	Sample EphemerisSample `json:"sample"`
	Position geometry.GrowingSkyProjection `json:"position"`
}
type TemporalMap struct {
	Schema string `json:"schema"`
	Profile string `json:"profile"`
	Evidence string `json:"evidence"`
	EphemerisSHA256 string `json:"ephemeris_sha256"`
	StaticRecoverySHA256 string `json:"static_recovery_sha256"`
	TTSeconds int64 `json:"tt_seconds_j2000,string"`
	Static Map `json:"static"`
	Bodies []ProjectedBody `json:"bodies"`
}

// BuildTemporalMap restores the static map from independently pinned input
// and adds a separately pinned exact ephemeris frame. No chain clock is
// used, and the static catalog is not propagated from J2000 to the target
// epoch. That needs a separate reviewed stellar-motion model.
func BuildTemporalMap(p RecoveryPassport,staticPin string,s SourceManifest,artifacts map[string][]byte,
	e EphemerisManifest,ephemerisPin string,raw []byte,seconds int64)(TemporalMap,error){
	static,err:=RestoreMap(p,staticPin,s,artifacts)
	if err!=nil{return TemporalMap{},err}
	samples,err:=EphemerisAt(e,ephemerisPin,raw,seconds)
	if err!=nil{return TemporalMap{},err}
	out:=TemporalMap{TemporalSchema,EphemerisProfile,e.Evidence,ephemerisPin,staticPin,seconds,static,[]ProjectedBody{}}
	for _,sample:=range samples{
		pos,err:=geometry.ProjectGrowingSky(p.VerifiedSlots,p.ViewSlots,uint64(poleMAS-sample.DecMAS),sample.RAMAS)
		if err!=nil{return TemporalMap{},err}
		out.Bodies=append(out.Bodies,ProjectedBody{sample,pos})
	}
	return out,nil
}

// TemporalMapDigest recomputes from pinned artifacts instead of trusting
// any caller-supplied derived coordinate or timestamp label.
func TemporalMapDigest(p RecoveryPassport,staticPin string,s SourceManifest,artifacts map[string][]byte,
	e EphemerisManifest,ephemerisPin string,raw []byte,seconds int64)(string,error){
	m,err:=BuildTemporalMap(p,staticPin,s,artifacts,e,ephemerisPin,raw,seconds)
	if err!=nil{return "",err}
	b,err:=json.Marshal(m)
	if err!=nil{return "",err}
	return digest(TemporalSchema,b),nil
}
