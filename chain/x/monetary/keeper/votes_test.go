package keeper

import(
 "bytes"
 "testing"
 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 "github.com/stretchr/testify/require"
)
func TestDecidedCommitSplit(t *testing.T){
 vote:=func(i byte,p int64,f cmtproto.BlockIDFlag)abci.VoteInfo{return abci.VoteInfo{Validator:abci.Validator{Address:bytes.Repeat([]byte{i},20),Power:p},BlockIdFlag:f}}
 a,b,c,d:=vote(1,100,cmtproto.BlockIDFlagCommit),vote(2,100,cmtproto.BlockIDFlagCommit),vote(3,100,cmtproto.BlockIDFlagCommit),vote(4,100,cmtproto.BlockIDFlagAbsent)
 result,err:=SplitCommitRewards(sdkmath.NewInt(11),[]abci.VoteInfo{d,c,b,a});require.NoError(t,err)
 require.Len(t,result,3);require.Equal(t,sdkmath.NewInt(4),result[0].Amount);require.Equal(t,sdkmath.NewInt(4),result[1].Amount);require.Equal(t,sdkmath.NewInt(3),result[2].Amount)
 again,err:=SplitCommitRewards(sdkmath.NewInt(11),[]abci.VoteInfo{a,b,c,d});require.NoError(t,err);require.Equal(t,result,again)
 _,err=SplitCommitRewards(sdkmath.OneInt(),[]abci.VoteInfo{a,a,c,d});require.Error(t,err)
 c.BlockIdFlag=cmtproto.BlockIDFlagNil
 _,err=SplitCommitRewards(sdkmath.OneInt(),[]abci.VoteInfo{a,b,c,d});require.Error(t,err)
}
