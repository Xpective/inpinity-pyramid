//go:build ai_knowledge_app && ai_knowledge_tx

// Package ai provides the isolated AI module integration candidate.
package ai

import (
	"encoding/json"
	"fmt"
	"math"

	"cosmossdk.io/core/address"
	"cosmossdk.io/core/appmodule"
	"cosmossdk.io/core/store"
	"cosmossdk.io/depinject"
	"cosmossdk.io/depinject/appconfig"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/grpc-ecosystem/grpc-gateway/runtime"
	"google.golang.org/grpc"

	"github.com/xpective/inpinity-pyramid/chain/x/ai/keeper"
	"github.com/xpective/inpinity-pyramid/chain/x/ai/types"
)

type AppModule struct{ k keeper.Keeper }

var (
	_ module.AppModule      = AppModule{}
	_ module.HasGenesis     = AppModule{}
	_ appmodule.HasServices = AppModule{}
)

func init() {
	appconfig.Register(&types.Module{}, appconfig.Provide(ProvideModule))
}

type ModuleInputs struct {
	depinject.In
	Config       *types.Module
	StoreService store.KVStoreService
	Cdc          codec.Codec
	AddressCodec address.Codec
}

type ModuleOutputs struct {
	depinject.Out
	AIKeeper keeper.Keeper
	Module   appmodule.AppModule
}

func ProvideModule(in ModuleInputs) (ModuleOutputs, error) {
	authority := []byte(authtypes.NewModuleAddress(types.GovModuleName))
	if in.Config.Authority != "" {
		raw, err := in.AddressCodec.StringToBytes(in.Config.Authority)
		if err != nil || len(raw) == 0 {
			return ModuleOutputs{}, fmt.Errorf("invalid AI authority")
		}
		canonical, err := in.AddressCodec.BytesToString(raw)
		if err != nil || canonical != in.Config.Authority {
			return ModuleOutputs{}, fmt.Errorf("noncanonical AI authority")
		}
		authority = raw
	}
	k := keeper.NewKeeper(in.StoreService, in.Cdc, in.AddressCodec, authority)
	return ModuleOutputs{AIKeeper: k, Module: AppModule{k: k}}, nil
}

func (AppModule) IsOnePerModuleType() {}
func (AppModule) IsAppModule()        {}
func (AppModule) Name() string        { return types.ModuleName }
func (AppModule) ConsensusVersion() uint64 { return 1 }

func (AppModule) RegisterLegacyAminoCodec(*codec.LegacyAmino) {}
func (AppModule) RegisterGRPCGatewayRoutes(client.Context, *runtime.ServeMux) {}

func (AppModule) RegisterInterfaces(reg codectypes.InterfaceRegistry) {
	types.RegisterInterfaces(reg)
	msgservice.RegisterMsgServiceDesc(reg, &types.KnowledgeMsg_serviceDesc)
}

func (m AppModule) RegisterServices(reg grpc.ServiceRegistrar) error {
	types.RegisterMsgServer(reg, keeper.NewMsgServerImpl(m.k))
	types.RegisterKnowledgeMsgServer(reg, keeper.NewKnowledgeMsgServer(m.k))
	types.RegisterKnowledgeQueryServer(reg, keeper.NewKnowledgeQueryServer(m.k))
	return nil
}

func (AppModule) DefaultGenesis(cdc codec.JSONCodec) json.RawMessage {
	return cdc.MustMarshalJSON(&types.KnowledgeGenesis{Registry: types.DefaultGenesis()})
}

func (m AppModule) ValidateGenesis(cdc codec.JSONCodec, _ client.TxEncodingConfig, raw json.RawMessage) error {
	var state types.KnowledgeGenesis
	if err := cdc.UnmarshalJSON(raw, &state); err != nil {
		return err
	}
	// The basic validation hook has no chain height. Init checks the actual height.
	return m.k.ValidateKnowledgeGenesis(sdk.Context{}.WithBlockHeight(math.MaxInt64), &state)
}

func (m AppModule) InitGenesis(ctx sdk.Context, cdc codec.JSONCodec, raw json.RawMessage) {
	var state types.KnowledgeGenesis
	cdc.MustUnmarshalJSON(raw, &state)
	if err := m.k.InitKnowledgeGenesis(ctx, &state); err != nil {
		panic(fmt.Errorf("init AI genesis: %w", err))
	}
}

func (m AppModule) ExportGenesis(ctx sdk.Context, cdc codec.JSONCodec) json.RawMessage {
	state, err := m.k.ExportKnowledgeGenesis(ctx)
	if err != nil {
		panic(fmt.Errorf("export AI genesis: %w", err))
	}
	return cdc.MustMarshalJSON(state)
}
