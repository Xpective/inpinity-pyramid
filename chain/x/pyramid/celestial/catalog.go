// Package celestial is an offline, read-only catalog and projection candidate.
// It never authenticates an observation or registers an SDK module.
package celestial

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "net/url"
 "regexp"
 "strings"

 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

const Schema = "inpinity.celestial.catalog.v1"
const ProjectionProfile = "icrs-north-polar-ra-clockwise-v1"
const maxCatalogBytes = 4*1024*1024
const maxStars = 10000
const maxPatterns = 256
const maxEdges = 4096
const poleMAS int64 = 324000000

type Star struct {
 ID string `json:"id"`
 Name string `json:"name"`
 Active bool `json:"active"`
 RAMAS uint64 `json:"ra_mas,string"`
 DecMAS int64 `json:"dec_mas,string"`
 SourceURL string `json:"source_url"`
 Bibcode string `json:"bibcode"`
}
type Pattern struct {
 ID string `json:"id"`
 Name string `json:"name"`
 Kind string `json:"kind"`
 SourceURL string `json:"source_url"`
 Edges [][2]string `json:"edges"`
}
type Catalog struct {
 Schema string `json:"schema"`
 CatalogID string `json:"catalog_id"`
 Revision uint64 `json:"revision,string"`
 PreviousSHA256 string `json:"previous_sha256"`
 Frame string `json:"frame"`
 Epoch string `json:"epoch"`
 Evidence string `json:"evidence"`
 Stars []Star `json:"stars"`
 Patterns []Pattern `json:"patterns"`
}
var idPattern=regexp.MustCompile("^[a-z0-9][a-z0-9:._-]{0,95}$")
var epochPattern=regexp.MustCompile("^J[0-9]{4}\\.[0-9]{1,6}$")
func validText(s string, max int) bool {
 if len(s)==0||len(s)>max||strings.TrimSpace(s)!=s{return false}
 for _,r:=range s {if r<32||r>126{return false}}
 return true
}
func validURL(s string)bool{
 if !validText(s,512){return false}
 u,err:=url.Parse(s)
 return err==nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&u.Fragment==""
}
func validDigest(s string)bool{
 b,err:=hex.DecodeString(s)
 return err==nil&&len(b)==32&&hex.EncodeToString(b)==s
}
func (c Catalog) Validate()error{
 if c.Schema!=Schema||!idPattern.MatchString(c.CatalogID)||c.Revision==0||
  c.Frame!="ICRS"||!epochPattern.MatchString(c.Epoch)||
  (c.Evidence!="manual-source-transcription"&&c.Evidence!="synthetic-test")||
  (c.Revision==1&&c.PreviousSHA256!="")||(c.Revision>1&&!validDigest(c.PreviousSHA256))||
  len(c.Stars)==0||len(c.Stars)>maxStars||c.Patterns==nil||len(c.Patterns)>maxPatterns {
  return fmt.Errorf("invalid catalog envelope")
 }
 active:=map[string]bool{}
 last:=""
 for _,s:=range c.Stars{
  if !idPattern.MatchString(s.ID)||s.ID<=last||!validText(s.Name,96)||
   s.RAMAS>=geometry.SkyTurnMAS||s.DecMAS< -poleMAS||s.DecMAS>poleMAS||
   !validURL(s.SourceURL)||!validText(s.Bibcode,64){return fmt.Errorf("invalid star %q",s.ID)}
  active[s.ID]=s.Active;last=s.ID
 }
 last="";total:=0
 for _,p:=range c.Patterns{
  if !idPattern.MatchString(p.ID)||p.ID<=last||!validText(p.Name,96)||
   p.Kind!="asterism"||!validURL(p.SourceURL)||len(p.Edges)==0||len(p.Edges)>maxEdges-total{
   return fmt.Errorf("invalid pattern %q",p.ID)
  }
  total+=len(p.Edges);last=p.ID
  prev:=[2]string{}
  for _,e:=range p.Edges{
   if e[0]>=e[1]||!active[e[0]]||!active[e[1]]||
    (e[0]<prev[0]||(e[0]==prev[0]&&e[1]<=prev[1])){
    return fmt.Errorf("invalid edge %v",e)
   }
   prev=e
  }
 }
 return nil
}

