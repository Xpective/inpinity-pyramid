package celestial

import (
	"fmt"
	"strings"
	"testing"
)

func ephemerisFixture(t *testing.T)(EphemerisManifest,[]byte,string){
	t.Helper()
	var b strings.Builder
	b.WriteString(strings.Join(ephemerisHeader,",")+"\n")
	for _,sec:=range []int64{-60,0,60}{
		for i,id:=range wanderingIDs{
			// Deliberately artificial, including an RA seam crossing.
			ra:=(int64(i)*100000000+1295999000+sec*20+1296000000)%1296000000
			fmt.Fprintf(&b,"%d,%s,%d,%d\n",sec,id,ra,int64(i)*10000000-30000000)
		}
	}
	raw:=[]byte(b.String())
	m:=EphemerisManifest{EphemerisSchema,EphemerisProfile,"synthetic-wandering-study",1,"",
		"https://example.invalid/synthetic","study-1","synthetic-test","local-test",
		uint64(len(raw)),rawSHA256(raw)}
	pin,err:=m.Digest();if err!=nil{t.Fatal(err)}
	return m,raw,pin
}

func TestEphemerisExactTimeAndLineage(t *testing.T){
	m,b,pin:=ephemerisFixture(t)
	for _,sec:=range []int64{-60,0,60}{
		s,err:=EphemerisAt(m,pin,b,sec)
		if err!=nil||len(s)!=7{t.Fatalf("frame %d: %v",sec,err)}
		for i,x:=range s{if x.BodyID!=wanderingIDs[i]{t.Fatal("identity")}}
	}
	before,_:=EphemerisAt(m,pin,b,0)
	after,_:=EphemerisAt(m,pin,b,60)
	if before[0].RAMAS!=1295999000||after[0].RAMAS!=200{t.Fatal("wrap fixture")}
	for _,sec:=range []int64{-61,-1,1,61}{
		if _,err:=EphemerisAt(m,pin,b,sec);err==nil{t.Fatal("unrecorded time accepted")}
	}
	next:=m;next.Revision=2;next.PreviousSHA256=pin
	if err:=VerifyEphemerisSuccessor(m,pin,next);err!=nil{t.Fatal(err)}
	next.Revision=3
	if err:=VerifyEphemerisSuccessor(m,pin,next);err==nil{t.Fatal("revision gap")}
}

func TestEphemerisRejectCorruption(t *testing.T){
	m,b,pin:=ephemerisFixture(t)
	altered:=append([]byte(nil),b...);altered[len(altered)-2]^=1
	if _,err:=EphemerisAt(m,pin,altered,0);err==nil{t.Fatal("tamper")}
	for _,bad:=range []string{
		strings.Replace(string(b),"naif:199","naif:10",1),
		strings.Replace(string(b),"-60,naif:199","-59,naif:199",1),
		strings.Replace(string(b),"1295997800","1296000000",1),
		strings.Replace(string(b),"-60,naif:10","-060,naif:10",1),
		string(b[:len(b)-1]),
		strings.Join(strings.Split(string(b),"\n")[:21],"\n")+"\n",
	}{
		q:=m;q.Bytes=uint64(len(bad));q.SHA256=rawSHA256([]byte(bad))
		k,err:=q.Digest();if err!=nil{t.Fatal(err)}
		if _,err:=EphemerisAt(q,k,[]byte(bad),0);err==nil{t.Fatal("invalid rehashed data")}
	}
}

func TestTemporalMapRecoveryAndGrowth(t *testing.T){
	_,s,a:=sourceFixture(t)
	sp,_:=s.Digest()
	p,err:=BuildRecovery(s,sp,a,1000000,1000000);if err!=nil{t.Fatal(err)}
	pp,_:=p.Digest()
	e,b,ep:=ephemerisFixture(t)
	m,err:=BuildTemporalMap(p,pp,s,a,e,ep,b,0);if err!=nil{t.Fatal(err)}
	n,err:=BuildTemporalMap(p,pp,s,a,e,ep,b,60);if err!=nil{t.Fatal(err)}
	if len(m.Bodies)!=7||m.Evidence!="synthetic-test"||m.Static.CatalogSHA256!=n.Static.CatalogSHA256||
		m.Bodies[0].Sample.RAMAS==n.Bodies[0].Sample.RAMAS{t.Fatal("temporal separation")}
	x,err:=TemporalMapDigest(p,pp,s,a,e,ep,b,0);if err!=nil{t.Fatal(err)}
	y,err:=TemporalMapDigest(p,pp,s,a,e,ep,b,0);if err!=nil||x!=y{t.Fatal("restore")}
	z,err:=TemporalMapDigest(p,pp,s,a,e,ep,b,60);if err!=nil||x==z{t.Fatal("time not bound")}
	q,err:=BuildRecovery(s,sp,a,5256000000,5256000000);if err!=nil{t.Fatal(err)}
	qp,_:=q.Digest()
	grown,err:=BuildTemporalMap(q,qp,s,a,e,ep,b,0);if err!=nil{t.Fatal(err)}
	for i,body:=range grown.Bodies{
		if body.Sample!=m.Bodies[i].Sample||body.Position.Coordinate.Index>=grown.Static.Extent.CompleteSlots||
			body.Position.Coordinate.Index==m.Bodies[i].Position.Coordinate.Index{t.Fatal("growth")}
	}
	if _,err:=BuildTemporalMap(p,qp,s,a,e,ep,b,0);err==nil{t.Fatal("wrong historical pin")}
}
