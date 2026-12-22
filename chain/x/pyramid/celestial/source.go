package celestial

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

const SourceSchema = "inpinity.celestial.sources.v1"
const RecoverySchema = "inpinity.celestial.recovery.v1"
const StarCSV = "star-mas-csv-v1"
const PatternCSV = "asterism-edge-csv-v1"
const maxSources = 256
const maxSourceBytes = 2 * 1024 * 1024
const maxSourceTotal = 16 * 1024 * 1024

// SourceArtifact describes exact normalized input bytes, not a certificate
// of their origin. Original provider documents require a separate adapter
// and provenance review. V1 accepts only explicitly derived study inputs.
type SourceArtifact struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Revision string `json:"revision"`
	License  string `json:"license"`
	Origin   string `json:"origin"`
	Adapter  string `json:"adapter"`
	Bytes    uint64 `json:"bytes,string"`
	SHA256   string `json:"sha256"`
}

type CatalogHeader struct {
	CatalogID      string `json:"catalog_id"`
	Revision       uint64 `json:"revision,string"`
	PreviousSHA256 string `json:"previous_sha256"`
	Frame          string `json:"frame"`
	Epoch          string `json:"epoch"`
	Evidence       string `json:"evidence"`
}

type SourceManifest struct {
	Schema        string           `json:"schema"`
	Catalog       CatalogHeader    `json:"catalog"`
	CatalogSHA256 string           `json:"catalog_sha256"`
	Sources       []SourceArtifact `json:"sources"`
}

func rawSHA256(raw []byte) string {
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}

func (m SourceManifest) Canonical() ([]byte, error) {
	if m.Schema != SourceSchema || !validDigest(m.CatalogSHA256) ||
		len(m.Sources) == 0 || len(m.Sources) > maxSources {
		return nil, fmt.Errorf("invalid source manifest")
	}
	h := m.Catalog
	if !idPattern.MatchString(h.CatalogID) || h.Revision == 0 ||
		h.Frame != "ICRS" || !epochPattern.MatchString(h.Epoch) ||
		(h.Evidence != "manual-source-transcription" && h.Evidence != "synthetic-test") ||
		(h.Revision == 1 && h.PreviousSHA256 != "") ||
		(h.Revision > 1 && !validDigest(h.PreviousSHA256)) {
		return nil, fmt.Errorf("invalid source catalog header")
	}
	last := ""
	var total uint64
	for _, s := range m.Sources {
		if !idPattern.MatchString(s.ID) || s.ID <= last ||
			!validURL(s.URL) || !validText(s.Revision, 96) ||
			!validText(s.License, 96) || s.Origin != "derived-study" ||
			(s.Adapter != StarCSV && s.Adapter != PatternCSV) ||
			s.Bytes == 0 || s.Bytes > maxSourceBytes ||
			!validDigest(s.SHA256) || s.Bytes > maxSourceTotal-total {
			return nil, fmt.Errorf("invalid source %q", s.ID)
		}
		total += s.Bytes
		last = s.ID
	}
	return json.Marshal(m)
}

func (m SourceManifest) Digest() (string, error) {
	raw, err := m.Canonical()
	if err != nil {
		return "", err
	}
	return digest(SourceSchema, raw), nil
}

func ParseSourceManifest(raw []byte) (SourceManifest, error) {
	var m SourceManifest
	if len(raw) == 0 || len(raw) > maxCatalogBytes {
		return m, fmt.Errorf("source manifest byte budget")
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return SourceManifest{}, err
	}
	canonical, err := m.Canonical()
	if err != nil || !bytes.Equal(raw, canonical) {
		return SourceManifest{}, fmt.Errorf("noncanonical source manifest")
	}
	return m, nil
}

var starHeader = []string{"id", "name", "active", "ra_mas", "dec_mas", "bibcode"}
var patternHeader = []string{"id", "name", "kind", "from", "to"}

