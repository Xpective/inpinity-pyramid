package keeper

import "fmt"

const SignedLifecyclePositionVersion="inpinity.tokenfactory.signed-lifecycle-position.fixture.v1"

// Optional observation derived from the ante-authenticated Finalize
// context, never a message parameter. The original intent pin identifies
// the registration and genesis. Not a standalone inclusion proof.
type SignedLifecyclePosition struct{
 Version,ChainID,TxHash,Actor,IntentPin string
 Height,TxIndex,MsgIndex uint64
}

func validateSignedLifecyclePosition(r Receipt)error{
 if r.Lifecycle==nil||r.Lifecycle.Position==nil{return fmt.Errorf("missing signed lifecycle position")}
 p:=r.Lifecycle.Position
 id,e:=SignedLifecycleOperationID(p.ChainID,p.TxHash,p.MsgIndex)
 if e!=nil||id!=r.Operation||p.Version!=SignedLifecyclePositionVersion||p.ChainID!=r.ChainID||
  p.Actor!=r.Actor||r.Height<=0||p.Height!=uint64(r.Height)||p.TxIndex>uint64(1<<63-1)||
  !operationPattern.MatchString(p.IntentPin){return fmt.Errorf("signed lifecycle position mismatch")}
 return nil
}
