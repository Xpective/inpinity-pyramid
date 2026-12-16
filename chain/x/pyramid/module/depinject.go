package pyramid

import (
	"cosmossdk.io/core/appmodule"
	"cosmossdk.io/core/store"
	"cosmossdk.io/depinject"
	"cosmossdk.io/depinject/appconfig"
	"github.com/cosmos/cosmos-sdk/codec"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
	pyramidtypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

func init() {
	appconfig.Register(
		&pyramidtypes.Module{},
		appconfig.Provide(ProvideModule),
	)
}

type ModuleInputs struct {
	depinject.In

	Config       *pyramidtypes.Module
	StoreService store.KVStoreService
	Cdc          codec.Codec
}

type ModuleOutputs struct {
	depinject.Out

	PyramidKeeper keeper.Keeper
	Module        appmodule.AppModule
}

func ProvideModule(in ModuleInputs) ModuleOutputs {
	k := keeper.NewKeeper(in.StoreService)
	m := NewAppModule(in.Cdc, k)

	return ModuleOutputs{
		PyramidKeeper: k,
		Module:        m,
	}
}
