package study
import("testing";"math")
func TestAmbassadorConcentration(t *testing.T){
 p:=[]OperatorProfile{{"a","north","same",20},{"b","south","same",20},{"c","east","other",30},{"d","west","",30}}
 r,e:=AnalyzeOperators(p)
 if e!=nil||r.TotalPower!="100"||r.ByGroup["same"]!="2/5"||len(r.GroupsAtLeastThird)!=1||r.UnknownGroupPower!="30"||r.IndependenceAuthenticated||r.ConsensusChanged{t.Fatalf("%+v %v",r,e)}
 if _,e:=AnalyzeOperators(append(p,p[0]));e==nil{t.Fatal("duplicate")}
 r,e=AnalyzeOperators([]OperatorProfile{{"a","north","same",math.MaxUint64},{"b","north","same",math.MaxUint64}})
 if e!=nil||r.TotalPower!="36893488147419103230"||r.ByGroup["same"]!="1"{t.Fatalf("%+v %v",r,e)}
}
