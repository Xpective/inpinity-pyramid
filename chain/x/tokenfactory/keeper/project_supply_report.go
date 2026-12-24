package keeper

import (
 "encoding/hex"
 "fmt"
 "strings"

 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

const ProjectSupplyReportVersion="inpinity.project-supply-report.fixture.v1"

// Explorer-ready read model. All quantities are decimal base-unit strings.
// Status for legacy claim rows is deliberately unknown rather than invented.
// No production authority, finality proof, price or holder inventory implied.
type ProjectSupplyRow struct{
 Project,Denom,Owner,Origin,Status,RegistrationOperation string
 Cap,GrossMinted,Burned,Supply string
 Decimals uint8
 MintClosed bool
 LifecycleSequence uint64
 Registration *SignedRegistrationPosition `json:",omitempty"`
 HistoricalCitizen *CitizenAdmission `json:",omitempty"`
}
type ProjectSupplyReport struct{
 Version,ChainID,NativeDenom,NativeSupply string
 Height int64
 At int64
 Projects []ProjectSupplyRow
 ProductionAuthorized bool
}

// Reads the independently reconciled existing registry, factory receipts,
// current bank supply and historical custody. No new ledger or write path.
func(k Keeper) ReviewProjectSupply(ctx sdk.Context,source creator.Store)(ProjectSupplyReport,error){
 snapshot,e:=k.auditPublicSnapshot(ctx,source);if e!=nil{return ProjectSupplyReport{},e}
 out:=ProjectSupplyReport{Version:ProjectSupplyReportVersion,ChainID:k.chainID,NativeDenom:lock.NativeDenom,
  NativeSupply:k.supply(ctx,lock.NativeDenom).String(),Height:ctx.BlockHeight(),At:ctx.BlockTime().Unix(),Projects:[]ProjectSupplyRow{}}
 for _,launch:=range snapshot.launches{
  s,r:=launch.State,launch.State.Record
  row:=ProjectSupplyRow{Project:s.Project,Denom:r.Denom,Owner:r.Creator,Origin:"pyramid",Status:"unknown",
   RegistrationOperation:launch.Registration.Operation,Cap:r.Cap,GrossMinted:r.GrossMinted,Burned:r.Burned,
   Supply:k.supply(ctx,r.Denom).String(),Decimals:r.Decimals,MintClosed:r.MintClosed}
  if s.Schema==PublicSchema{
   row.Origin="public";row.Status="active"
   if s.Lifecycle!=nil{row.Status=s.Lifecycle.Status;row.LifecycleSequence=s.Lifecycle.Sequence}
  }
  if p:=launch.Registration.Funding;p!=nil{row.Registration=p.Registration;row.HistoricalCitizen=p.Citizen}
  out.Projects=append(out.Projects,row)
 }
 return out,nil
}

// Reconcile independently enumerated bank supply from the SAME committed
// snapshot against the report. Does not itself authenticate that inventory,
// establish account balance sums, or prove that arbitrary nonfactory
// denoms belong to this factory. Zero-supply registered projects are valid.
func VerifyProjectSupplyInventory(report ProjectSupplyReport,inventory sdk.Coins)error{
 if report.Version!=ProjectSupplyReportVersion||report.ProductionAuthorized||report.NativeDenom!=lock.NativeDenom||
  !inventory.IsValid()||inventory.AmountOf(report.NativeDenom).String()!=report.NativeSupply{
  return fmt.Errorf("project supply inventory context mismatch")
 }
 expected:=map[string]string{}
 for _,row:=range report.Projects{
  if !strings.HasPrefix(row.Denom,"factory/"){return fmt.Errorf("invalid project inventory denomination")}
  if _,ok:=expected[row.Denom];ok{return fmt.Errorf("duplicate project inventory denomination")}
  expected[row.Denom]=row.Supply
  if inventory.AmountOf(row.Denom).String()!=row.Supply{return fmt.Errorf("project bank supply mismatch")}
 }
 for _,coin:=range inventory{
  if strings.HasPrefix(coin.Denom,"factory/"){
   if _,ok:=expected[coin.Denom];!ok{return fmt.Errorf("unregistered factory bank denomination")}
  }
 }
 return nil
}

// Preliminary bank backing observation for the future native pool adapter.
// Candidate account is host-supplied, NOT a proven pool or LP custody.
// This grants no seed budget, lock, swap, price or settlement authority.
type ProjectLiquidityBacking struct{
 ChainID,ProjectDenom,NativeDenom,CandidateAccount string
 ProjectReserve,NativeReserve,ProjectSupply,NativeSupply string
 Height int64
 PoolIdentityVerified,LPCustodyVerified,ExecutionAuthorized bool
}
func(k Keeper) ReviewProjectLiquidityBacking(ctx sdk.Context,source creator.Store,denom string,account sdk.AccAddress,expectedProject,expectedNative string)(ProjectLiquidityBacking,error){
 var empty ProjectLiquidityBacking
 if len(account)!=20||account.Equals(authtypes.NewModuleAddress(ModuleName)){return empty,fmt.Errorf("invalid candidate reserve account")}
 report,e:=k.ReviewProjectSupply(ctx,source);if e!=nil{return empty,e}
 for _,row:=range report.Projects{
  if row.Denom!=denom{continue}
  if row.Origin!="public"||row.Status!="active"||row.Registration==nil||row.Owner==hex.EncodeToString(account){
   return empty,fmt.Errorf("active signed public project and separate candidate account required")
  }
  project,native:=k.bank.GetBalance(ctx,account,denom).Amount,k.bank.GetBalance(ctx,account,lock.NativeDenom).Amount
  if !project.IsPositive()||!native.IsPositive()||project.String()!=expectedProject||native.String()!=expectedNative||
   project.GT(k.supply(ctx,denom))||native.GT(k.supply(ctx,lock.NativeDenom)){
   return empty,fmt.Errorf("candidate pool bank reserve mismatch")
  }
  return ProjectLiquidityBacking{ChainID:k.chainID,ProjectDenom:denom,NativeDenom:lock.NativeDenom,
   CandidateAccount:hex.EncodeToString(account),ProjectReserve:project.String(),NativeReserve:native.String(),
   ProjectSupply:row.Supply,NativeSupply:report.NativeSupply,Height:report.Height},nil
 }
 return empty,fmt.Errorf("registered project required")
}
