package app

import(
 "encoding/hex"
 "encoding/json"
 "fmt"
 "slices"

 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmttypes "github.com/cometbft/cometbft/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

type NativeGenesisAccountReview struct {
 Schema string `json:"schema"`
 GenesisSHA256 string `json:"genesis_sha256"`
 Network string `json:"network"`
 Supply string `json:"supply_units"`
 Bonded string `json:"bonded_units"`
 Liquid string `json:"nonbonded_balance_units"`
 Accounts int `json:"auth_accounts"`
 Balances int `json:"balance_accounts"`
 Validators int `json:"validators"`
 Delegations int `json:"delegations"`
 Power string `json:"total_power"`
 DirectBondedProfile bool `json:"direct_bonded_profile"`
 ProductionAuthorized bool `json:"production_authorized"`
}

// Review only the direct-bonded, non-exported fresh Genesis profile.
// No general gentx, vesting, unbonding, governance or export validation.
// Missing module accounts may be initialized by the SDK, but every
// declared module account must exactly match the actual native profile.
func(a *App) nativeGenesisAccounts(state GenesisState,expected []cmttypes.GenesisValidator)(NativeGenesisAccountReview,error){
 return a.nativeGenesisAccountsReview(state,expected,false)
}

// The additional custody account types are recognized only for detached
// inspection. They are NOT installed in the native release profile.
func(a *App) nativeGenesisAccountsReview(state GenesisState,expected []cmttypes.GenesisValidator,custody bool)(NativeGenesisAccountReview,error){
 var out NativeGenesisAccountReview
 fail:=func(s string)(NativeGenesisAccountReview,error){return out,fmt.Errorf("native account reconciliation: %s",s)}
 if a.nativeRelease==nil{return fail("native profile required")}
 var auth authtypes.GenesisState
 var bank banktypes.GenesisState
 var staking stakingtypes.GenesisState
 if err:=a.AppCodec().UnmarshalJSON(state["auth"],&auth);err!=nil{return out,err}
 if err:=a.AppCodec().UnmarshalJSON(state["bank"],&bank);err!=nil{return out,err}
 if err:=a.AppCodec().UnmarshalJSON(state["staking"],&staking);err!=nil{return out,err}
 if err:=authtypes.ValidateGenesis(auth);err!=nil{return out,err}
 if err:=bank.Validate();err!=nil{return out,err}
 var genutil struct{Txs []json.RawMessage `json:"gen_txs"`}
 if raw,ok:=state["genutil"];!ok||json.Unmarshal(raw,&genutil)!=nil||len(genutil.Txs)!=0{return fail("direct Genesis must not contain gentxs")}
 if staking.Exported||len(staking.UnbondingDelegations)!=0||len(staking.Redelegations)!=0||
  len(staking.PendingConsensusKeyRotations)!=0||len(staking.ConsensusKeyRotationHistory)!=0||
  len(staking.Validators)==0||len(staking.Validators)>4{return fail("fresh bonded validator inventory required")}
 names:=map[string][]string{};moduleAddresses:=map[string]string{}
 for _,p:=range a.nativeRelease.permissions{
  names[p.Account]=p.Permissions;moduleAddresses[authtypes.NewModuleAddress(p.Account).String()]=p.Account
 }
 for _,name:=range genesisReviewReserveNames(){
  addr:=authtypes.NewModuleAddress(name).String()
  if _,ok:=moduleAddresses[addr];ok{return fail("review custody address collision")}
  moduleAddresses[addr]=name
  if custody{names[name]=nil}
 }
 accounts,err:=authtypes.UnpackAccounts(auth.Accounts);if err!=nil{return out,err}
 owners:=map[string]bool{}
 for _,acc:=range accounts{
  addr:=acc.GetAddress().String()
  decoded,err:=sdk.AccAddressFromBech32(addr)
  if err!=nil||len(decoded)!=20||owners[addr]||acc.GetSequence()!=0{return fail("invalid or repeated fresh account")}
  switch v:=acc.(type){
  case *authtypes.ModuleAccount:
   want,ok:=names[v.Name]
   if !ok||moduleAddresses[addr]!=v.Name||v.GetPubKey()!=nil||!slices.Equal(sortedCandidatePermissions(want),sortedCandidatePermissions(v.GetPermissions())){
    return fail("declared module account permission or address mismatch")
   }
  case *authtypes.BaseAccount:
   if _,reserved:=moduleAddresses[addr];reserved{return fail("base account occupies module address")}
   if v.Address!=addr{return fail("noncanonical base account address")}
  default:return fail("unsupported account kind in direct-bonded profile")
  }
  owners[addr]=true
 }
 totals:=sdkmath.ZeroInt();balances:=map[string]sdkmath.Int{}
 for _,row:=range bank.Balances{
  addr,err:=sdk.AccAddressFromBech32(row.Address)
  if err!=nil||len(addr)!=20||addr.String()!=row.Address{return fail("invalid balance address")}
  if _,ok:=balances[row.Address];ok{return fail("duplicate balance account")}
  _,module:=moduleAddresses[row.Address]
  if !module&&!owners[row.Address]{return fail("balance missing auth account")}
  if len(row.Coins)!=1||row.Coins[0].Denom!="uinpi"||row.Coins[0].Amount.IsNil()||!row.Coins[0].Amount.IsPositive(){return fail("invalid native balance")}
  n:=row.Coins[0].Amount
  // Only the bonded pool may hold funds at initial height in this
  // deliberately narrow candidate profile.
  if module&&moduleAddresses[row.Address]!=stakingtypes.BondedPoolName{
   if !custody||!genesisReviewReserveName(moduleAddresses[row.Address])||!owners[row.Address]{return fail("unexpected initial module balance")}
  }
  next,err:=totals.SafeAdd(n);if err!=nil{return fail("bank balance total overflow")}
  totals=next;balances[row.Address]=n
 }
 cap:=sdkmath.NewInt(100000000000).Mul(sdk.DefaultPowerReduction)
 if !totals.IsPositive()||totals.GT(cap){return fail("supply cap")}
 if !bank.Supply.Empty()&&!bank.Supply.Equal(sdk.NewCoins(sdk.NewCoin("uinpi",totals))){return fail("declared bank supply mismatch")}
 bonded:=sdkmath.ZeroInt();power:=int64(0);shares:=map[string]sdkmath.LegacyDec{};consensus:=map[string]int64{}
 for _,v:=range staking.Validators{
  addr,err:=sdk.ValAddressFromBech32(v.OperatorAddress)
  if err!=nil||len(addr)!=20||addr.String()!=v.OperatorAddress{return fail("validator operator address")}
  if _,ok:=shares[v.OperatorAddress];ok{return fail("duplicate validator operator")}
  if v.Status!=stakingtypes.Bonded||v.Jailed||v.Tokens.IsNil()||!v.Tokens.IsPositive()||v.Tokens.GT(totals)||
   v.DelegatorShares.IsNil()||!v.DelegatorShares.IsPositive(){return fail("invalid bonded validator")}
  pk,err:=v.ConsPubKey();if err!=nil{return out,err}
  if pk.Type()!="ed25519"||len(pk.Bytes())!=32{return fail("unsupported consensus key")}
  ca:=hex.EncodeToString(pk.Address());if _,ok:=consensus[ca];ok{return fail("duplicate consensus key")}
  n:=v.ConsensusPower(sdk.DefaultPowerReduction);if n<=0{return fail("zero validator power")}
  consensus[ca]=n;power+=n;bonded=bonded.Add(v.Tokens);shares[v.OperatorAddress]=sdkmath.LegacyZeroDec()
 }
 seen:=map[string]bool{}
 for _,v:=range staking.Delegations{
  sum,ok:=shares[v.ValidatorAddress];key:=v.DelegatorAddress+"/"+v.ValidatorAddress
  _,module:=moduleAddresses[v.DelegatorAddress]
  if !ok||module||!owners[v.DelegatorAddress]||seen[key]||v.Shares.IsNil()||!v.Shares.IsPositive(){return fail("invalid delegation ownership or shares")}
  seen[key]=true;shares[v.ValidatorAddress]=sum.Add(v.Shares)
 }
 for _,v:=range staking.Validators{if !shares[v.OperatorAddress].Equal(v.DelegatorShares){return fail("delegator share total mismatch")}}
 pool,ok:=balances[authtypes.NewModuleAddress(stakingtypes.BondedPoolName).String()]
 if !ok||!pool.Equal(bonded)||bonded.GT(totals){return fail("bonded pool balance mismatch")}
 if expected!=nil{
  if len(expected)!=len(consensus){return fail("Comet validator inventory mismatch")}
  seenCons:=map[string]bool{}
  for _,v:=range expected{
   if v.PubKey==nil{return fail("missing Comet consensus key")}
   key:=hex.EncodeToString(v.PubKey.Address())
   if seenCons[key]||consensus[key]!=v.Power||v.Power<=0{return fail("Comet validator power mismatch")}
   seenCons[key]=true
  }
 }
 return NativeGenesisAccountReview{Schema:"inpinity.native-genesis-accounts.review.v1",Supply:totals.String(),Bonded:bonded.String(),
  Liquid:totals.Sub(bonded).String(),Accounts:len(accounts),Balances:len(balances),Validators:len(staking.Validators),
  Delegations:len(staking.Delegations),Power:fmt.Sprint(power),DirectBondedProfile:true},nil
}

// Inspect supplied public Genesis bytes only. No DB/home from the caller,
// no InitChain/commit, no authority to activate any network.
func InspectNativeGenesisAccounts(raw []byte)(NativeGenesisAccountReview,error){
 var result NativeGenesisAccountReview
 if len(raw)==0||len(raw)>64*1024*1024{return result,fmt.Errorf("Genesis review size")}
 doc,err:=cmttypes.GenesisDocFromJSON(raw);if err!=nil{return result,err}
 if doc.InitialHeight!=1||len(doc.Validators)==0||len(doc.AppHash)!=0{return result,fmt.Errorf("fresh Genesis required")}
 err=withNativeRelease(func(a *App)error{
  if err:=a.validateNativeReviewGenesis(&abci.RequestInitChain{ChainId:nativeReleaseNetwork,InitialHeight:1,AppStateBytes:doc.AppState});err!=nil{return err}
  var state GenesisState
  if err:=json.Unmarshal(doc.AppState,&state);err!=nil{return err}
  v,err:=a.nativeGenesisAccounts(state,doc.Validators);if err!=nil{return err}
  result=v;result.GenesisSHA256=reviewSHA(raw);result.Network=doc.ChainID
  return nil
 })
 return result,err
}

