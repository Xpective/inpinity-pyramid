package main

// Associate an offline study witness with a signed H/H+1 pair relative
// to an explicitly retained successor hash. Not a proof of publication
// of that witness at H, nor an independent light client trust root.
import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "strconv"

 "github.com/xpective/inpinity-pyramid/chain/x/ai/commitment"
)

const knowledgeAnchorSchema="inpinity.knowledge-anchor.study.v1"

type knowledgeAnchorEvidence struct {
 Proof json.RawMessage `json:"proof"`
 AtWindow adjacentEntry `json:"at_window"`
 Following adjacentEntry `json:"following"`
}

func knowledgeHash(s string)bool{
 b,err:=hex.DecodeString(s)
 return err==nil&&len(b)==32&&hx(b)==s
}

func verifyKnowledgeAnchor(e knowledgeAnchorEvidence,successor,index,network,genesis,window string)(map[string]any,error){
 fail:=func(s string)(map[string]any,error){return nil,fmt.Errorf("%s",s)}
 n,err:=strconv.ParseInt(window,10,64)
 if err!=nil||n<=0||n%100!=0||n==int64(1<<63-1)||strconv.FormatInt(n,10)!=window||
  !knowledgeHash(successor)||!knowledgeHash(index)||!knowledgeHash(genesis)||network==""||len(network)>96{
  return fail("invalid external anchor, index, identity or window")
 }
 witness,err:=commitment.VerifyStudyIndexProof(bytes.NewReader(e.Proof),index,window)
 if err!=nil{return nil,err}
 // The existing verifier already checks canonical encoding and manifest pin.
 var profile struct{
  Manifest struct{
   Chain string `json:"chain_id"`
   Genesis string `json:"genesis_root"`
  } `json:"manifest"`
 }
 if err=json.Unmarshal(e.Proof,&profile);err!=nil{return nil,err}
 if profile.Manifest.Chain!=network||profile.Manifest.Genesis!=genesis{return fail("study identity mismatch")}
 h,power,total,err:=verifySigned(network,e.AtWindow.Commit,e.AtWindow.Validators)
 if err!=nil{return nil,err}
 next,nextPower,nextTotal,err:=verifySigned(network,e.Following.Commit,e.Following.Validators)
 if err!=nil{return nil,err}
 if h.Height!=n||next.Height!=n+1||hx(next.Hash())!=successor||
  !next.LastBlockID.Equals(h.Commit.BlockID)||!bytes.Equal(next.LastCommitHash,h.Commit.Hash())||
  !bytes.Equal(h.NextValidatorsHash,next.ValidatorsHash)||!next.Time.After(h.Time)||
  len(h.Hash())!=32||len(h.AppHash)!=32||len(next.AppHash)!=32{
  return fail("signed window successor linkage mismatch")
 }
 body:=map[string]any{
  "schema":knowledgeAnchorSchema,"network":network,"expected_genesis_root":genesis,
  "window_end":window,"following_height":strconv.FormatInt(next.Height,10),
  "window_block_sha256":hx(h.Hash()),"following_block_sha256":successor,
  "app_hash_after_window":hx(next.AppHash),"validator_set_hash":hx(h.ValidatorsHash),
  "following_validator_set_hash":hx(next.ValidatorsHash),
  "signed_power":strconv.FormatInt(power,10),"total_power":strconv.FormatInt(total,10),
  "following_signed_power":strconv.FormatInt(nextPower,10),"following_total_power":strconv.FormatInt(nextTotal,10),
  "index_sha256":index,"tail_page_sha256":witness["tail_page_sha256"],
  "passport_sha256":witness["passport_sha256"],"content_sha256":witness["content_sha256"],
  "page_sha256":witness["page_sha256"],"membership_verified":true,
  "signed_headers_verified_relative_to_successor":true,
  "independent_anchor_authenticated":false,"genesis_state_proof_verified":false,
  "knowledge_state_proof_verified":false,"knowledge_existed_at_window_verified":false,
  "semantic_replay_verified":false,"stored_on_chain":false,"active_knowledge":false,
 }
 raw,err:=json.Marshal(body);if err!=nil{return nil,err}
 sum:=sha256.Sum256(append([]byte(knowledgeAnchorSchema+"\x00"),raw...))
 return map[string]any{"body":body,"association_sha256":hx(sum[:])},nil
}

func runKnowledgeAnchor(in io.Reader,out io.Writer,successor,index,network,genesis,window string)error{
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("knowledge anchor evidence size")}
 var e knowledgeAnchorEvidence
 decoder:=json.NewDecoder(bytes.NewReader(raw));decoder.DisallowUnknownFields()
 if err=decoder.Decode(&e);err!=nil{return err}
 var extra any
 if err=decoder.Decode(&extra);err!=io.EOF{return fmt.Errorf("trailing evidence")}
 result,err:=verifyKnowledgeAnchor(e,successor,index,network,genesis,window)
 if err!=nil{return err}
 return json.NewEncoder(out).Encode(result)
}
