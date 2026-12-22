package celestial

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"strings"
	"testing"
)

func sourceFixture(t *testing.T)(Catalog,SourceManifest,map[string][]byte){
	t.Helper()
	c:=seed(t)
	pin,err:=c.Digest();if err!=nil{t.Fatal(err)}
	m:=SourceManifest{Schema:SourceSchema,Catalog:CatalogHeader{
		c.CatalogID,c.Revision,c.PreviousSHA256,c.Frame,c.Epoch,c.Evidence},CatalogSHA256:pin}
	artifacts:=map[string][]byte{}
	add:=func(id,url,adapter string,records [][]string){
		var buf bytes.Buffer
		w:=csv.NewWriter(&buf)
		if err:=w.WriteAll(records);err!=nil{t.Fatal(err)}
		raw:=buf.Bytes()
		m.Sources=append(m.Sources,SourceArtifact{id,url,"study-1","unreviewed",
			"derived-study",adapter,uint64(len(raw)),rawSHA256(raw)})
		artifacts[id]=raw
	}
	// The catalog is already sorted by stable star ID. Prefixes maintain
	// sorted source IDs. These are local derived bytes, NOT SIMBAD originals.
	for _,s:=range c.Stars{
		add("a-"+s.ID,s.SourceURL,StarCSV,[][]string{starHeader,
			{s.ID,s.Name,strconv.FormatBool(s.Active),strconv.FormatUint(s.RAMAS,10),
				strconv.FormatInt(s.DecMAS,10),s.Bibcode}})
	}
	for _,p:=range c.Patterns{
		records:=[][]string{patternHeader}
		for _,e:=range p.Edges{records=append(records,[]string{p.ID,p.Name,p.Kind,e[0],e[1]})}
		add("z-"+p.ID,p.SourceURL,PatternCSV,records)
	}
	return c,m,artifacts
}

func TestSourceRebuildAndHistoricalRecovery(t *testing.T){
	c,m,a:=sourceFixture(t)
	raw,err:=m.Canonical();if err!=nil{t.Fatal(err)}
	parsed,err:=ParseSourceManifest(raw);if err!=nil{t.Fatal(err)}
	pin,err:=parsed.Digest();if err!=nil{t.Fatal(err)}
	rebuilt,err:=RebuildCatalog(parsed,pin,a);if err!=nil{t.Fatal(err)}
	x,_:=c.Canonical();y,_:=rebuilt.Canonical()
	if !bytes.Equal(x,y){t.Fatal("catalog not byte exact")}
	old,err:=BuildRecovery(parsed,pin,a,1000000,1000000);if err!=nil{t.Fatal(err)}
	newer,err:=BuildRecovery(parsed,pin,a,5256000000,5256000000);if err!=nil{t.Fatal(err)}
	if old.SourceSHA256!=newer.SourceSHA256 || old.AtlasSHA256!=newer.AtlasSHA256 ||
		old.CatalogSHA256!=newer.CatalogSHA256 || old.MapSHA256==newer.MapSHA256{t.Fatal("growth lineage")}
	receipt,err:=old.Digest();if err!=nil{t.Fatal(err)}
	got,err:=RestoreMap(old,receipt,parsed,a);if err!=nil{t.Fatal(err)}
	if got.Extent.CompleteRows!=1000 || got.CatalogSHA256!=m.CatalogSHA256{t.Fatal("restore")}
	again,err:=BuildRecovery(parsed,pin,a,1000000,1000000);if err!=nil||again!=old{t.Fatal("historical replay")}
	old.ViewSlots=999999
	if _,err:=RestoreMap(old,receipt,parsed,a);err==nil{t.Fatal("rewritten history")}
}

func TestSourceTamperingAndSemanticMismatch(t *testing.T){
	_,m,a:=sourceFixture(t)
	pin,_:=m.Digest()
	s:=m.Sources[0]
	original:=a[s.ID]
	a[s.ID]=append([]byte(nil),original...)
	a[s.ID][len(original)-2]^=1
	if _,err:=RebuildCatalog(m,pin,a);err==nil{t.Fatal("changed artifact")}
	a[s.ID]=original
	delete(a,s.ID)
	if _,err:=RebuildCatalog(m,pin,a);err==nil{t.Fatal("missing artifact")}
	a[s.ID]=original
	a["extra"]=[]byte("extra")
	if _,err:=RebuildCatalog(m,pin,a);err==nil{t.Fatal("extra artifact")}
	delete(a,"extra")
	if _,err:=RebuildCatalog(m,strings.Repeat("0",64),a);err==nil{t.Fatal("untrusted manifest")}
	// Even an internally rehashed source cannot reconstruct the old
	// catalog if a coordinate or name changes.
	a[s.ID]=bytes.Replace(original,[]byte("Deneb"),[]byte("Other"),1)
	m.Sources[0].Bytes=uint64(len(a[s.ID]))
	m.Sources[0].SHA256=rawSHA256(a[s.ID])
	newPin,err:=m.Digest();if err!=nil{t.Fatal(err)}
	if _,err:=RebuildCatalog(m,newPin,a);err==nil{t.Fatal("changed catalog accepted")}
	m.Sources[0].Origin="provider-original"
	if _,err:=m.Digest();err==nil{t.Fatal("unsupported provenance accepted")}
}

func TestSourceCanonicalAndCSV(t *testing.T){
	_,m,a:=sourceFixture(t)
	raw,_:=m.Canonical()
	if _,err:=ParseSourceManifest(append(raw,'\n'));err==nil{t.Fatal("trailing bytes")}
	for _,bad:=range []string{"id,name,active,ra_mas,dec_mas,bibcode\nx,X,true,01,0,ref\n",
		"id,name,active,ra_mas,dec_mas,bibcode\nx,X,TRUE,1,0,ref\n",
		"id,name,active,ra_mas,dec_mas,bibcode\nx,X,true,1,0,ref"}{
		if _,err:=importStars(m.Sources[0],[]byte(bad));err==nil{t.Fatal("invalid source encoding")}
	}
	m.Sources[0].Adapter="arbitrary-code"
	if _,err:=m.Digest();err==nil{t.Fatal("unknown adapter")}
	_ = a
}
