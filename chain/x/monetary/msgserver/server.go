//go:build rarity_service

package msgserver

import(
 "bytes"
 "context"
 "encoding/hex"
 "fmt"

 sdkmath "cosmossdk.io/math"
 codectypes "github.com/cosmos/cosmos-sdk/codec/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/cosmos/cosmos-sdk/types/msgservice"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)
type Terms struct{
 Fund eligibility.Fund
 Minimum,Budget sdkmath.Int
 Expiry uint64
}
// Config is installed only by the app's privileged wiring. The SDK
// authenticates the signer declared in the protobuf descriptors. Direct
// invocation of this server outside SDK transaction routing is not an
// authentication mechanism.
type Config struct{
 Authority sdk.AccAddress
 Keeper func(sdk.Context)(keeper.Keeper,error)
 Terms func(sdk.Context,uint64)(Terms,error)
 Score func(sdk.Context,eligibility.Fund)(uint32,error)
}
type Server struct{cfg Config}
var _ MsgServer=Server{}

func RegisterInterfaces(reg codectypes.InterfaceRegistry){
 reg.RegisterImplementations((*sdk.Msg)(nil),&MsgRegisterRarityFund{},&MsgClaimRarity{})
 msgservice.RegisterMsgServiceDesc(reg,&_Msg_serviceDesc)
}
func NewServer(cfg Config)(Server,error){
 if len(cfg.Authority)!=20||cfg.Keeper==nil||cfg.Terms==nil||cfg.Score==nil{return Server{},fmt.Errorf("rarity service configuration")}
 cfg.Authority=sdk.AccAddress(bytes.Clone(cfg.Authority))
 return Server{cfg},nil
}
func account(value string)(sdk.AccAddress,error){
 a,err:=sdk.AccAddressFromBech32(value)
 if err!=nil||len(a)!=20||a.String()!=value{return nil,fmt.Errorf("noncanonical account")}
 return a,nil
}
func(s Server) RegisterRarityFund(c context.Context,m *MsgRegisterRarityFund)(*MsgRegisterRarityFundResponse,error){
 if m==nil||m.Slot==0||len(m.Receipts)==0||len(m.Receipts)>1000{return nil,fmt.Errorf("invalid registration")}
 authority,err:=account(m.Authority)
 if err!=nil||!bytes.Equal(authority,s.cfg.Authority){return nil,fmt.Errorf("unauthorized fund registration")}
 ctx:=sdk.UnwrapSDKContext(c)
 k,err:=s.cfg.Keeper(ctx);if err!=nil{return nil,err}
 terms,err:=s.cfg.Terms(ctx,m.Slot);if err!=nil{return nil,err}
 if terms.Fund.Slot!=m.Slot{return nil,fmt.Errorf("policy fund slot mismatch")}
 roster,err:=k.CompleteRarityReceipts(ctx,terms.Fund,terms.Minimum);if err!=nil{return nil,err}
 if len(roster)!=len(m.Receipts){return nil,fmt.Errorf("incomplete fund roster")}
 byIndex:=make(map[uint64]eligibility.Receipt,len(roster))
 for _,r:=range roster{byIndex[r.TxIndex]=r}
 claims:=make([]eligibility.Signed,0,len(roster))
 for _,r:=range m.Receipts{
  if r==nil||len(r.PublicKey)!=33||len(r.Signature)!=64{return nil,fmt.Errorf("invalid receipt signature encoding")}
  actual,ok:=byIndex[r.TxIndex];if !ok{return nil,fmt.Errorf("noncanonical or duplicate receipt")}
  delete(byIndex,r.TxIndex)
  claims=append(claims,eligibility.Signed{Receipt:actual,PublicKey:r.PublicKey,Signature:r.Signature})
 }
 if err=k.ReserveCompleteRarity(ctx,s.cfg.Score,terms.Fund,terms.Minimum,terms.Budget,terms.Expiry,claims);err!=nil{return nil,err}
 return &MsgRegisterRarityFundResponse{},nil
}
func(s Server) ClaimRarity(c context.Context,m *MsgClaimRarity)(*MsgClaimRarityResponse,error){
 if m==nil||m.Slot==0{return nil,fmt.Errorf("invalid claim")}
 owner,err:=account(m.Owner);if err!=nil{return nil,err}
 ctx:=sdk.UnwrapSDKContext(c)
 k,err:=s.cfg.Keeper(ctx);if err!=nil{return nil,err}
 // Amount and recipient are never chosen by the claimant. The signer
 // is the owner and the stored entitlement determines the payout.
 if err=k.ClaimRarity(ctx,m.Slot,hex.EncodeToString(owner));err!=nil{return nil,err}
 return &MsgClaimRarityResponse{},nil
}
