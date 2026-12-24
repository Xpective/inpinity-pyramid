package keeper

import (
 "testing"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
)

func TestGlobalExecutionPositionScope(t *testing.T){
 a:=Receipt{Funding:&LaunchFundingReceipt{Registration:&SignedRegistrationPosition{TxHash:operation(1),Height:3,TxIndex:0,MsgIndex:0}}}
 b:=Receipt{Lifecycle:&PublicLifecycleReceipt{Position:&SignedLifecyclePosition{TxHash:operation(1),Height:3,TxIndex:0,MsgIndex:1}}}
 g:=newGlobalExecutionPositions()
 require.NoError(t,g.observe(a));require.NoError(t,g.observe(b))
 require.Error(t,g.observe(a))
 for _,p:=range []SignedLifecyclePosition{
  {TxHash:operation(2),Height:3,TxIndex:0,MsgIndex:2},
  {TxHash:operation(1),Height:4,TxIndex:1,MsgIndex:3},
  {TxHash:operation(2),Height:3,TxIndex:0,MsgIndex:1},
 }{
  require.Error(t,g.observe(Receipt{Lifecycle:&PublicLifecycleReceipt{Position:&p}}))
 }
 require.NoError(t,g.observe(Receipt{}))
}
func TestProjectSupplyInventoryReconciliation(t *testing.T){
 report:=ProjectSupplyReport{Version:ProjectSupplyReportVersion,NativeDenom:"uinpi",NativeSupply:"100",Projects:[]ProjectSupplyRow{{Denom:denom,Supply:"50"}}}
 actual:=sdk.NewCoins(sdk.NewInt64Coin("uinpi",100),sdk.NewInt64Coin(denom,50))
 require.NoError(t,VerifyProjectSupplyInventory(report,actual))
 require.Error(t,VerifyProjectSupplyInventory(report,sdk.NewCoins(sdk.NewInt64Coin("uinpi",100))))
 require.Error(t,VerifyProjectSupplyInventory(report,actual.Add(sdk.NewInt64Coin("factory/"+report.Projects[0].Denom[8:48]+"/nova",1))))
 report.Projects=append(report.Projects,report.Projects[0]);require.Error(t,VerifyProjectSupplyInventory(report,actual))
}
