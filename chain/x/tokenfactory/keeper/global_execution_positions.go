package keeper

import "fmt"

// All observed signed registration and lifecycle positions share one
// global execution namespace, not one map per project. Host-only legacy
// receipts remain explicitly unpositioned. This does not prove inclusion.
type globalExecutionPositions struct {
 messages, blockMessages map[string]bool
 hashByBlockTx, blockTxByHash map[string]string
}
func newGlobalExecutionPositions()*globalExecutionPositions{
 return &globalExecutionPositions{map[string]bool{},map[string]bool{},map[string]string{},map[string]string{}}
}
func(g *globalExecutionPositions) observe(r Receipt)error{
 var hash string
 var height,tx,msg uint64
 if r.Funding!=nil&&r.Funding.Registration!=nil{
  p:=r.Funding.Registration;hash,height,tx,msg=p.TxHash,p.Height,p.TxIndex,p.MsgIndex
 }else if r.Lifecycle!=nil&&r.Lifecycle.Position!=nil{
  p:=r.Lifecycle.Position;hash,height,tx,msg=p.TxHash,p.Height,p.TxIndex,p.MsgIndex
 }else{return nil}
 blockTx:=fmt.Sprintf("%d/%d",height,tx)
 message:=fmt.Sprintf("%s/%d",hash,msg)
 blockMessage:=fmt.Sprintf("%s/%d",blockTx,msg)
 if g.messages[message]||g.blockMessages[blockMessage]{return fmt.Errorf("duplicate global signed message position")}
 if old,ok:=g.hashByBlockTx[blockTx];ok&&old!=hash{return fmt.Errorf("global block transaction hash mismatch")}
 if old,ok:=g.blockTxByHash[hash];ok&&old!=blockTx{return fmt.Errorf("global transaction position mismatch")}
 g.messages[message],g.blockMessages[blockMessage]=true,true
 g.hashByBlockTx[blockTx],g.blockTxByHash[hash]=hash,blockTx
 return nil
}
