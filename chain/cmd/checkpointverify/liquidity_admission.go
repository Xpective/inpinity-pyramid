package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "strconv"

 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/liquidityproof"
)

type liquidityAdmissionEvidence struct {
 Following adjacentEntry
 State json.RawMessage
 Previous monetary.LiquidityRiskReview
 Observation monetary.LiquidityObservation
 Signatures []monetary.LiquidityObservationSignature
 Roster monetary.LiquidityObservationRoster
 MarketEvidenceHash string
}

func liquidityAdmissionHash(domain string,v any)(string,error){
 raw,err:=json.Marshal(v);if err!=nil{return "",err}
 h:=sha256.Sum256(append([]byte(domain+"\x00"),raw...))
 return hx(h[:]),nil
}

// Explicit pins are independently supplied: successor, prior risk state,
// roster. This command is read-only and cannot enroll signers or authorize
// spending. MarketEvidenceHash is an opaque commitment, not a price proof.
func runLiquidityAdmission(in io.Reader,out io.Writer,args []string)error{
 if len(args)!=8{return fmt.Errorf("liquidity admission arguments")}
 for _,i:=range []int{0,3,4,6,7}{if !knowledgeHash(args[i]){return fmt.Errorf("invalid admission pin")}}
 h,err:=strconv.ParseInt(args[2],10,64)
 if err!=nil||h<1||h==int64(1<<63-1)||strconv.FormatInt(h,10)!=args[2]{return fmt.Errorf("state height")}
 n,err:=strconv.ParseUint(args[5],10,64)
 if err!=nil||n==0||n%100!=0||strconv.FormatUint(n,10)!=args[5]{return fmt.Errorf("reward window")}
 id:=liquidityproof.Identity{ChainID:args[1],StateHeight:h,GenesisHash:args[3],PolicyHash:args[4],Ordinal:n}
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("admission evidence budget")}
 var e liquidityAdmissionEvidence
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields()
 if err=dec.Decode(&e);err!=nil{return err}
 var extra any
 if err=dec.Decode(&extra);err!=io.EOF{return fmt.Errorf("trailing evidence")}
 previousPin,err:=liquidityAdmissionHash("inpinity.liquidity.prior-risk.review.v1",e.Previous)
 if err!=nil||previousPin!=args[7]{return fmt.Errorf("prior risk pin mismatch")}
 if !knowledgeHash(e.MarketEvidenceHash){return fmt.Errorf("market commitment")}
 next,_,_,err:=verifySigned(id.ChainID,e.Following.Commit,e.Following.Validators)
 if err!=nil{return err}
 if next.Height!=h+1||hx(next.Hash())!=args[0]{return fmt.Errorf("trusted successor mismatch")}
 // Bind the observation signature to this exact verified successor,
 // state height and external market commitment, not only reserve values.
 evidencePin,err:=liquidityAdmissionHash("inpinity.liquidity.signed-state.review.v1",struct{
  Identity liquidityproof.Identity
  Successor,AppHash,MarketEvidenceHash,PreviousRiskHash string
 }{id,args[0],hx(next.AppHash),e.MarketEvidenceHash,previousPin})
 if err!=nil||e.Observation.EvidenceHash!=evidencePin{return fmt.Errorf("signed evidence binding mismatch")}
 var p liquidityproof.Evidence
 if err=cmtjson.Unmarshal(e.State,&p);err!=nil{return err}
 result,err:=liquidityproof.Admit(next.AppHash,id,p,e.Previous,e.Observation,e.Signatures,e.Roster,args[6])
 if err!=nil{return err}
 resultPin,err:=liquidityAdmissionHash("inpinity.liquidity.prior-risk.review.v1",result)
 if err!=nil{return err}
 return json.NewEncoder(out).Encode(map[string]any{
  "schema":"inpinity.liquidity-admission.study.v1","identity":id,
  "successor":args[0],"app_hash":hx(next.AppHash),"prior_risk_sha256":previousPin,
  "next_risk_sha256":resultPin,"next_risk":result,"evidence_sha256":evidencePin,
  "verified_relative_to_supplied_anchor":true,"independent_anchor_authenticated":false,
  "market_truth_verified":false,"actual_lp_token_ownership_verified":false,
  "persisted":false,"production_authorized":false,
 })
}
