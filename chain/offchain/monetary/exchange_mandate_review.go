package monetary

import (
 "crypto/ed25519"
 "encoding/hex"
 "fmt"
 "math/big"
)

const ExchangeMandateSchema = "inpinity.exchange-mandate.review.v1"

// Reservation-only review. Venue identity and contract/custody evidence
// must be independently approved. No listing, transfer or trading authority.
type ExchangeVenue struct {
 ID, Kind, Destination, CounterDenom, AgreementHash, Ceiling string
}
type ExchangeMandatePolicy struct {
 Schema, RewardHash, RosterHash, ReserveFloor, Ceiling, PerTx string
 StartOrdinal uint64
 Venues []ExchangeVenue
}
type ExchangeMandate struct {
 PolicyHash, Venue, EvidenceHash, Units string
 Nonce, ValidFrom, Deadline uint64
}
type ExchangeReservation struct {
 Order ExchangeMandate
 Signatures []LiquidityObservationSignature
 AcceptedOrdinal uint64
}
type ExchangeReservationState struct {
 PolicyHash string
 Records []ExchangeReservation
}
type ExchangeReservationReview struct {
 Reserved, ProtectedUnreserved string
 NextNonce uint64
 TransferAuthorized, ProductionAuthorized bool
}

func ExchangeMandatePolicyPin(p ExchangeMandatePolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest)(string,error){
 gp,e:=GlobalRewardPolicyPin(g,v,base,routes)
 if e!=nil||p.Schema!=ExchangeMandateSchema||p.RewardHash!=gp||!liquidityHash.MatchString(p.RosterHash)||p.StartOrdinal==0||len(p.Venues)==0||len(p.Venues)>16{return "",fmt.Errorf("exchange policy identity")}
 floor,e:=budgetInt(p.ReserveFloor);if e!=nil||floor.Sign()==0{return "",fmt.Errorf("positive protected floor required")}
 ceiling,e:=budgetInt(p.Ceiling);if e!=nil||ceiling.Sign()==0{return "",fmt.Errorf("exchange ceiling")}
 per,e:=budgetInt(p.PerTx);if e!=nil||per.Sign()==0||per.Cmp(ceiling)>0{return "",fmt.Errorf("exchange transaction limit")}
 cap,e:=budgetInt(base.InitialCapacity);if e!=nil||budgetAdd(floor,ceiling).Cmp(cap)>0{return "",fmt.Errorf("exchange policy capacity")}
 denied:=map[string]bool{base.Identity.LPCustody:true}
 for _,route:=range routes{denied[route.Identity.LPCustody]=true}
 for i,x:=range p.Venues{
  n,e:=budgetInt(x.Ceiling)
  if e!=nil||n.Sign()==0||n.Cmp(ceiling)>0||!liquidityID.MatchString(x.ID)||(i>0&&p.Venues[i-1].ID>=x.ID)||(x.Kind!="dex"&&x.Kind!="cex")||
   !liquidityCustodyPattern.MatchString(x.Destination)||x.Destination=="0000000000000000000000000000000000000000"||denied[x.Destination]||!liquidityID.MatchString(x.CounterDenom)||x.CounterDenom==base.Identity.BaseDenom||!liquidityHash.MatchString(x.AgreementHash){
   return "",fmt.Errorf("invalid exchange venue")
  }
  denied[x.Destination]=true
 }
 return revenuePin(ExchangeMandateSchema+"/policy",p)
}
func NewExchangeReservationState(p ExchangeMandatePolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,expected string)(ExchangeReservationState,error){
 pin,e:=ExchangeMandatePolicyPin(p,g,v,base,routes)
 if e!=nil||pin!=expected{return ExchangeReservationState{},fmt.Errorf("exchange policy pin")}
 return ExchangeReservationState{PolicyHash:pin,Records:[]ExchangeReservation{}},nil
}

func ExchangeMandateBytes(o ExchangeMandate)([]byte,error){
 n,e:=budgetInt(o.Units)
 if e!=nil||n.Sign()==0||!liquidityHash.MatchString(o.PolicyHash)||!liquidityHash.MatchString(o.EvidenceHash)||!liquidityID.MatchString(o.Venue)||o.Nonce==0||o.Nonce==^uint64(0)||o.ValidFrom==0||o.Deadline<o.ValidFrom||o.Deadline-o.ValidFrom>100{return nil,fmt.Errorf("invalid exchange mandate")}
 return liquidityBytes(ExchangeMandateSchema+"/order\x00",o)
}
func verifyExchangeSignatures(raw []byte,roster LiquidityObservationRoster,sigs []LiquidityObservationSignature)error{
 if len(sigs)<roster.Threshold||len(sigs)>len(roster.Keys){return fmt.Errorf("exchange quorum")}
 allowed:=map[string]bool{}
 for _,k:=range roster.Keys{allowed[k]=true}
 for _,s:=range sigs{
  if !allowed[s.PublicKey]{return fmt.Errorf("unknown or duplicate exchange signer")}
  delete(allowed,s.PublicKey)
  key,_:=hex.DecodeString(s.PublicKey);sig,e:=hex.DecodeString(s.Signature)
  if e!=nil||len(sig)!=ed25519.SignatureSize||hex.EncodeToString(sig)!=s.Signature||!ed25519.Verify(ed25519.PublicKey(key),raw,sig){return fmt.Errorf("exchange signature")}
 }
 return nil
}