// parseSourceCSV admits only a small, canonical CSV dialect. No fetching,
// redirects, path resolution, decompression or executable adapters occur.
func parseSourceCSV(raw []byte, header []string, maxRows int) ([][]string, error) {
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.FieldsPerRecord = len(header)
	first, err := reader.Read()
	if err != nil || !equalFields(first, header) {
		return nil, fmt.Errorf("invalid source CSV header")
	}
	records, err := reader.ReadAll()
	if err != nil || len(records) == 0 || len(records) > maxRows {
		return nil, fmt.Errorf("invalid source CSV rows")
	}
	var out bytes.Buffer
	w := csv.NewWriter(&out)
	if err := w.Write(header); err != nil {
		return nil, err
	}
	if err := w.WriteAll(records); err != nil {
		return nil, err
	}
	if !bytes.Equal(raw, out.Bytes()) {
		return nil, fmt.Errorf("noncanonical source CSV")
	}
	return records, nil
}

func equalFields(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func importStars(s SourceArtifact, raw []byte) ([]Star, error) {
	rows, err := parseSourceCSV(raw, starHeader, maxStars)
	if err != nil {
		return nil, err
	}
	stars := make([]Star, 0, len(rows))
	for _, r := range rows {
		ra, er := strconv.ParseUint(r[3], 10, 64)
		dec, ed := strconv.ParseInt(r[4], 10, 64)
		if er != nil || ed != nil || strconv.FormatUint(ra, 10) != r[3] ||
			strconv.FormatInt(dec, 10) != r[4] || (r[2] != "true" && r[2] != "false") {
			return nil, fmt.Errorf("noncanonical stellar coordinate")
		}
		stars = append(stars, Star{ID:r[0], Name:r[1], Active:r[2]=="true",
			RAMAS:ra, DecMAS:dec, SourceURL:s.URL, Bibcode:r[5]})
	}
	return stars, nil
}

func importPatterns(s SourceArtifact, raw []byte) ([]Pattern, error) {
	rows, err := parseSourceCSV(raw, patternHeader, maxEdges)
	if err != nil {
		return nil, err
	}
	patterns := map[string]*Pattern{}
	for _, r := range rows {
		p, ok := patterns[r[0]]
		if !ok {
			p = &Pattern{ID:r[0], Name:r[1], Kind:r[2], SourceURL:s.URL}
			patterns[r[0]] = p
		}
		if p.Name != r[1] || p.Kind != r[2] {
			return nil, fmt.Errorf("conflicting pattern metadata")
		}
		p.Edges = append(p.Edges, [2]string{r[3],r[4]})
	}
	out := make([]Pattern,0,len(patterns))
	for _,p := range patterns {
		sort.Slice(p.Edges,func(i,j int)bool{
			a,b:=p.Edges[i],p.Edges[j]
			return a[0]<b[0] || (a[0]==b[0] && a[1]<b[1])
		})
		out=append(out,*p)
	}
	return out,nil
}

// RebuildCatalog recreates the complete canonical catalog exclusively from
// the pinned header and exact source artifacts. It does not accept a
// preconstructed catalog or trust claimed coordinates in a manifest.
func RebuildCatalog(m SourceManifest, trustedPin string, artifacts map[string][]byte) (Catalog,error) {
	pin,err:=m.Digest()
	if err!=nil || pin!=trustedPin || len(artifacts)!=len(m.Sources) {
		return Catalog{},fmt.Errorf("source manifest pin or artifact coverage")
	}
	h:=m.Catalog
	c:=Catalog{Schema:Schema,CatalogID:h.CatalogID,Revision:h.Revision,
		PreviousSHA256:h.PreviousSHA256,Frame:h.Frame,Epoch:h.Epoch,Evidence:h.Evidence,
		Stars:[]Star{},Patterns:[]Pattern{}}
	for _,s:=range m.Sources {
		raw,ok:=artifacts[s.ID]
		if !ok || uint64(len(raw))!=s.Bytes || rawSHA256(raw)!=s.SHA256 {
			return Catalog{},fmt.Errorf("source artifact mismatch: %s",s.ID)
		}
		switch s.Adapter {
		case StarCSV:
			stars,err:=importStars(s,raw)
			if err!=nil{return Catalog{},err}
			if len(stars)>maxStars-len(c.Stars){return Catalog{},fmt.Errorf("star budget")}
			c.Stars=append(c.Stars,stars...)
		case PatternCSV:
			patterns,err:=importPatterns(s,raw)
			if err!=nil{return Catalog{},err}
			if len(patterns)>maxPatterns-len(c.Patterns){return Catalog{},fmt.Errorf("pattern budget")}
			c.Patterns=append(c.Patterns,patterns...)
		}
	}
	sort.Slice(c.Stars,func(i,j int)bool{return c.Stars[i].ID<c.Stars[j].ID})
	sort.Slice(c.Patterns,func(i,j int)bool{return c.Patterns[i].ID<c.Patterns[j].ID})
	catalogPin,err:=c.Digest()
	if err!=nil || catalogPin!=m.CatalogSHA256 {
		return Catalog{},fmt.Errorf("reconstructed catalog mismatch")
	}
	return c,nil
}

// RecoveryPassport is a bounded offline receipt. Neither slot extent nor
// data provenance is authenticated merely by a matching digest.
type RecoveryPassport struct {
	Schema string `json:"schema"`
	SourceSHA256 string `json:"source_sha256"`
	CatalogSHA256 string `json:"catalog_sha256"`
	AtlasSHA256 string `json:"atlas_sha256"`
	MapSHA256 string `json:"map_sha256"`
	VerifiedSlots uint64 `json:"verified_slots,string"`
	ViewSlots uint64 `json:"view_slots,string"`
}

func BuildRecovery(m SourceManifest, trustedSource string, artifacts map[string][]byte, verifiedSlots, viewSlots uint64)(RecoveryPassport,error){
	c,err:=RebuildCatalog(m,trustedSource,artifacts)
	if err!=nil{return RecoveryPassport{},err}
	atlas,err:=geometry.GeometryAtlasDigest()
	if err!=nil{return RecoveryPassport{},err}
	mapPin,err:=MapDigest(c,verifiedSlots,viewSlots)
	if err!=nil{return RecoveryPassport{},err}
	return RecoveryPassport{RecoverySchema,trustedSource,m.CatalogSHA256,atlas,mapPin,verifiedSlots,viewSlots},nil
}

func (p RecoveryPassport) Digest()(string,error){
	if p.Schema!=RecoverySchema || !validDigest(p.SourceSHA256) ||
		!validDigest(p.CatalogSHA256) || !validDigest(p.AtlasSHA256) ||
		!validDigest(p.MapSHA256) {
		return "",fmt.Errorf("invalid recovery passport")
	}
	if _,err:=geometry.GrowingSkyExtent(p.VerifiedSlots,p.ViewSlots);err!=nil{return "",err}
	raw,err:=json.Marshal(p)
	if err!=nil{return "",err}
	return digest(RecoverySchema,raw),nil
}

// RestoreMap requires an externally retained passport pin. Rebuilding
// verifies every source and recomputes atlas, catalog and historical map.
func RestoreMap(p RecoveryPassport, trustedPassport string,m SourceManifest,artifacts map[string][]byte)(Map,error){
	pin,err:=p.Digest()
	if err!=nil || pin!=trustedPassport{return Map{},fmt.Errorf("recovery passport pin")}
	candidate,err:=BuildRecovery(m,p.SourceSHA256,artifacts,p.VerifiedSlots,p.ViewSlots)
	if err!=nil || candidate!=p{return Map{},fmt.Errorf("recovery mismatch")}
	c,err:=RebuildCatalog(m,p.SourceSHA256,artifacts)
	if err!=nil{return Map{},err}
	return Project(c,p.VerifiedSlots,p.ViewSlots)
}
