package app

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"

 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 pyramid "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

// validateNativeReviewGenesis runs before the SDK module version map is
// written. It is an additional narrow fresh-genesis guard, not a general
// Genesis export/import contract, a supply allocation approval, or a Merkle freeze.
func(a *App) validateNativeReviewGenesis(req *abci.RequestInitChain)error{
 if a.nativeRelease==nil||req==nil||req.ChainId!=a.nativeRelease.network||req.InitialHeight!=1||
  len(req.AppStateBytes)==0||len(req.AppStateBytes)>64*1024*1024{
  return fmt.Errorf("native review requires fresh chain identity and height 1")
 }
 if sdk.DefaultBondDenom!="uinpi"||sdk.DefaultPowerReduction.String()!="1000000000000000000"{
  return fmt.Errorf("native review units mismatch")
 }
 if a.nativeRelease.genesisPin!=""{
  sum:=sha256.Sum256(req.AppStateBytes)
  if hex.EncodeToString(sum[:])!=a.nativeRelease.genesisPin{return fmt.Errorf("native genesis pin mismatch")}
 }
 var state GenesisState
 if err:=json.Unmarshal(req.AppStateBytes,&state);err!=nil{return err}
 if _,exists:=state[money.ModuleName];exists{return fmt.Errorf("native monetary import not supported")}
 decode:=func(name string,msg interface{Reset();String()string;ProtoMessage()})error{
  raw,ok:=state[name];if !ok||len(raw)==0{return fmt.Errorf("missing native genesis module: %s",name)}
  return a.AppCodec().UnmarshalJSON(raw,msg)
 }
 var p pyramid.GenesisState
 if err:=decode("pyramid",&p);err!=nil{return err}
 if p.GenesisCompleteRows!=1000||p.GenesisSlotCount!=1000000||hex.EncodeToString(p.GenesisSlotRoot)!=money.GenesisRoot{
  return fmt.Errorf("native review genesis root or geometry mismatch")
 }
 if _,err:=pyramid.ValidateGenesisState(&p);err!=nil{return err}
 var staking stakingtypes.GenesisState
 if err:=decode(stakingtypes.ModuleName,&staking);err!=nil{return err}
 var mint minttypes.GenesisState
 if err:=decode(minttypes.ModuleName,&mint);err!=nil{return err}
 if staking.Params.BondDenom!="uinpi"||mint.Params.MintDenom!="uinpi"{
  return fmt.Errorf("native genesis denomination mismatch")
 }
 var bank banktypes.GenesisState
 if err:=decode(banktypes.ModuleName,&bank);err!=nil{return err}
 if err:=bank.Validate();err!=nil{return err}
 reserve:=map[string]bool{}
 for name:=range money.PermissionPlan(){reserve[authtypes.NewModuleAddress(name).String()]=true}
 reserve[authtypes.NewModuleAddress("mint").String()]=true
 // Detached Genesis custody accounts must never enter the existing
 // startup profile, even if supplied as ordinary base accounts.
 custody:=map[string]bool{}
 for _,name:=range genesisReviewReserveNames(){
  addr:=authtypes.NewModuleAddress(name).String()
  reserve[addr]=true;custody[addr]=true
 }
 var auth authtypes.GenesisState
 if err:=decode("auth",&auth);err!=nil{return err}
 accounts,err:=authtypes.UnpackAccounts(auth.Accounts);if err!=nil{return err}
 for _,acc:=range accounts{
  if custody[acc.GetAddress().String()]{return fmt.Errorf("detached Genesis custody account not enabled")}
 }
 capInt,err:=monetary.Parse("100000000000");if err!=nil{return err}
 cap:=sdkmath.NewIntFromBigInt(capInt)
 total:=sdkmath.ZeroInt()
 for _,balance:=range bank.Balances{
  if reserve[balance.Address]&&!balance.Coins.Empty(){return fmt.Errorf("native initial reserve must be empty")}
  for _,c:=range balance.Coins{
   if c.Denom!="uinpi"||c.Amount.GT(cap.Sub(total)){return fmt.Errorf("native genesis coin or cap mismatch")}
   total=total.Add(c.Amount)
  }
 }
 if !total.IsPositive(){return fmt.Errorf("native genesis supply is empty")}
 return nil
}
