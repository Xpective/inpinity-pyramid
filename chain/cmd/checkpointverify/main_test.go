package main
import (
 "strings"
 "testing"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/cometbft/cometbft/types"
)
func TestMissingEvidence(t *testing.T){
 for _,s:=range []string{"{}","null","{\"network\":\"test\",\"headers\":[{}]}"}{
  if err:=run(strings.NewReader(s),&strings.Builder{});err==nil{t.Fatal("missing proof accepted")}
 }
}

func TestDeterministicResultsCommitment(t *testing.T){
 results:=[]*abci.ExecTxResult{{Code:0,GasUsed:3},{Code:5,GasUsed:2}}
 expected:=types.NewResults(results).Hash()
 raw,err:=cmtjson.Marshal(struct{
  Height int64 `json:"height"`
  TxsResults []*abci.ExecTxResult `json:"txs_results"`
 }{1000,results})
 if err!=nil{t.Fatal(err)}
 codes,err:=resultCodes(raw,1000,expected)
 if err!=nil||len(codes)!=2||codes[0]!=0||codes[1]!=5{t.Fatalf("%v %v",codes,err)}
 if _,err=resultCodes(raw,1001,expected);err==nil{t.Fatal("wrong height accepted")}
 results[1].Code=0
 if _,err=resultCodes(raw,1000,types.NewResults(results).Hash());err==nil{t.Fatal("changed result accepted")}
}
