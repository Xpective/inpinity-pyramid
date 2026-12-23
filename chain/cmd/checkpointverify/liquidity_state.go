package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "strconv"

 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/liquidityproof"
)

type liquidityStateEvidence struct {
 Following adjacentEntry
 State json.RawMessage
}

// Verify committed positive reserve balances and fixture LP metadata against
// a signed successor whose block hash is independently selected. Synthetic
// denominations only; never returns spending authorization.
func runLiquidityState(in io.Reader,out io.Writer,args []string)error{
 if len(args)!=6||!knowledgeHash(args[0])||!knowledgeHash(args[3])||!knowledgeHash(args[4]){return fmt.Errorf("liquidity proof arguments")}
 h,err:=strconv.ParseInt(args[2],10,64)
 if err!=nil||h<1||h==int64(1<<63-1)||strconv.FormatInt(h,10)!=args[2]{return fmt.Errorf("state height")}
 n,err:=strconv.ParseUint(args[5],10,64)
 if err!=nil||n==0||strconv.FormatUint(n,10)!=args[5]{return fmt.Errorf("reward ordinal")}
 id:=liquidityproof.Identity{ChainID:args[1],StateHeight:h,GenesisHash:args[3],PolicyHash:args[4],Ordinal:n}
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("liquidity proof budget")}
 var e liquidityStateEvidence
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields()
 if err=dec.Decode(&e);err!=nil{return err}
 var extra any
 if err=dec.Decode(&extra);err!=io.EOF{return fmt.Errorf("trailing evidence")}
 next,_,_,err:=verifySigned(id.ChainID,e.Following.Commit,e.Following.Validators)
 if err!=nil{return err}
 if next.Height!=h+1||hx(next.Hash())!=args[0]{return fmt.Errorf("trusted successor mismatch")}
 var p liquidityproof.Evidence
 if err=cmtjson.Unmarshal(e.State,&p);err!=nil{return err}
 snapshot,err:=liquidityproof.Verify(next.AppHash,id,p);if err!=nil{return err}
 pin,err:=monetary.LiquiditySnapshotPin(snapshot);if err!=nil{return err}
 return json.NewEncoder(out).Encode(map[string]any{
  "schema":"inpinity.liquidity-state-proof.study.v1","identity":id,
  "successor":args[0],"app_hash":hx(next.AppHash),"snapshot":snapshot,"snapshot_sha256":pin,
  "bank_memberships_verified":2,"fixture_lp_record_verified":true,
  "independent_anchor_authenticated":false,"actual_lp_token_ownership_verified":false,
  "market_truth_verified":false,"production_authorized":false,
 })
}
