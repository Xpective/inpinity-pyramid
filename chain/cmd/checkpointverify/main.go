// Verify linked CometBFT headers and commits with the pinned SDK dependency.
// A supplied validator set is not a trusted light-client root.
package main

import (
 "bytes"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "time"

 abci "github.com/cometbft/cometbft/abci/types"
 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/cometbft/cometbft/types"
)

const limit = 32 * 1024 * 1024

type evidence struct {
 Network string `json:"network"`
 Headers []json.RawMessage `json:"headers"`
 Results []json.RawMessage `json:"results"`
 Commit json.RawMessage `json:"commit"`
 FollowingCommit json.RawMessage `json:"following_commit"`
 Validators []json.RawMessage `json:"validators"`
 FollowingValidators []json.RawMessage `json:"following_validators"`
}

type signed struct {
 Header types.SignedHeader `json:"signed_header"`
 Canonical bool `json:"canonical"`
}

type row struct {
 Height int64 `json:"height"`
 Block string `json:"block"`
 PriorApp string `json:"prior_app"`
 DataHash string `json:"data_hash"`
 Codes []uint32 `json:"codes"`
}

type result struct {
 Network string `json:"network"`
 Height int64 `json:"height"`
 FollowingHeight int64 `json:"following_height"`
 Time string `json:"block_time"`
 BlockVersion uint64 `json:"block_version"`
 AppVersion uint64 `json:"app_version"`
 Block string `json:"block"`
 FollowingBlock string `json:"following_block"`
 AppHash string `json:"app_hash_after_h"`
 LastResultsHash string `json:"last_results_hash"`
 ValidatorHash string `json:"validator_set_hash"`
 FollowingValidatorHash string `json:"following_validator_set_hash"`
 CommitHash string `json:"commit_signatures_hash"`
 FollowingCommitHash string `json:"following_commit_signatures_hash"`
 Round int32 `json:"commit_round"`
 SignedPower int64 `json:"signed_power"`
 TotalPower int64 `json:"total_power"`
 Rows []row `json:"rows"`
}

func hx(b []byte) string { return hex.EncodeToString(b) }

func verifySigned(network string, raw json.RawMessage, validators []json.RawMessage)(types.SignedHeader,int64,int64,error){
 var s signed
 fail:=func(msg string)(types.SignedHeader,int64,int64,error){return types.SignedHeader{},0,0,fmt.Errorf("%s",msg)}
 if err:=cmtjson.Unmarshal(raw,&s);err!=nil{return fail(err.Error())}
 if !s.Canonical{return fail("noncanonical commit observation")}
 sh:=s.Header
 if err:=sh.ValidateBasic(network);err!=nil{return fail(err.Error())}
 if len(validators)<1||len(validators)>1000{return fail("invalid validator count")}
 vals:=make([]*types.Validator,0,len(validators))
 seen:=map[string]bool{}
 var total int64
 for _,raw:=range validators{
  var v types.Validator
  if err:=cmtjson.Unmarshal(raw,&v);err!=nil{return fail(err.Error())}
  if err:=v.ValidateBasic();err!=nil{return fail(err.Error())}
  key:=hx(v.Address)
  if seen[key]||v.VotingPower<=0||v.VotingPower>types.MaxTotalVotingPower-total{return fail("duplicate or invalid voting power")}
  seen[key]=true
  total+=v.VotingPower
  vals=append(vals,&v)
 }
 set:=types.NewValidatorSet(vals)
 if !bytes.Equal(set.Hash(),sh.ValidatorsHash){return fail("validator set hash mismatch")}
 if err:=set.VerifyCommit(network,sh.Commit.BlockID,sh.Height,sh.Commit);err!=nil{return fail(err.Error())}
 var power int64
 for i,sig:=range sh.Commit.Signatures{
  if sig.BlockIDFlag==types.BlockIDFlagCommit{
   _,v:=set.GetByIndex(int32(i))
   if v==nil||!bytes.Equal(sig.ValidatorAddress,v.Address){return fail("commit address mismatch")}
   power+=v.VotingPower
  }
 }
 if power<=total*2/3{return fail("insufficient signed power")}
 return sh,power,total,nil
}

// Result commitment uses the exact CometBFT deterministic projection.
func resultCodes(raw json.RawMessage,height int64,expected []byte)([]uint32,error){
 var r struct{
  Height int64 `json:"height"`
  TxsResults []*abci.ExecTxResult `json:"txs_results"`
 }
 if err:=cmtjson.Unmarshal(raw,&r);err!=nil{return nil,err}
 if r.Height!=height||len(r.TxsResults)>8192*16{return nil,fmt.Errorf("invalid results height/count")}
 codes:=make([]uint32,0,len(r.TxsResults))
 for _,tx:=range r.TxsResults{
  if tx==nil{return nil,fmt.Errorf("missing execution result")}
  codes=append(codes,tx.Code)
 }
 if !bytes.Equal(types.NewResults(r.TxsResults).Hash(),expected){return nil,fmt.Errorf("LastResultsHash mismatch at %d",height)}
 return codes,nil
}

