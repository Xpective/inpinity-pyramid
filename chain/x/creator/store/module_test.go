package store

import (
	"bytes"
	"testing"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/stretchr/testify/require"
)

func TestCreatorModuleGenesis(t *testing.T) {
	s, ctx, _ := mount(t, dbm.NewMemDB())
	m := AppModule{Store: s}
	raw := m.DefaultGenesis(nil)
	require.NoError(t, m.ValidateGenesis(nil, nil, raw))
	require.Error(t, m.ValidateGenesis(nil, nil, seed(t)))
	require.Error(t, m.ValidateGenesis(nil, nil, bytes.ReplaceAll(raw, []byte(`"Version":2`), []byte(`"Version":99`))))
	m.InitGenesis(ctx, nil, raw)
	require.Equal(t, raw, m.ExportGenesis(ctx, nil))
	require.Panics(t, func() { m.InitGenesis(ctx, nil, raw) })
}

func TestCreatorInstallGuards(t *testing.T) {
	s, ctx, _ := mount(t, dbm.NewMemDB())
	m := AppModule{Store: s}
	old := module.VersionMap{"pyramid": 1}
	for _, height := range []int64{101, 103} {
		_, err := m.Install(ctx.WithBlockHeight(height), 102, old)
		require.Error(t, err)
	}
	ctx = ctx.WithBlockHeight(102)
	_, err := m.Install(ctx, 102, module.VersionMap{ModuleName: 99})
	require.Error(t, err)
	_, err = m.Install(ctx, 102, nil)
	require.Error(t, err)
	next, err := m.Install(ctx, 102, old)
	require.NoError(t, err)
	require.NotContains(t, old, ModuleName)
	require.Equal(t, m.ConsensusVersion(), next[ModuleName])
	_, err = m.Install(ctx, 102, old)
	require.Error(t, err)
	require.Equal(t, m.DefaultGenesis(nil), m.ExportGenesis(ctx, nil))
}
