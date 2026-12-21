package monetary
import("encoding/json";"math/big";"os";"strconv";"testing";"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry")
func num(s string)uint64{v,e:=strconv.ParseUint(s,10,64);if e!=nil{panic(e)};return v}
func integer(s string)*big.Int{v,ok:=new(big.Int).SetString(s,10);if !ok{panic("invalid int")};return v}
func TestNativeRowBoundaries(t *testing.T){
 if Boundary(1).String()!="499343716"||Boundary(2).String()!="998686404"{t.Fatal("boundary")}
 for k:=uint64(1);k<68;k++{b:=Boundary(k).Uint64();if Epoch(b)!=k||Epoch(b+1)!=k+1{t.Fatal("epoch")}}
 if Reward(^uint64(0)).Sign()!=0{t.Fatal("far future")}
 for _,s:=range []string{"-1","1e18","01","1.0000000000000000001","100000000000.000000000000000001"}{if _,e:=Parse(s);e==nil{t.Fatal(s)}}
 p:=Project(3,new(big.Int).Sub(capUnits,new(big.Int).Add(initial,big.NewInt(1))))
 if p.Gross.Cmp(capUnits)!=0||p.RewardBlocks!=2{t.Fatal("cap")}
}
func TestPythonNativeRowVectors(t *testing.T){
 path:=os.Getenv("INPINITY_NATIVE_VECTORS");if path==""{t.Skip("external Python vectors not supplied")}
 raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 var v struct{Body struct{
  Points []struct{Slot,Epoch,Reward string;Coordinate struct{Row,Position,Width,Mirror,Index string;Axis bool;DigitOffset *string `json:"digit_offset"`}}
  Boundaries []struct{K,End string}
  Projections []struct{Blocks,Genesis,Gross,Burned,Net,Unissued string;Buckets map[string]string;RewardBlocks string `json:"reward_bearing_blocks"`}
  Amounts []struct{Display,Units string}
 }}
 if e=json.Unmarshal(raw,&v);e!=nil{t.Fatal(e)}
 if len(v.Body.Points)!=10||len(v.Body.Projections)!=9||len(v.Body.Boundaries)!=7||len(v.Body.Amounts)!=6{t.Fatal("vector count")}
 for _,a:=range v.Body.Amounts{p,e:=Parse(a.Display);if e!=nil||p.String()!=a.Units{t.Fatal("amount",a)}}
 for _,a:=range v.Body.Boundaries{if Boundary(num(a.K)).String()!=a.End{t.Fatal("boundary",a)}}
 for _,a:=range v.Body.Points{
  s:=num(a.Slot);row,pos:=geometry.FromGlobalIndex(s-1);c,e:=geometry.Describe(row,pos);if e!=nil{t.Fatal(e)}
  q:=a.Coordinate
  if c.Row!=num(q.Row)||c.Position!=num(q.Position)||c.Width!=num(q.Width)||c.Mirror!=num(q.Mirror)||c.Index!=num(q.Index)||c.Axis!=q.Axis||Epoch(s)!=num(a.Epoch)||Reward(s).String()!=a.Reward{t.Fatal("point",a)}
  if s==1{if q.DigitOffset!=nil{t.Fatal("origin offset")}}else if q.DigitOffset==nil||num(*q.DigitOffset)!=s-2{t.Fatal("offset")}
 }
 for _,a:=range v.Body.Projections{
  p:=Project(num(a.Blocks),integer(a.Genesis))
  if p.Gross.String()!=a.Gross||p.Burned.String()!=a.Burned||p.Net.String()!=a.Net||p.Unissued.String()!=a.Unissued||p.RewardBlocks!=num(a.RewardBlocks){t.Fatal("projection",a)}
  for k,b:=range p.Buckets{if b.String()!=a.Buckets[k]{t.Fatal("bucket",k,a)}}
 }
}
