package eligibility

import(
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"

 sdkmath "cosmossdk.io/math"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)
type BalanceReader interface{
 GetBalance(context.Context,sdk.AccAddress,string)sdk.Coin
}
// Recorder is a candidate for privileged SDK integration. Install only
// around the genuine signature/fee ante handler and successful post handler.
// No public receipt-writing message, RPC inference or automatic reward.
type Recorder struct{
 key *storetypes.KVStoreKey
 bank BalanceReader
 root,denom string
 start int64
}
func NewRecorder(key *storetypes.KVStoreKey,bank BalanceReader,root,denom string,start int64)(Recorder,error){
 if key==nil||bank==nil||!canonical(root,32)||sdk.ValidateDenom(denom)!=nil||start<1{return Recorder{},fmt.Errorf("receipt configuration")}
 return Recorder{key,bank,root,denom,start},nil
}
type pendingKey struct{}
type pendingTransfer struct{
 receipt Receipt
 from,to sdk.AccAddress
 amount,fee,beforeFrom,beforeTo sdkmath.Int
}
func(r Recorder) balance(ctx sdk.Context,a sdk.AccAddress)sdkmath.Int{
 return r.bank.GetBalance(ctx,a,r.denom).Amount
}
func(r Recorder) capture(ctx sdk.Context,tx sdk.Tx)(pendingTransfer,bool){
 var out pendingTransfer
 if ctx.ExecMode()!=sdk.ExecModeFinalize||ctx.BlockHeight()<r.start||len(ctx.HeaderHash())!=32||ctx.TxIndex()<0||
  ctx.TxIndex()>100000||len(ctx.TxBytes())==0||len(ctx.TxBytes())>1024*1024{return out,false}
 fee,ok:=tx.(sdk.FeeTx)
 if !ok||len(fee.FeeGranter())!=0||len(fee.GetFee())!=1||fee.GetFee()[0].Denom!=r.denom||fee.GetFee()[0].Amount.IsNil()||!fee.GetFee()[0].Amount.IsPositive(){return out,false}
 signed,ok:=tx.(authsigning.SigVerifiableTx);if !ok{return out,false}
 signers,err:=signed.GetSigners()
 if err!=nil||len(signers)!=1||len(signers[0])!=20||!bytes.Equal(signers[0],fee.FeePayer()){return out,false}
 msgs:=tx.GetMsgs();if len(msgs)!=1{return out,false}
 msg,ok:=msgs[0].(*banktypes.MsgSend)
 if !ok||len(msg.Amount)!=1||msg.Amount[0].Denom!=r.denom||msg.Amount[0].Amount.IsNil()||!msg.Amount[0].Amount.IsPositive(){return out,false}
 from,err:=sdk.AccAddressFromBech32(msg.FromAddress);if err!=nil||!bytes.Equal(from,signers[0]){return out,false}
 to,err:=sdk.AccAddressFromBech32(msg.ToAddress);if err!=nil||len(to)!=20||bytes.Equal(from,to){return out,false}
 ordinal:=uint64(ctx.BlockHeight()-r.start)+1
 h:=sha256.Sum256(ctx.TxBytes())
 rec:=Receipt{Fund:Fund{Chain:ctx.ChainID(),Root:r.root,BlockHash:hex.EncodeToString(ctx.HeaderHash()),Policy:rarity.PolicyV1,
  Height:uint64(ctx.BlockHeight()),Ordinal:ordinal,Slot:ordinal},
  TxHash:hex.EncodeToString(h[:]),Owner:hex.EncodeToString(from),TxIndex:uint64(ctx.TxIndex())}
 if _,err=rec.SignBytes();err!=nil{return out,false}
 return pendingTransfer{rec,from,to,msg.Amount[0].Amount,fee.GetFee()[0].Amount,r.balance(ctx,from),r.balance(ctx,to)},true
}
// Ante captures actual balances BEFORE the SDK's real ante handler, then
// checks the fee debit AFTER successful signature and fee verification.
// The per-transaction context carries the observation, not process memory.
func(r Recorder) Ante(next sdk.AnteHandler)sdk.AnteHandler{
 return func(ctx sdk.Context,tx sdk.Tx,simulate bool)(sdk.Context,error){
  if next==nil{return ctx,fmt.Errorf("missing original ante handler")}
  p,ok:=pendingTransfer{},false
  if !simulate{p,ok=r.capture(ctx,tx)}
  out,err:=next(ctx,tx,simulate)
  if err!=nil||!ok{return out,err}
  if !p.beforeFrom.Sub(r.balance(out,p.from)).Equal(p.fee)||!r.balance(out,p.to).Equal(p.beforeTo){return out,nil}
  return out.WithContext(context.WithValue(out.Context(),pendingKey{},p)),nil
 }
}
// Post records only successful transaction execution with the expected
// transfer debit/credit. Its state is committed by BaseApp only on success.
func(r Recorder) Post(ctx sdk.Context,_ sdk.Tx,simulate,success bool)(sdk.Context,error){
 if simulate||!success||ctx.ExecMode()!=sdk.ExecModeFinalize{return ctx,nil}
 p,ok:=ctx.Context().Value(pendingKey{}).(pendingTransfer)
 if !ok{return ctx,nil}
 h:=sha256.Sum256(ctx.TxBytes())
 if p.receipt.Fund.Height!=uint64(ctx.BlockHeight())||p.receipt.TxIndex!=uint64(ctx.TxIndex())||
 p.receipt.Fund.Chain!=ctx.ChainID()||p.receipt.Fund.BlockHash!=hex.EncodeToString(ctx.HeaderHash())||
 p.receipt.TxHash!=hex.EncodeToString(h[:]){return ctx,fmt.Errorf("receipt context mismatch")}
 if !p.beforeFrom.Sub(r.balance(ctx,p.from)).Equal(p.amount.Add(p.fee))||
 !r.balance(ctx,p.to).Sub(p.beforeTo).Equal(p.amount){return ctx,nil}
 observed:=Observed{Receipt:p.receipt,Code:0,PaidFee:p.fee,FeeDenom:r.denom,SingleAuthenticatedSigner:true}
 key:=ObservationKey(p.receipt.Fund.Height,p.receipt.TxIndex)
 store:=ctx.KVStore(r.key)
 if store.Has(key){return ctx,fmt.Errorf("duplicate execution observation")}
 raw,err:=json.Marshal(observed);if err!=nil{return ctx,err}
 store.Set(key,raw);return ctx,nil
}
func ObservationKey(height,index uint64)[]byte{
 return []byte(fmt.Sprintf("observed/v1/%020d/%020d",height,index))
}
func ReadObserved(ctx sdk.Context,key *storetypes.KVStoreKey,height,index uint64)(Observed,error){
 var o Observed
 if key==nil||height==0||ctx.BlockHeight()<1||height>uint64(ctx.BlockHeight())||index>100000{return o,fmt.Errorf("invalid observation query")}
 raw:=ctx.KVStore(key).Get(ObservationKey(height,index))
 if len(raw)==0||len(raw)>4096{return o,fmt.Errorf("observation missing or oversized")}
 if err:=json.Unmarshal(raw,&o);err!=nil{return o,err}
 if _,err:=o.Receipt.SignBytes();err!=nil{return o,err}
 if o.Receipt.Fund.Chain!=ctx.ChainID()||o.Receipt.Fund.Height!=height||o.Receipt.TxIndex!=index||
 o.Code!=0||!o.SingleAuthenticatedSigner||o.PaidFee.IsNil()||!o.PaidFee.IsPositive(){return o,fmt.Errorf("invalid stored observation")}
 return o,nil
}
type CommittedResolver struct{
 Context sdk.Context
 Key *storetypes.KVStoreKey
 ScoreOf func(sdk.Context,Fund)(uint32,error)
}
func(r CommittedResolver) Score(f Fund)(uint32,error){
 if r.ScoreOf==nil||r.Context.BlockHeight()<1||f.Chain!=r.Context.ChainID()||f.Height>=uint64(r.Context.BlockHeight()){return 0,fmt.Errorf("fund must be historical")}
 return r.ScoreOf(r.Context,f)
}
func(r CommittedResolver) Transaction(f Fund,index uint64)(Observed,error){
 if r.Context.BlockHeight()<1||f.Height>=uint64(r.Context.BlockHeight()){return Observed{},fmt.Errorf("fund must be historical")}
 o,err:=ReadObserved(r.Context,r.Key,f.Height,index)
 if err!=nil{return o,err}
 if o.Receipt.Fund!=f{return Observed{},fmt.Errorf("fund identity mismatch")}
 return o,nil
}
