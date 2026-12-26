package app

import (
	"strings"
	"testing"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/stretchr/testify/require"
)

func TestNativeCustodyStoreAssembly(t *testing.T) {
	n, err := newNativeReleaseOptions(t.TempDir())
	require.NoError(t, err)
	bare := &App{nativeRelease: n}
	require.ErrorContains(t, bare.installNativeCustodyStores(), "invalid native custody assembly")
	n.reviewCustody = true
	for _, pin := range []string{"", "01", strings.Repeat("0", 64), strings.Repeat("A", 64), strings.Repeat("x", 64)} {
		n.genesisPin = pin
		require.ErrorContains(t, bare.installNativeCustodyStores(), "canonical genesis pin")
		require.Nil(t, bare.nativeCustody)
	}
	n.genesisPin = strings.Repeat("a", 64)
	n.network = "other"
	require.ErrorContains(t, bare.installNativeCustodyStores(), "invalid native custody assembly")
	n.network = nativeReleaseNetwork
	db := dbm.NewMemDB()
	defer db.Close()
	require.NoError(t, withNativeReviewOptions(n, db, func(a *App) error {
		s := a.nativeCustody
		require.NotNil(t, s)
		require.NotNil(t, s.citizen.Key)
		require.NotNil(t, s.creator)
		require.NotNil(t, s.vault)
		require.NotNil(t, s.hybrid)
		require.NotNil(t, s.movements)
		require.ErrorContains(t, a.installNativeCustodyStores(), "invalid native custody assembly")
		require.Same(t, s, a.nativeCustody)
		return nil
	}))
	require.NoError(t, withNativeRelease(func(a *App) error {
		require.Nil(t, a.nativeCustody)
		return nil
	}))
}
