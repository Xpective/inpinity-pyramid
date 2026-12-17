package pyramid

import (
	"context"
	"encoding/json"
	"fmt"

	"cosmossdk.io/core/appmodule"
	"cosmossdk.io/depinject"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/grpc-ecosystem/grpc-gateway/runtime"
	"google.golang.org/grpc"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/keeper"
	pyramidtypes "github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

var (
	_ depinject.OnePerModuleType = AppModule{}

	_ module.AppModuleBasic = (*AppModule)(nil)
	_ module.AppModule      = (*AppModule)(nil)
	_ module.HasGenesis     = (*AppModule)(nil)

	_ appmodule.AppModule       = (*AppModule)(nil)
	_ appmodule.HasBeginBlocker = (*AppModule)(nil)
	_ appmodule.HasEndBlocker   = (*AppModule)(nil)
)

// AppModule connects the Pyramid keeper to the Cosmos SDK.
type AppModule struct {
	cdc    codec.Codec
	keeper keeper.Keeper
}

func NewAppModule(cdc codec.Codec, k keeper.Keeper) AppModule {
	return AppModule{
		cdc:    cdc,
		keeper: k,
	}
}

func (AppModule) IsOnePerModuleType() {}
func (AppModule) IsAppModule()        {}

func (AppModule) Name() string {
	return pyramidtypes.ModuleName
}

func (AppModule) RegisterLegacyAminoCodec(*codec.LegacyAmino) {}

func (AppModule) RegisterInterfaces(codectypes.InterfaceRegistry) {}

func (AppModule) RegisterGRPCGatewayRoutes(clientCtx client.Context, mux *runtime.ServeMux) {
	if err := pyramidtypes.RegisterQueryHandlerClient(clientCtx.CmdContext, mux, pyramidtypes.NewQueryClient(clientCtx)); err != nil {
		panic(fmt.Errorf("register %s query gateway: %w", pyramidtypes.ModuleName, err))
	}
}

// RegisterServices registers the Pyramid gRPC query service.
func (am AppModule) RegisterServices(registrar grpc.ServiceRegistrar) error {
	pyramidtypes.RegisterQueryServer(registrar, keeper.NewQueryServerImpl(am.keeper))
	return nil
}

func (am AppModule) DefaultGenesis(codec.JSONCodec) json.RawMessage {
	return am.cdc.MustMarshalJSON(pyramidtypes.DefaultGenesis())
}

func (am AppModule) ValidateGenesis(
	_ codec.JSONCodec,
	_ client.TxEncodingConfig,
	bz json.RawMessage,
) error {
	var genState pyramidtypes.GenesisState
	if err := am.cdc.UnmarshalJSON(bz, &genState); err != nil {
		return fmt.Errorf("unmarshal %s genesis state: %w", pyramidtypes.ModuleName, err)
	}

	if _, err := pyramidtypes.ValidateGenesisState(&genState); err != nil {
		return fmt.Errorf("validate %s genesis state: %w", pyramidtypes.ModuleName, err)
	}

	return nil
}

func (am AppModule) InitGenesis(
	ctx sdk.Context,
	_ codec.JSONCodec,
	bz json.RawMessage,
) {
	var genState pyramidtypes.GenesisState
	if err := am.cdc.UnmarshalJSON(bz, &genState); err != nil {
		panic(fmt.Errorf("unmarshal %s genesis state: %w", pyramidtypes.ModuleName, err))
	}

	if err := am.keeper.InitGenesis(ctx, &genState); err != nil {
		panic(fmt.Errorf("initialize %s genesis state: %w", pyramidtypes.ModuleName, err))
	}
}

func (am AppModule) ExportGenesis(
	ctx sdk.Context,
	_ codec.JSONCodec,
) json.RawMessage {
	genState, err := am.keeper.ExportGenesis(ctx)
	if err != nil {
		panic(fmt.Errorf("export %s genesis state: %w", pyramidtypes.ModuleName, err))
	}

	bz, err := am.cdc.MarshalJSON(genState)
	if err != nil {
		panic(fmt.Errorf("marshal %s genesis state: %w", pyramidtypes.ModuleName, err))
	}

	return bz
}

func (AppModule) ConsensusVersion() uint64 {
	return 1
}

func (AppModule) BeginBlock(context.Context) error {
	return nil
}

func (AppModule) EndBlock(context.Context) error {
	return nil
}