func verify(e evidence)(result,error){
 var out result
 fail:=func(msg string)(result,error){return result{},fmt.Errorf("%s",msg)}
 if e.Network==""||len(e.Headers)<1||len(e.Headers)>1000||len(e.Results)!=len(e.Headers){return fail("invalid header window")}
 h,power,total,err:=verifySigned(e.Network,e.Commit,e.Validators)
 if err!=nil{return fail(err.Error())}
 next,_,_,err:=verifySigned(e.Network,e.FollowingCommit,e.FollowingValidators)
 if err!=nil{return fail(err.Error())}
 if h.Height<=1||h.Height==int64(1<<63-1)||next.Height!=h.Height+1||
 !next.LastBlockID.Equals(h.Commit.BlockID)||!bytes.Equal(next.LastCommitHash,h.Commit.Hash())||
 !bytes.Equal(h.NextValidatorsHash,next.ValidatorsHash)||!next.Time.After(h.Time)||
 len(next.AppHash)!=32||len(next.LastResultsHash)!=32{return fail("H/H+1 linkage mismatch")}
 out=result{Network:e.Network,Height:h.Height,FollowingHeight:next.Height,Time:h.Time.UTC().Format(time.RFC3339Nano),
 BlockVersion:h.Version.Block,AppVersion:h.Version.App,Block:hx(h.Hash()),FollowingBlock:hx(next.Hash()),
 AppHash:hx(next.AppHash),LastResultsHash:hx(next.LastResultsHash),ValidatorHash:hx(h.ValidatorsHash),
 FollowingValidatorHash:hx(next.ValidatorsHash),CommitHash:hx(h.Commit.Hash()),FollowingCommitHash:hx(next.Commit.Hash()),
 Round:h.Commit.Round,SignedPower:power,TotalPower:total,Rows:make([]row,0,len(e.Headers))}
 var previous types.Header
 historical:=make([]types.Header,0,len(e.Headers))
 for i,raw:=range e.Headers{
  var header types.Header
  if err:=cmtjson.Unmarshal(raw,&header);err!=nil{return fail(err.Error())}
  if err:=header.ValidateBasic();err!=nil{return fail(err.Error())}
  if header.ChainID!=e.Network||header.Height!=h.Height-int64(len(e.Headers)-1-i)||header.Height<=1||
  len(header.AppHash)!=32||len(header.DataHash)!=32||len(header.Hash())!=32{return fail("invalid historical header")}
  if i>0&&(!bytes.Equal(header.LastBlockID.Hash,previous.Hash())||
  !bytes.Equal(previous.NextValidatorsHash,header.ValidatorsHash)||!header.Time.After(previous.Time)){return fail("broken header history")}
  out.Rows=append(out.Rows,row{Height:header.Height,Block:hx(header.Hash()),PriorApp:hx(header.AppHash),DataHash:hx(header.DataHash)})
  historical=append(historical,header)
  previous=header
 }
 if !bytes.Equal(previous.Hash(),h.Hash()){return fail("history not anchored at H")}
 for i,header:=range historical{
  expected:=next.LastResultsHash
  if i+1<len(historical){expected=historical[i+1].LastResultsHash}
  codes,err:=resultCodes(e.Results[i],header.Height,expected)
  if err!=nil{return fail(err.Error())}
  out.Rows[i].Codes=codes
 }
 return out,nil
}

func run(in io.Reader,out io.Writer)error{
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("evidence too large")}
 var e evidence
 if err=json.Unmarshal(raw,&e);err!=nil{return err}
 r,err:=verify(e)
 if err!=nil{return err}
 return json.NewEncoder(out).Encode(r)
}

