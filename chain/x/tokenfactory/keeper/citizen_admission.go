package keeper

import (
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "reflect"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
)

const CitizenAdmissionVersion="inpinity.tokenfactory.citizen-admission.fixture.v1"

// Historic observation at registration, not current eligibility or a
// standalone bank/consensus inclusion proof. Older receipts stay unchanged.
type CitizenAdmission struct{
 Version,Owner,VaultUnits string
 At int64
 PriorLaunches uint64
 History lock.History
}

func validateCitizenObservation(p CitizenAdmission)error{
 if p.Version!=CitizenAdmissionVersion||p.PriorLaunches==0||p.PriorLaunches>LaunchIndexLimit||
  p.Owner!=p.History.Owner||len(p.History.Events)>lock.NativeHistoryLimit||
  len(p.VaultUnits)==0||len(p.VaultUnits)>78{return fmt.Errorf("invalid citizen admission")}
 n,ok:=sdkmath.NewIntFromString(p.VaultUnits)
 if !ok||n.String()!=p.VaultUnits||n.LT(escrow.NativeDeposit().Amount){return fmt.Errorf("invalid historical citizen coverage")}
 // Reconstruct the existing fixed native history encoding, including
 // alternating deposits/refunds and maturity checks, not a second rule.
 raw:=[]byte{}
 for _,event:=range p.History.Events{
  if event.At<=0{return fmt.Errorf("invalid historical citizen time")}
  raw=binary.BigEndian.AppendUint64(raw,uint64(event.At))
 }
 history,b,e:=lock.NativeHistory(p.Owner,raw,p.At)
 if e!=nil{return e}
 if !reflect.DeepEqual(history,p.History)||!b.Eligible{return fmt.Errorf("historical citizen not mature")}
 return nil
}

func(k Keeper) captureCitizenAdmission(ctx sdk.Context,actor sdk.AccAddress,prior uint64,history lock.History)(*CitizenAdmission,error){
 // history came directly from current native escrow Eligible in this
 // same review. The bank port is the existing trusted fixture bank.
 p:=CitizenAdmission{Version:CitizenAdmissionVersion,Owner:hex.EncodeToString(actor),
  VaultUnits:k.bank.GetBalance(ctx,escrow.NativeVault(actor),lock.NativeDenom).Amount.String(),
  At:ctx.BlockTime().Unix(),PriorLaunches:prior,History:history}
 if e:=validateCitizenObservation(p);e!=nil{return nil,e}
 return &p,nil
}

func validateCitizenAdmission(s State,r Receipt)error{
 if s.Schema!=PublicSchema||r.Funding==nil||r.Funding.Citizen==nil||r.Action!="register"{
  return fmt.Errorf("invalid citizen registration receipt")
 }
 p:=*r.Funding.Citizen
 if p.Owner!=r.Actor||p.Owner!=s.Record.Creator{return fmt.Errorf("citizen admission owner mismatch")}
 return validateCitizenObservation(p)
}
