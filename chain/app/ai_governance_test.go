//go:build ai_knowledge_app && ai_knowledge_tx

package app

import (
	"os"
	"testing"
	"time"

	"cosmossdk.io/math"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/x/gov"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	v1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

// Exercise x/gov's own deposit, vote, tally and cached execution paths.
// Direct router calls skip outer transaction authentication and fees.
func TestKnowledgeGovernance(t *testing.T) {
	a, _ := newPyramidGenesisTestApp(t)
	initGenesisAllowEmptyValidatorSet(t, a, a.DefaultGenesis())
	base := a.NewContextLegacy(true, cmtproto.Header{Height: 10, Time: time.Unix(1800000000, 0).UTC()})
	raw, err := os.ReadFile("../cmd/knowledgeverify/testdata/00000001.json")
	require.NoError(t, err)
	authority := a.GovKeeper.ModuleAccountAddress().String()
	params, err := a.GovKeeper.Params.Get(base)
	require.NoError(t, err)
	deposit := sdk.NewCoins(params.MinDeposit...)
	require.False(t, deposit.IsZero())

	// Seed one synthetic bonded validator in the in-memory staking index.
	pub := ed25519.GenPrivKey().PubKey()
	voter := sdk.AccAddress(pub.Address())
	operator, err := a.StakingKeeper.ValidatorAddressCodec().BytesToString(voter)
	require.NoError(t, err)
	val, err := stakingtypes.NewValidator(operator, pub, stakingtypes.Description{Moniker: "ai-test"})
	require.NoError(t, err)
	val.Status = stakingtypes.Bonded
	val.Tokens = math.NewInt(10000000)
	val.DelegatorShares = math.LegacyNewDecFromInt(val.Tokens)
	require.NoError(t, a.StakingKeeper.SetValidator(base, val))
	require.NoError(t, a.StakingKeeper.SetValidatorByPowerIndex(base, val))
	require.NoError(t, a.BankKeeper.MintCoins(base, minttypes.ModuleName, deposit))
	require.NoError(t, a.BankKeeper.SendCoinsFromModuleToAccount(base, minttypes.ModuleName, voter, deposit))

	mod := a.ModuleManager.Modules[types.ModuleName].(moduleGenesisCompatibilityContract)
	read := func(t *testing.T, ctx sdk.Context) *types.GenesisReceipt {
		t.Helper()
		var state types.KnowledgeGenesis
		require.NoError(t, a.AppCodec().UnmarshalJSON(mod.ExportGenesis(ctx, a.AppCodec()), &state))
		return state.Knowledge
	}
	for _, tc := range []struct {
		name string
		vote v1.VoteOption
		want v1.ProposalStatus
	}{
		{"pass", v1.OptionYes, v1.StatusPassed},
		{"reject", v1.OptionNo, v1.StatusRejected},
		{"rollback", v1.OptionYes, v1.StatusFailed},
		{"wrong_authority", v1.OptionYes, v1.ProposalStatus_PROPOSAL_STATUS_UNSPECIFIED},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _ := base.CacheContext()
			action := &types.MsgRegisterKnowledge{Authority: authority, Receipt: raw}
			messages := []sdk.Msg{action}
			if tc.name == "wrong_authority" {
				action.Authority = voter.String()
			}
			if tc.name == "rollback" {
				messages = append(messages, &types.MsgRegisterKnowledge{Authority: authority, Receipt: raw})
			}
			submit, err := v1.NewMsgSubmitProposal(messages, deposit, voter.String(), "",
				"Review V3", "Register the reviewed knowledge receipt", false)
			require.NoError(t, err)
			router := a.MsgServiceRouter()
			handler := router.Handler(submit)
			require.NotNil(t, handler)
			result, err := handler(ctx, submit)
			if tc.name == "wrong_authority" {
				require.ErrorIs(t, err, govtypes.ErrInvalidSigner)
				require.Nil(t, read(t, ctx))
				require.Equal(t, deposit, a.BankKeeper.GetAllBalances(ctx, voter))
				return
			}
			require.NoError(t, err)
			require.Len(t, result.MsgResponses, 1)
			var response v1.MsgSubmitProposalResponse
			require.NoError(t, a.AppCodec().Unmarshal(result.MsgResponses[0].Value, &response))
			id := response.ProposalId
			proposal, err := a.GovKeeper.Proposals.Get(ctx, id)
			require.NoError(t, err)
			require.Equal(t, v1.StatusVotingPeriod, proposal.Status)
			require.NotNil(t, proposal.VotingEndTime)
			require.True(t, a.BankKeeper.GetAllBalances(ctx, voter).IsZero())
			vote := v1.NewMsgVote(voter, id, tc.vote, "")
			voteHandler := router.Handler(vote)
			require.NotNil(t, voteHandler)
			_, err = voteHandler(ctx, vote)
			require.NoError(t, err)
			require.NoError(t, gov.EndBlocker(ctx, a.GovKeeper))
			require.Nil(t, read(t, ctx))

			end := ctx.WithBlockHeight(11).WithBlockTime(proposal.VotingEndTime.Add(time.Second))
			require.NoError(t, gov.EndBlocker(end, a.GovKeeper))
			final, err := a.GovKeeper.Proposals.Get(end, id)
			require.NoError(t, err)
			require.Equal(t, tc.want, final.Status, final.FailedReason)
			require.NotNil(t, final.FinalTallyResult)
			require.Equal(t, deposit, a.BankKeeper.GetAllBalances(end, voter))
			if tc.vote == v1.OptionYes {
				require.Equal(t, val.Tokens.String(), final.FinalTallyResult.YesCount)
			} else {
				require.Equal(t, val.Tokens.String(), final.FinalTallyResult.NoCount)
			}
			if tc.name == "rollback" {
				require.Contains(t, final.FailedReason, types.ErrDuplicate.Error())
			}
			receipt := read(t, end)
			if tc.want != v1.StatusPassed {
				require.Nil(t, receipt)
				return
			}
			require.NotNil(t, receipt)
			require.Equal(t, raw, receipt.Receipt)
			require.Equal(t, authority, receipt.Authority)
			require.Equal(t, int64(11), receipt.RegisteredHeight)
		})
	}
	require.Nil(t, read(t, base))
}
