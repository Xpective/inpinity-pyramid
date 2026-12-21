package guardian
import("testing";"strings";"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock")
func TestCitizenQualificationEvidence(t *testing.T){
 r,_:=fixture(1,10*Year,"")
 q:=QualificationInput{MemberID:r.Members[0].ID,PublicKey:r.Members[0].PublicKey,Network:r.Network,Fingerprint:r.Fingerprint,At:r.From,
 SlashCoverageFrom:1,SlashCoverageUntil:r.From,Lock:lock.History{Owner:strings.Repeat("a",40),Budget:1000,Events:[]lock.Event{{At:r.From-Qualification,Purpose:lock.Citizen,Amount:1000}}}}
 got,e:=AssessQualification(q)
 if e!=nil||!got.Eligible||got.AppointmentAuthorized||got.QualificationAuthenticated{t.Fatalf("%+v %v",got,e)}
 r.Members[0].Evidence=got.Evidence
 if _,e:=CheckQualification(r,q);e!=nil{t.Fatal(e)}
 q.SlashCoverageUntil--
 if got,e:=AssessQualification(q);e!=nil||got.Eligible{t.Fatalf("missing coverage %+v %v",got,e)}
 q.SlashCoverageUntil++;q.SlashTimes=[]int64{q.At-1}
 if got,e:=AssessQualification(q);e!=nil||got.Eligible{t.Fatalf("slash %+v %v",got,e)}
 q.SlashTimes=nil;q.Lock.Events=append(q.Lock.Events,lock.Event{At:q.At-1,Purpose:lock.Citizen,Amount:1,Release:true},lock.Event{At:q.At-1,Purpose:lock.Citizen,Amount:1})
 if got,e:=AssessQualification(q);e!=nil||got.Eligible{t.Fatalf("interrupted lock %+v %v",got,e)}
}