func main(){
 var err error
 if len(os.Args)==7&&os.Args[1]=="--range-history"{err=runRangeHistory(os.Stdin,os.Stdout,os.Args[2:])
 }else if len(os.Args)==6&&os.Args[1]=="--evm-migration-boundary"{err=runEVMMigrationBoundary(os.Stdin,os.Stdout,os.Args[2],os.Args[3],os.Args[4],os.Args[5])
 }else if len(os.Args)==5&&(os.Args[1]=="--evm-candidate-receipt"||os.Args[1]=="--evm-native-monetary-receipt"){err=runEVMReceipt(os.Stdin,os.Stdout,os.Args[2],os.Args[3],os.Args[4],os.Args[1]=="--evm-native-monetary-receipt")
 }else if len(os.Args)==4&&(os.Args[1]=="--native-local"||os.Args[1]=="--native-four"){err=runNativeLocal(os.Stdin,os.Stdout,os.Args[2],os.Args[3],os.Args[1]=="--native-four")
 }else if len(os.Args)==4&&os.Args[1]=="--product-tx"{err=runProductTx(os.Stdin,os.Stdout,os.Args[2],os.Args[3])
 }else if len(os.Args)==3&&os.Args[1]=="--knowledge-tx"{err=runKnowledgeTx(os.Stdin,os.Stdout,os.Args[2])
 }else if len(os.Args)==10&&os.Args[1]=="--liquidity-admission"{err=runLiquidityAdmission(os.Stdin,os.Stdout,os.Args[2:])
 }else if len(os.Args)==8&&os.Args[1]=="--liquidity-state"{err=runLiquidityState(os.Stdin,os.Stdout,os.Args[2:])
 }else if len(os.Args)==9&&os.Args[1]=="--policy-head"{err=runPolicyHead(os.Stdin,os.Stdout,os.Args[2:])
 }else if len(os.Args)==9&&os.Args[1]=="--private-genome-head"{err=runPrivateHead(os.Stdin,os.Stdout,os.Args[2:])
 }else if len(os.Args)==10&&os.Args[1]=="--private-genome-state"{err=runPrivateState(os.Stdin,os.Stdout,os.Args[2:])
 }else if len(os.Args)==9&&os.Args[1]=="--knowledge-head"{err=runKnowledgeHead(os.Stdin,os.Stdout,os.Args[2:])
 }else if len(os.Args)==10&&os.Args[1]=="--knowledge-state"{err=runKnowledgeState(os.Stdin,os.Stdout,os.Args[2:])
 }else if len(os.Args)==7&&os.Args[1]=="--knowledge-anchor"{err=runKnowledgeAnchor(os.Stdin,os.Stdout,os.Args[2],os.Args[3],os.Args[4],os.Args[5],os.Args[6])
 }else if len(os.Args)==3&&os.Args[1]=="--adjacent"{err=runAdjacent(os.Stdin,os.Stdout,os.Args[2])
 }else if len(os.Args)==3&&os.Args[1]=="--range"{err=runRange(os.Stdin,os.Stdout,os.Args[2])
 }else if len(os.Args)==3&&os.Args[1]=="--single-tx"{err=runSingleTx(os.Stdin,os.Stdout,os.Args[2])
 }else if len(os.Args)==3&&os.Args[1]=="--paid-bank"{err=runPaidBank(os.Stdin,os.Stdout,os.Args[2])
 }else if len(os.Args)==3&&os.Args[1]=="--bank-key"{err=printBankKey(os.Stdout,os.Args[2])
 }else if len(os.Args)==3&&os.Args[1]=="--rarity-fund"{err=runRarityFund(os.Stdin,os.Stdout,os.Args[2])
 }else if len(os.Args)==3&&os.Args[1]=="--governance-burn"{err=runGovernanceBurn(os.Stdin,os.Stdout,os.Args[2])
 }else if len(os.Args)==3&&os.Args[1]=="--fund-roster"{err=runFundRoster(os.Stdin,os.Stdout,os.Args[2])
 }else if len(os.Args)==1{err=run(os.Stdin,os.Stdout)
 }else{err=fmt.Errorf("usage: checkpointverify --product-tx SUCCESSOR PLAN_PIN | --liquidity-admission SUCCESSOR NETWORK HEIGHT GENESIS_HASH POLICY_HASH ORDINAL ROSTER_HASH PRIOR_RISK_HASH | --liquidity-state SUCCESSOR NETWORK HEIGHT GENESIS_HASH POLICY_HASH ORDINAL | --evm-candidate-receipt|--evm-native-monetary-receipt GENESIS_FILE GENESIS_SHA256 TX_HASH | --evm-migration-boundary GENESIS_FILE GENESIS_SHA256 OWNER_HEX HEIGHT | --native-local|--native-four GENESIS_FILE GENESIS_SHA256 | [--adjacent|--range|--single-tx|--knowledge-tx|--paid-bank|--rarity-fund|--fund-roster|--governance-burn trusted-block-hash] or --bank-key address | --knowledge-anchor SUCCESSOR INDEX NETWORK GENESIS WINDOW | --knowledge-state SUCCESSOR NETWORK GENESIS AUTHORITY INDEX RECORD WINDOW INCLUDED_HEIGHT | --knowledge-head ANCHOR NETWORK GENESIS AUTHORITY AS_OF TRUST_SECONDS LAST_HEIGHT | --private-genome-state SUCCESSOR NETWORK GENESIS AUTHORITY COMMITMENT RECORD WINDOW INCLUDED_HEIGHT | --policy-head ANCHOR NETWORK GENESIS PRINCIPAL_HEX AS_OF TRUST_SECONDS LAST_HEIGHT | --private-genome-head ANCHOR NETWORK GENESIS AUTHORITY AS_OF TRUST_SECONDS LAST_HEIGHT")}
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
