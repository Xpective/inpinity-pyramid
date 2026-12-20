package study

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPoolAndConcentration(t *testing.T) {
	for _, tc := range []struct {
		stake uint64
		want  string
	}{
		{1000, "9/2"}, {5000, "1125/52"}, {10000, "4500/109"},
	} {
		got, err := Evaluate(Scenario{tc.stake, 0, 99000, 450, 0})
		require.NoError(t, err)
		require.Equal(t, tc.want, got.OperatorNet)
		require.False(t, got.AtLeastThird)
		t.Logf("self=%d share=%s reward=%s", tc.stake, got.StakeShare, got.OperatorNet)
	}
	max := ^uint64(0)
	got, err := Evaluate(Scenario{max, 0, max, max, 0})
	require.NoError(t, err)
	require.Equal(t, "1/2", got.StakeShare)
	require.True(t, got.AtLeastThird)
}

func TestCommission(t *testing.T) {
	got, err := Evaluate(Scenario{1000, 2000, 6000, 450, 1000})
	require.NoError(t, err)
	require.Equal(t, "1/3", got.SelfRatio)
	require.True(t, got.AtLeastThird)
	require.Equal(t, "150", got.Gross)
	require.Equal(t, "50", got.SelfReward)
	require.Equal(t, "10", got.Commission)
	require.Equal(t, "60", got.OperatorNet)
	require.Equal(t, "90", got.DelegatorNet)
	_, err = Evaluate(Scenario{Self: 1, CommissionBPS: 10001})
	require.Error(t, err)
	_, err = Evaluate(Scenario{})
	require.Error(t, err)
}
