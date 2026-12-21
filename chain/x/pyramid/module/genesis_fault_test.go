package pyramid_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	"github.com/stretchr/testify/require"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
	pyramid "github.com/xpective/inpinity-pyramid/chain/x/pyramid/module"
	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

type faultService struct {
	corestore.KVStoreService
	at, writes int
	failRead   bool
}

type faultStore struct {
	corestore.KVStore
	service *faultService
}

func (s *faultService) OpenKVStore(ctx context.Context) corestore.KVStore {
	return faultStore{s.KVStoreService.OpenKVStore(ctx), s}
}

func (s faultStore) Set(key, value []byte) error {
	s.service.writes++
	if s.service.writes == s.service.at {
		return errors.New("injected genesis write failure")
	}
	return s.KVStore.Set(key, value)
}

func (s faultStore) Get(key []byte) ([]byte, error) {
	if s.service.failRead {
		return nil, errors.New("injected export failure")
	}
	return s.KVStore.Get(key)
}

func TestGenesisFaultBoundaries(t *testing.T) {
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
	valid := cdc.MustMarshalJSON(validModuleTestGenesis(t))
	for n := 1; n <= 5; n++ {
		t.Run(fmt.Sprintf("write-%d", n), func(t *testing.T) {
			key := storetypes.NewKVStoreKey(types.StoreKey)
			ctx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("scratch")).Ctx
			service := &faultService{KVStoreService: runtime.NewKVStoreService(key), at: n}
			k := keeper.NewKeeper(service)
			m := pyramid.NewAppModule(cdc, k)
			for _, bad := range [][]byte{[]byte("{"), []byte("{}")} {
				require.Panics(t, func() { m.InitGenesis(ctx, cdc, bad) })
				require.Zero(t, service.writes)
			}
			require.Panics(t, func() { m.InitGenesis(ctx, cdc, valid) })
			require.Equal(t, n, service.writes)
			_, err := k.ExportGenesis(ctx)
			require.ErrorIs(t, err, keeper.ErrGenesisNotInitialized)
			service.at = 0
			m.InitGenesis(ctx, cdc, valid)
			exported := m.ExportGenesis(ctx, cdc)
			service.failRead = true
			require.Panics(t, func() { m.ExportGenesis(ctx, cdc) })
			service.failRead = false
			require.JSONEq(t, string(exported), string(m.ExportGenesis(ctx, cdc)))
			require.Panics(t, func() { m.InitGenesis(ctx, cdc, valid) })
			require.Equal(t, n+5, service.writes)
		})
	}
}