// Recheck the complete bounded reservation history and current funded
// protected balance. Past admission funding is not proven here. Expired
// orders retain their reservation; no cancellation or spending route.
// Current bank balance must still equal the existing no-withdrawal ledger.
func ReviewExchangeReservations(p ExchangeMandatePolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,expected string,roster LiquidityObservationRoster,s ExchangeReservationState,reward GlobalRewardState,funding LiquidityFundingState,bank LiquidityFundingBalances)(ExchangeReservationReview,error){
 var empty ExchangeReservationReview
 pin,e:=ExchangeMandatePolicyPin(p,g,v,base,routes)
 if e!=nil||pin!=expected||s.PolicyHash!=pin||len(s.Records)>1024{return empty,fmt.Errorf("exchange reservation identity")}
 rp,e:=LiquidityRosterPin(roster);if e!=nil||rp!=p.RosterHash{return empty,fmt.Errorf("exchange roster")}
 if e=validateGlobalReward(g,v,reward,p.RewardHash,base,funding);e!=nil{return empty,e}
 if e=ValidateLiquidityFundingRecovery(base.Budget,funding,base.InitialCapacity,reward.Ordinal,bank);e!=nil{return empty,e}
 protected,_:=budgetInt(reward.Protected);floor,_:=budgetInt(p.ReserveFloor)
 ceiling,_:=budgetInt(p.Ceiling);per,_:=budgetInt(p.PerTx)
 venues:=map[string]*big.Int{};used:=map[string]*big.Int{}
 for _,x:=range p.Venues{n,_:=budgetInt(x.Ceiling);venues[x.ID]=n;used[x.ID]=new(big.Int)}
 total:=new(big.Int);seen:=map[string]bool{}
 var last uint64
 for i,row:=range s.Records{
  o:=row.Order;raw,e:=ExchangeMandateBytes(o)
  if e!=nil||o.PolicyHash!=pin||o.Nonce!=uint64(i)+1||seen[o.EvidenceHash]||row.AcceptedOrdinal<p.StartOrdinal||row.AcceptedOrdinal<last||row.AcceptedOrdinal>reward.Ordinal||row.AcceptedOrdinal<o.ValidFrom||row.AcceptedOrdinal>o.Deadline{return empty,fmt.Errorf("exchange journal order or replay")}
  limit,ok:=venues[o.Venue];if !ok{return empty,fmt.Errorf("exchange venue not approved")}
  n,_:=budgetInt(o.Units)
  if n.Cmp(per)>0{return empty,fmt.Errorf("exchange per transaction limit")}
  if e=verifyExchangeSignatures(raw,roster,row.Signatures);e!=nil{return empty,e}
  used[o.Venue].Add(used[o.Venue],n);total.Add(total,n)
  if used[o.Venue].Cmp(limit)>0||total.Cmp(ceiling)>0{return empty,fmt.Errorf("exchange reservation ceiling")}
  seen[o.EvidenceHash]=true;last=row.AcceptedOrdinal
 }
 if total.Cmp(protected)>0||(total.Sign()>0&&budgetSub(protected,total).Cmp(floor)<0){return empty,fmt.Errorf("protected reserve floor")}
 return ExchangeReservationReview{Reserved:total.String(),ProtectedUnreserved:budgetSub(protected,total).String(),NextNonce:uint64(len(s.Records))+1},nil
}

// The host must persist the resulting state and independently authenticate
// funding and evidence. Replaying a replaced detached state is not prevented.
func ReserveExchangeMandate(p ExchangeMandatePolicy,g GlobalRewardPolicy,v VaultIncentivePolicy,base LiquidityPolicyManifest,routes []LiquidityPolicyManifest,expected string,roster LiquidityObservationRoster,s ExchangeReservationState,reward GlobalRewardState,funding LiquidityFundingState,bank LiquidityFundingBalances,o ExchangeMandate,sigs []LiquidityObservationSignature)(ExchangeReservationState,error){
 if _,e:=ReviewExchangeReservations(p,g,v,base,routes,expected,roster,s,reward,funding,bank);e!=nil{return s,e}
 if len(s.Records)>=1024{return s,fmt.Errorf("exchange diagnostic journal capacity")}
 next:=ExchangeReservationState{PolicyHash:s.PolicyHash,Records:append(append([]ExchangeReservation{},s.Records...),ExchangeReservation{o,append([]LiquidityObservationSignature{},sigs...),reward.Ordinal})}
 if _,e:=ReviewExchangeReservations(p,g,v,base,routes,expected,roster,next,reward,funding,bank);e!=nil{return s,e}
 return next,nil
}
