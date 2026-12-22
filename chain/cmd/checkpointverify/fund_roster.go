package main

import(
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"

 sdkmath "cosmossdk.io/math"
 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/cometbft/cometbft/types"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rangestore"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)

type rosterEvidence struct{
 Headers evidence
 Txs [][]byte
 Receipts []json.RawMessage
}
// Strict fixture scope: all transactions in the block must be supported
// successful native sends and carry a committed execution receipt.
// Unsupported/failed transaction cases deliberately fail closed.
// Completeness is relative to the signed successor anchor and this
// narrow block shape; not a general nonmembership or range proof.
func runFundRoster(in io.Reader,out io.Writer,expected string)error{
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("roster evidence size")}
 var e rosterEvidence
 if err=json.Unmarshal(raw,&e);err!=nil{return err}
 if len(e.Txs)<1||len(e.Txs)>1000||len(e.Receipts)!=len(e.Txs){return fmt.Errorf("incomplete transaction roster")}
 v,err:=verify(e.Headers);if err!=nil{return err}
 if v.Height!=109||v.FollowingBlock!=expected||len(v.Rows)!=1||len(v.Rows[0].Codes)!=len(e.Txs){return fmt.Errorf("fixture roster anchor or count")}
 txs:=make(types.Txs,len(e.Txs))
 for i,tx:=range e.Txs{
  if len(tx)==0||len(tx)>1024*1024||v.Rows[0].Codes[i]!=0{return fmt.Errorf("unsupported transaction")}
  txs[i]=types.Tx(tx)
 }
 if hx(txs.Hash())!=v.Rows[0].DataHash{return fmt.Errorf("complete transaction data hash mismatch")}
 root,err:=hex.DecodeString(v.AppHash);if err!=nil{return err}
 fund:=eligibility.Fund{Chain:v.Network,Root:keeper.GenesisRoot,BlockHash:v.Block,Policy:rarity.PolicyV1,Height:109,Ordinal:108,Slot:108}
 seenOwners,seenTx:=map[string]bool{},map[string]bool{}
 roster:=[]eligibility.Receipt{}
 min:=sdkmath.NewInt(10000000000000000)
 for i,tx:=range e.Txs{
  transfer,err:=decodeNativeSend(tx);if err!=nil{return err}
  hash:=sha256.Sum256(tx)
  want:=eligibility.Receipt{Fund:fund,Owner:hx(transfer.From),TxHash:hx(hash[:]),TxIndex:uint64(i)}
  if seenTx[want.TxHash]{return fmt.Errorf("duplicate tx")};seenTx[want.TxHash]=true
  var value rangestore.StateValue
  if err=cmtjson.Unmarshal(e.Receipts[i],&value);err!=nil{return err}
  if err=verifyKV(root,"p0_native_network_fixture",eligibility.ObservationKey(109,uint64(i)),value,4096);err!=nil{return err}
  var o eligibility.Observed
  if err=json.Unmarshal(value.Value,&o);err!=nil{return err}
  if o.Receipt!=want||o.Code!=0||!o.SingleAuthenticatedSigner||o.FeeDenom!=nativeDenom||
   o.PaidFee.IsNil()||!o.PaidFee.Equal(transfer.Fee){return fmt.Errorf("receipt does not match executed transaction")}
  if o.PaidFee.LT(min)||seenOwners[want.Owner]{continue}
  seenOwners[want.Owner]=true;roster=append(roster,want)
 }
 if len(roster)==0{return fmt.Errorf("no eligible participant")}
 return json.NewEncoder(out).Encode(map[string]any{"schema":"inpinity.fund-roster-proof.study.v1",
  "fund":fund,"following_block":expected,"app_hash":v.AppHash,"transaction_count":len(txs),
  "roster":roster,"all_transactions_and_receipts_verified_relative_to_anchor":true,
  "scope":"successful_supported_native_sends_only","independent_chain_trust":false,"production_authorized":false})
}
