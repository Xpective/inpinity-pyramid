package eligibility

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
)
// TransferObservation is restricted to a successful single-transaction
// block containing a single MsgSend. Balances must come from trusted
// committed snapshots; this function does not authenticate those snapshots.
type TransferObservation struct{
 SenderBefore,SenderAfter,RecipientBefore,RecipientAfter sdkmath.Int
 Code uint32
 TransactionCount int
}
func ObserveBankSend(decode sdk.TxDecoder,raw []byte,fund Fund,denom string,v TransferObservation)(Observed,error){
 fail:=func()(Observed,error){return Observed{},fmt.Errorf("unsupported or unreconciled paid transfer")}
 if decode==nil||len(raw)==0||len(raw)>1024*1024||v.Code!=0||v.TransactionCount!=1{return fail()}
 tx,err:=decode(raw);if err!=nil{return fail()}
 fee,ok:=tx.(sdk.FeeTx);if !ok||len(fee.FeeGranter())!=0||len(fee.GetFee())!=1||fee.GetFee()[0].Denom!=denom||!fee.GetFee()[0].Amount.IsPositive(){return fail()}
 signed,ok:=tx.(authsigning.SigVerifiableTx);if !ok{return fail()}
 signers,err:=signed.GetSigners();if err!=nil||len(signers)!=1||len(signers[0])!=20||!bytes.Equal(signers[0],fee.FeePayer()){return fail()}
 msgs:=tx.GetMsgs();if len(msgs)!=1{return fail()}
 msg,ok:=msgs[0].(*banktypes.MsgSend);if !ok||len(msg.Amount)!=1||msg.Amount[0].Denom!=denom||!msg.Amount[0].Amount.IsPositive(){return fail()}
 from,err:=sdk.AccAddressFromBech32(msg.FromAddress);if err!=nil||!bytes.Equal(from,signers[0]){return fail()}
 to,err:=sdk.AccAddressFromBech32(msg.ToAddress);if err!=nil||bytes.Equal(from,to){return fail()}
 for _,n:=range []sdkmath.Int{v.SenderBefore,v.SenderAfter,v.RecipientBefore,v.RecipientAfter}{if n.IsNil()||n.IsNegative(){return fail()}}
 paid:=fee.GetFee()[0].Amount
 transfer:=msg.Amount[0].Amount
 if !v.SenderBefore.Sub(v.SenderAfter).Equal(transfer.Add(paid))||!v.RecipientAfter.Sub(v.RecipientBefore).Equal(transfer){return fail()}
 h:=sha256.Sum256(raw)
 rec:=Receipt{Fund:fund,TxHash:hex.EncodeToString(h[:]),Owner:hex.EncodeToString(from),TxIndex:0}
 if _,err=rec.SignBytes();err!=nil{return fail()}
 return Observed{Receipt:rec,Code:0,PaidFee:paid,FeeDenom:denom,SingleAuthenticatedSigner:true},nil
}
