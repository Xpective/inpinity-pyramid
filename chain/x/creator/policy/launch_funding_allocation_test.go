package policy

import ("strings";"testing")

func TestNativeFundingAllocationStableConsumptionKey(t *testing.T){
 owner:=strings.Repeat("1",40)
 dest:=strings.Repeat("2",40)
 o:=LaunchOrigin{Kind:OriginPublic,ChainID:"fixture-1",GenesisHash:strings.Repeat("a",64),Owner:owner,Project:"atlas",At:10,Height:2}
 a:=NativeFundingAllocation{ChainID:o.ChainID,GenesisHash:o.GenesisHash,TxHash:strings.Repeat("b",64),MsgIndex:1,TransferIndex:2,Source:owner,Destination:dest,Denom:"uinpi",Units:"100",Height:3}
 id,e:=FundingAllocationID(a);if e!=nil{t.Fatal(e)}
 i:=LaunchIntent{Terms:LaunchTerms{Origin:o,Subdenom:"atlas",Denom:"factory/"+owner+"/atlas",Cap:"1000",Decimals:6,Operation:strings.Repeat("c",64),ValidUntilHeight:20},FundingRef:id,ApprovalRef:strings.Repeat("d",64)}
 if e=ReviewNativeFundingAllocation(a,a,i,dest,"100",10);e!=nil{t.Fatal(e)}
 for _,edit:=range []func(*NativeFundingAllocation){
  func(x *NativeFundingAllocation){x.Units="101"},
  func(x *NativeFundingAllocation){x.Source=dest},
  func(x *NativeFundingAllocation){x.Destination=owner},
  func(x *NativeFundingAllocation){x.Denom="usdc"},
  func(x *NativeFundingAllocation){x.Height++},
 }{
  b:=a;edit(&b);other,e:=FundingAllocationID(b)
  if e!=nil||other!=id{t.Fatal("transfer key changed with interpretation")}
  if ReviewNativeFundingAllocation(a,b,i,dest,"100",10)==nil{t.Fatal("accepted altered transfer")}
 }
 for _,edit:=range []func(*NativeFundingAllocation){
  func(x *NativeFundingAllocation){x.TxHash=strings.Repeat("e",64)},
  func(x *NativeFundingAllocation){x.MsgIndex++},
  func(x *NativeFundingAllocation){x.TransferIndex++},
  func(x *NativeFundingAllocation){x.GenesisHash=strings.Repeat("f",64)},
 }{
  b:=a;edit(&b);other,e:=FundingAllocationID(b)
  if e!=nil||other==id{t.Fatal("distinct transfer identity collision")}
  if ReviewNativeFundingAllocation(b,b,i,dest,"100",10)==nil{t.Fatal("accepted foreign allocation")}
 }
 if ReviewNativeFundingAllocation(a,a,i,dest,"101",10)==nil{t.Fatal("accepted insufficient funding")}
 if ReviewNativeFundingAllocation(a,a,i,dest,"100",2)==nil{t.Fatal("accepted future transfer")}
 for _,units:=range []string{"0","01","-1",strings.Repeat("9",78)}{
  b:=a;b.Units=units
  if ReviewNativeFundingAllocation(b,b,i,dest,"1",10)==nil{t.Fatal("accepted invalid units")}
 }
}
