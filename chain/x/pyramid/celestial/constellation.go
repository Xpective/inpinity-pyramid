package celestial

import (
 "bufio"
 "crypto/sha1" // Upstream Git blob identity only; atlas pin uses SHA-256.
 _ "embed"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "sort"
 "strconv"
 "strings"

 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

const ConstellationProfile = "roman1987-b1875-rounded-first-match-v1"
const ConstellationSchema = "inpinity.celestial.constellation-atlas.v1"
const romanUpstreamCommit = "859c5de8489f6e115d2672aff21be24dacd377b3"

//go:embed data/constellation_data_roman87.dat
var romanTable string

//go:embed data/constellation_names.dat
var romanNames string

type ConstellationRegion struct {
 Code string `json:"code"`
 Name string `json:"name"`
}
type ConstellationRule struct {
 RALowMAS uint64 `json:"ra_low_mas,string"`
 RAHighMAS uint64 `json:"ra_high_mas,string"`
 DecMinMAS int64 `json:"dec_min_mas,string"`
 Code string `json:"code"`
}
type ConstellationAtlas struct {
 regions []ConstellationRegion
 rules []ConstellationRule
 pin string
}

func romanBlobID(raw string) string {
 h:=sha1.New()
 fmt.Fprintf(h,"blob %d%c",len(raw),byte(0))
 h.Write([]byte(raw))
 return hex.EncodeToString(h.Sum(nil))
}

// Fixed four-decimal input in hours/degrees; no float or invented precision.
func romanDecimal(s string)(int64,error){
 sign:=int64(1)
 if strings.HasPrefix(s,"-"){sign=-1;s=s[1:]}
 p:=strings.Split(s,".")
 if len(p)!=2||len(p[0])==0||len(p[0])>2||len(p[1])!=4{return 0,fmt.Errorf("Roman decimal")}
 for _,c:=range p[0]+p[1]{if c<'0'||c>'9'{return 0,fmt.Errorf("Roman digit")}}
 n,err:=strconv.ParseInt(p[0]+p[1],10,64)
 return sign*n,err
}

func LoadConstellationAtlas()(ConstellationAtlas,error){
 if romanBlobID(romanTable)!="41c3102c2a1572949d8ab8a2406b2081ff60e5ce"||romanBlobID(romanNames)!="f76c60842f6f4f32ca8bd2d99e033c8549f18e51"{
  return ConstellationAtlas{},fmt.Errorf("Roman upstream blob mismatch")
 }
 a:=ConstellationAtlas{}
 codes:=map[string]bool{}
 sc:=bufio.NewScanner(strings.NewReader(romanNames))
 for sc.Scan(){
  line:=strings.TrimSpace(sc.Text())
  if line==""||strings.HasPrefix(line,"#"){continue}
  if len(line)<5||line[3]!=' '{return ConstellationAtlas{},fmt.Errorf("invalid region")}
  code,name:=line[:3],strings.TrimSpace(line[4:])
  if codes[code]||name==""{return ConstellationAtlas{},fmt.Errorf("duplicate region")}
  if code=="Cha"{name="Chamaeleon"}
  if code=="Oph"{name="Ophiuchus"}
  codes[code]=true
  a.regions=append(a.regions,ConstellationRegion{code,name})
 }
 if err:=sc.Err();err!=nil{return ConstellationAtlas{},err}
 if len(a.regions)!=88{return ConstellationAtlas{},fmt.Errorf("region count")}
 sort.Slice(a.regions,func(i,j int)bool{return a.regions[i].Code<a.regions[j].Code})
 seen:=map[string]bool{}
 lastDec:=poleMAS
 sc=bufio.NewScanner(strings.NewReader(romanTable))
 for sc.Scan(){
  line:=strings.TrimSpace(sc.Text())
  if line==""||strings.HasPrefix(line,"#"){continue}
  f:=strings.Fields(line)
  if len(f)!=4||!codes[f[3]]{return ConstellationAtlas{},fmt.Errorf("invalid rule")}
  lo,e1:=romanDecimal(f[0]);hi,e2:=romanDecimal(f[1]);dec,e3:=romanDecimal(f[2])
  if e1!=nil||e2!=nil||e3!=nil||lo<0||hi>240000||lo>=hi||dec< -900000||dec>900000{
   return ConstellationAtlas{},fmt.Errorf("invalid boundary angles")
  }
  r:=ConstellationRule{uint64(lo)*5400,uint64(hi)*5400,dec*360,f[3]}
  if r.DecMinMAS>lastDec{return ConstellationAtlas{},fmt.Errorf("boundary order")}
  lastDec=r.DecMinMAS;seen[r.Code]=true;a.rules=append(a.rules,r)
 }
 if err:=sc.Err();err!=nil{return ConstellationAtlas{},err}
 if len(a.rules)!=357||len(seen)!=88{return ConstellationAtlas{},fmt.Errorf("boundary coverage count")}
 doc:=struct{
  Profile string `json:"profile"`
  Upstream string `json:"upstream_commit"`
  TableSHA string `json:"table_sha256"`
  NamesSHA string `json:"names_sha256"`
  Regions []ConstellationRegion `json:"regions"`
  Rules []ConstellationRule `json:"rules"`
 }{ConstellationProfile,romanUpstreamCommit,rawSHA256([]byte(romanTable)),rawSHA256([]byte(romanNames)),a.regions,a.rules}
 b,err:=json.Marshal(doc);if err!=nil{return ConstellationAtlas{},err}
 a.pin=digest(ConstellationSchema,b)
 return a,nil
}
func (a ConstellationAtlas) Regions()[]ConstellationRegion{return append([]ConstellationRegion(nil),a.regions...)}
func (a ConstellationAtlas) Digest()string{return a.pin}

// Already transformed B1875 angles only. Lower RA included, upper excluded,
// Dec threshold included, first matching published row. Rounded Roman
// table convention, not a precision Delporte boundary polygon.
func (a ConstellationAtlas) ClassifyB1875(raMAS uint64,decMAS int64)(ConstellationRegion,error){
 if a.pin==""||raMAS>=geometry.SkyTurnMAS||decMAS< -poleMAS||decMAS>poleMAS{
  return ConstellationRegion{},fmt.Errorf("invalid B1875 query")
 }
 if decMAS==poleMAS||decMAS== -poleMAS{raMAS=0}
 for _,r:=range a.rules{
  if raMAS>=r.RALowMAS&&raMAS<r.RAHighMAS&&decMAS>=r.DecMinMAS{
   i:=sort.Search(len(a.regions),func(i int)bool{return a.regions[i].Code>=r.Code})
   if i<len(a.regions)&&a.regions[i].Code==r.Code{return a.regions[i],nil}
   break
  }
 }
 return ConstellationRegion{},fmt.Errorf("unclassified B1875 position")
}
