package keeper

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "strings"

 sdk "github.com/cosmos/cosmos-sdk/types"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

// SignedLifecycleOperationID is a domain-separated operation reference
// over the actual SDK transaction hash and message index. It does not
// prove inclusion or independently authenticate a detached transaction.
func SignedLifecycleOperationID(chainID,txHash string,msgIndex uint64)(string,error){
 if chainID==""||len(chainID)>128||!operationPattern.MatchString(txHash)||txHash==strings.Repeat("0",64)||msgIndex>uint64(1<<63-1){
  return "",fmt.Errorf("invalid signed lifecycle operation identity")
 }
 return launchIndexHash("inpinity.tokenfactory.signed-lifecycle-operation.fixture.v1",struct{
  ChainID,TxHash string
  MsgIndex uint64
 }{chainID,txHash,msgIndex})
}

// Test-only ante-authenticated status/closure adapter. Supply-changing
// actions stay explicitly disabled until a private real BankKeeper
// permission profile and its integration regression have passed.
func(k Keeper) ExecuteSignedPublicStatusFixture(ctx sdk.Context,source creator.Store,actor sdk.AccAddress,denom,action,units string)(Receipt,error){
 return k.executeSignedPublicFixture(ctx,source,actor,denom,action,units,false)
}

// ExecuteSignedPublicSupplyFixture is a trusted host-only adapter for
// the private actual BankKeeper test profile. The host must install
// its independently scoped bank; no user-controlled capability flag.
func(k Keeper) ExecuteSignedPublicSupplyFixture(ctx sdk.Context,source creator.Store,actor sdk.AccAddress,denom,action,units string)(Receipt,error){
 return k.executeSignedPublicFixture(ctx,source,actor,denom,action,units,true)
}

func(k Keeper) executeSignedPublicFixture(ctx sdk.Context,source creator.Store,actor sdk.AccAddress,denom,action,units string,supplyEnabled bool)(Receipt,error){
 if e:=k.checkContext(ctx);e!=nil{return Receipt{},e}
 if ctx.ExecMode()!=sdk.ExecModeFinalize||ctx.TxIndex()<0||ctx.MsgIndex()<0||len(ctx.TxBytes())==0||len(actor)!=20{
  return Receipt{},fmt.Errorf("invalid signed lifecycle context")
 }
 switch action{
 case "pause","resume","close","archive":
 case "mint","burn":if !supplyEnabled{return Receipt{},fmt.Errorf("signed public supply changes disabled")}
 default:return Receipt{},fmt.Errorf("unknown signed public lifecycle action")
 }
 hash:=sha256.Sum256(ctx.TxBytes())
 id,e:=SignedLifecycleOperationID(ctx.ChainID(),hex.EncodeToString(hash[:]),uint64(ctx.MsgIndex()));if e!=nil{return Receipt{},e}
 position:=SignedLifecyclePosition{Version:SignedLifecyclePositionVersion,ChainID:ctx.ChainID(),TxHash:hex.EncodeToString(hash[:]),
  Actor:hex.EncodeToString(actor),Height:uint64(ctx.BlockHeight()),TxIndex:uint64(ctx.TxIndex()),MsgIndex:uint64(ctx.MsgIndex())}
 return k.executePublicFixture(ctx,source,actor,id,denom,action,units,&position)
}
