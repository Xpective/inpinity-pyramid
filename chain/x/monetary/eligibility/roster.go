package eligibility

import(
 "encoding/json"
 "fmt"
 "strconv"
 sdkmath "cosmossdk.io/math"
)

const maxScannedObservations=10000
const maxFundParticipants=1000

// CompleteReceipts enumerates the committed recorder's entire height prefix.
// It never trusts a caller-supplied list or count. The first eligible
// transaction of each authenticated owner is canonical. Unsupported
// transactions are not recorded by the current policy; a bound overflow
// fails closed rather than silently dropping participants.
func(r CommittedResolver) CompleteReceipts(f Fund,denom string,minimum sdkmath.Int)([]Receipt,error){
 if r.Key==nil||r.Context.BlockHeight()<1||f.Chain!=r.Context.ChainID()||
 f.Height==0||f.Height>=uint64(r.Context.BlockHeight())||minimum.IsNil()||!minimum.IsPositive()||denom==""{
  return nil,fmt.Errorf("historical roster context")
 }
 prefix:=fmt.Sprintf("observed/v1/%020d/",f.Height)
 end:=[]byte(prefix);end[len(end)-1]++
 it:=r.Context.KVStore(r.Key).Iterator([]byte(prefix),end)
 closed:=false
 defer func(){if !closed{_ = it.Close()}}()
 out:=[]Receipt{}
 owners:=map[string]bool{}
 hashes:=map[string]bool{}
 count:=0
 for ;it.Valid();it.Next(){
  if err:=it.Error();err!=nil{return nil,err}
  count++
  if count>maxScannedObservations{return nil,fmt.Errorf("observation scan budget exceeded")}
  key:=string(it.Key())
  if len(key)!=len(prefix)+20{return nil,fmt.Errorf("invalid observation key")}
  idx,err:=strconv.ParseUint(key[len(prefix):],10,64)
  if err!=nil||idx>100000||key!=string(ObservationKey(f.Height,idx)){return nil,fmt.Errorf("invalid observation index")}
  var o Observed
  if len(it.Value())==0||len(it.Value())>4096{return nil,fmt.Errorf("observation size")}
  if err=json.Unmarshal(it.Value(),&o);err!=nil{return nil,err}
  if _,err=o.Receipt.SignBytes();err!=nil{return nil,err}
  if o.Receipt.Fund!=f||o.Receipt.TxIndex!=idx||o.Code!=0||!o.SingleAuthenticatedSigner||
   o.FeeDenom!=denom||o.PaidFee.IsNil()||!o.PaidFee.IsPositive()||hashes[o.Receipt.TxHash]{
   return nil,fmt.Errorf("inconsistent committed roster")
  }
  hashes[o.Receipt.TxHash]=true
  if o.PaidFee.LT(minimum)||owners[o.Receipt.Owner]{continue}
  if len(out)==maxFundParticipants{return nil,fmt.Errorf("participant budget exceeded")}
  owners[o.Receipt.Owner]=true
  out=append(out,o.Receipt)
 }
 // Pinned SDK store/v2 cacheMergeIterator.Error() reports "invalid
 // cacheMergeIterator" for ordinary exhaustion. Valid() is the iteration
 // contract; Close() forwards underlying close failures. Do not treat
 // exhaustion as an error or suppress errors for any still-valid row.
 err:=it.Close();closed=true
 if err!=nil{return nil,err}
 if len(out)==0{return nil,fmt.Errorf("no eligible participant")}
 return out,nil
}

// RequireCompleteClaims is order-neutral and accepts exactly the roster,
// including its canonical earliest eligible transaction per owner.
func RequireCompleteClaims(roster []Receipt,claims []Signed)error{
 if len(roster)==0||len(roster)>maxFundParticipants||len(roster)!=len(claims){return fmt.Errorf("incomplete fund roster")}
 expected:=make(map[uint64]Receipt,len(roster))
 for _,r:=range roster{
  if _,ok:=expected[r.TxIndex];ok{return fmt.Errorf("duplicate roster index")}
  expected[r.TxIndex]=r
 }
 for _,c:=range claims{
  r,ok:=expected[c.Receipt.TxIndex]
  if !ok||r!=c.Receipt{return fmt.Errorf("claim does not match canonical roster")}
  delete(expected,r.TxIndex)
 }
 return nil
}
