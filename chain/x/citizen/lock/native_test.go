package lock

import (
 "encoding/binary"
 "strings"
 "testing"
)

func TestNativeFixedHistory(t *testing.T){
 owner:=strings.Repeat("1",40);start:=int64(100)
 raw:=binary.BigEndian.AppendUint64(nil,uint64(start))
 _,b,e:=NativeHistory(owner,raw,start+Year-1);if e!=nil||b.Eligible{t.Fatal(b,e)}
 _,b,e=NativeHistory(owner,raw,start+Year);if e!=nil||!b.Eligible{t.Fatal(b,e)}
 early:=binary.BigEndian.AppendUint64(append([]byte(nil),raw...),uint64(start+Year-1))
 if _,_,e=NativeHistory(owner,early,start+Year);e==nil{t.Fatal("premature historical refund")}
 raw=binary.BigEndian.AppendUint64(raw,uint64(start+Year));raw=binary.BigEndian.AppendUint64(raw,uint64(start+Year))
 _,b,e=NativeHistory(owner,raw,start+Year);if e!=nil||b.Eligible||b.Since!=start+Year{t.Fatal(b,e)}
 _,b,e=NativeHistory(owner,raw,start+2*Year);if e!=nil||!b.Eligible{t.Fatal(b,e)}
 for _,bad:=range [][]byte{{1},binary.BigEndian.AppendUint64(nil,^uint64(0)),make([]byte,8*(NativeHistoryLimit+1))}{if _,_,e=NativeHistory(owner,bad,start+2*Year);e==nil{t.Fatal("invalid history accepted")}}
}
func TestNativeExactPrincipalDelta(t *testing.T){
 b:=NativeBalances{"3000000000000000000000","7","5000000000000000000000"}
 a:=NativeBalances{"2000000000000000000000","1000000000000000000007",b.Supply}
 if e:=CheckNativeDelta(b,a,false);e!=nil{t.Fatal(e)}
 if e:=CheckNativeDelta(a,b,true);e!=nil{t.Fatal(e)}
 for _,bad:=range []NativeBalances{{a.Owner,"1000000000000000000006",a.Supply},{a.Owner,a.Vault,"5000000000000000000001"},{"0",a.Vault,a.Supply},{"01",a.Vault,a.Supply},{a.Owner,a.Vault,"1"},{strings.Repeat("9",78),a.Vault,a.Supply}}{if CheckNativeDelta(b,bad,false)==nil{t.Fatal("invalid delta accepted",bad)}}
}
