package keeper

import(
 "bytes"
 "context"
 "fmt"
 "math/big"
 "sort"

 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)
type VoteReward struct{Address sdk.ConsAddress;Power int64;Amount sdkmath.Int}
// SplitCommitRewards is a candidate rule, not a consensus change: the
// current reward ordinal uses the previous decided commit's voting power,
// pays only BlockIDFlagCommit, and distributes integer remainders by
// largest remainder, then canonical consensus address.
func SplitCommitRewards(n sdkmath.Int,votes []abci.VoteInfo)([]VoteReward,error){
 if n.IsNil()||n.IsNegative()||len(votes)==0||len(votes)>10000{return nil,fmt.Errorf("invalid commit reward inputs")}
 type row struct{VoteReward;remainder *big.Int}
 rows:=[]row{};seen:=map[string]bool{}
 total,signed:=new(big.Int),new(big.Int)
 for _,v:=range votes{
  a:=v.Validator.Address
  if len(a)!=20||v.Validator.Power<=0||seen[string(a)]{return nil,fmt.Errorf("invalid or duplicate vote")}
  seen[string(a)]=true;power:=big.NewInt(v.Validator.Power);total.Add(total,power)
  switch v.BlockIdFlag{
  case cmtproto.BlockIDFlagCommit:
   signed.Add(signed,power);rows=append(rows,row{VoteReward:VoteReward{Address:sdk.ConsAddress(bytes.Clone(a)),Power:v.Validator.Power}})
  case cmtproto.BlockIDFlagAbsent,cmtproto.BlockIDFlagNil:
  default:return nil,fmt.Errorf("unknown vote flag")
  }
 }
 if total.Cmp(big.NewInt((1<<63-1)/8))>0||new(big.Int).Mul(signed,big.NewInt(3)).Cmp(new(big.Int).Mul(total,big.NewInt(2)))<=0{return nil,fmt.Errorf("invalid commit quorum")}
 left:=n.BigInt()
 for i:=range rows{
  q,r:=new(big.Int),new(big.Int);q.QuoRem(new(big.Int).Mul(n.BigInt(),big.NewInt(rows[i].Power)),signed,r)
  rows[i].Amount=amount(q);rows[i].remainder=r;left.Sub(left,q)
 }
 sort.Slice(rows,func(i,j int)bool{
  c:=rows[i].remainder.Cmp(rows[j].remainder);if c!=0{return c>0}
  return bytes.Compare(rows[i].Address,rows[j].Address)<0
 })
 if !left.IsInt64()||left.Sign()<0||left.Int64()>=int64(len(rows)){return nil,fmt.Errorf("reward rounding")}
 for i:=int64(0);i<left.Int64();i++{rows[i].Amount=rows[i].Amount.AddRaw(1)}
 sort.Slice(rows,func(i,j int)bool{return bytes.Compare(rows[i].Address,rows[j].Address)<0})
 out:=make([]VoteReward,len(rows));for i,r:=range rows{out[i]=r.VoteReward};return out,nil
}
type VotingStaking interface{
 GetValidatorByConsAddr(context.Context,sdk.ConsAddress)(stakingtypes.Validator,error)
}
type VotingDistribution interface{
 AllocateTokensToValidator(context.Context,stakingtypes.ValidatorI,sdk.DecCoins)error
}
// AllocateDecidedCommit is called only from a privileged FinalizeBlock
// hook. SDK VoteInfos are supplied by CometBFT; no user-supplied votes.
func(k Keeper) AllocateDecidedCommit(ctx sdk.Context,staking VotingStaking,distribution VotingDistribution)error{
 if staking==nil||distribution==nil||ctx.BlockHeight()<=1||ctx.ExecMode()!=sdk.ExecModeFinalize{return fmt.Errorf("invalid decided-commit context")}
 votes:=ctx.VoteInfos()
 // Validate even a zero reward so a malformed context cannot consume an ordinal.
 if _,err:=SplitCommitRewards(sdkmath.ZeroInt(),votes);err!=nil{return err}
 return k.AllocateValidatorReward(ctx,func(c sdk.Context,coins sdk.Coins)error{
  rewards,err:=SplitCommitRewards(coins.AmountOf(k.config.Denom),votes);if err!=nil{return err}
  for _,r:=range rewards{
   if r.Amount.IsZero(){continue}
   v,err:=staking.GetValidatorByConsAddr(c,r.Address);if err!=nil{return err}
   if err=distribution.AllocateTokensToValidator(c,v,sdk.NewDecCoinsFromCoins(k.coins(r.Amount)...));err!=nil{return err}
  }
  return nil
 })
}