// Canonical encodes a bounded ASCII profile with prescribed struct field order,
// decimal strings for 64-bit quantities and sorted identity lists.
func (c Catalog) Canonical()([]byte,error){
 if err:=c.Validate();err!=nil{return nil,err}
 raw,err:=json.Marshal(c)
 if err!=nil{return nil,err}
 if len(raw)>maxCatalogBytes{return nil,fmt.Errorf("catalog byte budget")}
 return raw,nil
}
// Parse requires byte-exact canonical JSON, rejecting duplicate or unknown
// fields, alternative encodings, reordered identities and trailing data.
func Parse(raw []byte)(Catalog,error){
 var c Catalog
 if len(raw)==0||len(raw)>maxCatalogBytes{return c,fmt.Errorf("catalog byte budget")}
 if err:=json.Unmarshal(raw,&c);err!=nil{return Catalog{},err}
 canonical,err:=c.Canonical()
 if err!=nil{return Catalog{},err}
 if !bytes.Equal(raw,canonical){return Catalog{},fmt.Errorf("noncanonical catalog")}
 return c,nil
}
func digest(domain string,raw []byte)string{
 h:=sha256.New();h.Write([]byte(domain+"\x00"));h.Write(raw)
 return hex.EncodeToString(h.Sum(nil))
}
func (c Catalog) Digest()(string,error){
 raw,err:=c.Canonical();if err!=nil{return "",err}
 return digest(Schema,raw),nil
}
// VerifySuccessor enforces lineage against an independently trusted previous
// pin. Star identities cannot disappear; retirement is explicit. This does
// not prove source truth or authorize activation.
func VerifySuccessor(previous Catalog, trusted string, next Catalog)error{
 old,err:=previous.Digest();if err!=nil{return err}
 if err=next.Validate();err!=nil{return err}
 if old!=trusted||next.PreviousSHA256!=old||next.CatalogID!=previous.CatalogID||
  previous.Revision==^uint64(0)||next.Revision!=previous.Revision+1{
  return fmt.Errorf("catalog lineage")
 }
 j:=0
 for _,s:=range previous.Stars{
  for j<len(next.Stars)&&next.Stars[j].ID<s.ID{j++}
  if j==len(next.Stars)||next.Stars[j].ID!=s.ID{return fmt.Errorf("missing historical identity")}
 }
 return nil
}
type ProjectedStar struct{
 ID string `json:"id"`
 Position geometry.GrowingSkyProjection `json:"position"`
}
type Map struct{
 Profile string `json:"profile"`
 CatalogSHA256 string `json:"catalog_sha256"`
 Extent geometry.SkyExtent `json:"extent"`
 SymbolicOrigin string `json:"symbolic_origin"`
 SymbolicOriginSlot uint64 `json:"symbolic_origin_slot,string"`
 Stars []ProjectedStar `json:"stars"`
 Patterns []Pattern `json:"patterns"`
}
// Project maps ICRS angular records in a north-polar reference frame.
// RA is the clockwise display azimuth, radius is 90deg minus declination.
// Polaris is a separate symbolic center label, NOT a measured zero angle.
// Slot counts must be externally authenticated; no height-to-slot assumption.
func Project(c Catalog,verifiedSlots,viewSlots uint64)(Map,error){
 pin,err:=c.Digest();if err!=nil{return Map{},err}
 extent,err:=geometry.GrowingSkyExtent(verifiedSlots,viewSlots);if err!=nil{return Map{},err}
 m:=Map{Profile:ProjectionProfile,CatalogSHA256:pin,Extent:extent,SymbolicOrigin:"Polaris",SymbolicOriginSlot:1,Stars:[]ProjectedStar{},Patterns:[]Pattern{}}
 for _,s:=range c.Stars{
  if !s.Active{continue}
  pos,err:=geometry.ProjectGrowingSky(verifiedSlots,viewSlots,uint64(poleMAS-s.DecMAS),s.RAMAS)
  if err!=nil{return Map{},err}
  m.Stars=append(m.Stars,ProjectedStar{s.ID,pos})
 }
 for _,p:=range c.Patterns{
  q:=p;q.Edges=append([][2]string(nil),p.Edges...);m.Patterns=append(m.Patterns,q)
 }
 return m,nil
}
// MapDigest recomputes the map from the pinned input, never trusts supplied
// projected coordinates. The pin includes the historical extent as supplied.
func MapDigest(c Catalog,verifiedSlots,viewSlots uint64)(string,error){
 m,err:=Project(c,verifiedSlots,viewSlots);if err!=nil{return "",err}
 raw,err:=json.Marshal(m);if err!=nil{return "",err}
 return digest("inpinity.celestial.map.v1",raw),nil
}
