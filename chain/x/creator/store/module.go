package store

import (
	"encoding/json"
	"fmt"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/grpc-ecosystem/grpc-gateway/runtime"

	"github.com/xpective/inpinity-pyramid/chain/x/creator/registry"
)

const ModuleName = "creator_fixture"

// AppModule is for the upgrade rehearsal only. No Msg or public query routes.
type AppModule struct {
	Store Store
}

var (
	_ module.AppModule  = AppModule{}
	_ module.HasGenesis = AppModule{}
)

func (AppModule) IsOnePerModuleType()                                   {}
func (AppModule) IsAppModule()                                          {}
func (AppModule) Name() string                                          { return ModuleName }
func (AppModule) ConsensusVersion() uint64                              { return 1 }
func (AppModule) RegisterLegacyAminoCodec(*codec.LegacyAmino)          {}
func (AppModule) RegisterInterfaces(codectypes.InterfaceRegistry)      {}
func (AppModule) RegisterGRPCGatewayRoutes(client.Context, *runtime.ServeMux) {}

func (AppModule) DefaultGenesis(codec.JSONCodec) json.RawMessage {
	g := Genesis{
		Evidence: registry.Evidence{Now: 1, LastArchived: map[string]int64{}, Unavailable: map[string]bool{}},
		Registry: registry.Snapshot{Version: registry.Version, ByOwner: map[string]string{}, ByDenom: map[string]uint64{}},
	}
	raw, err := json.Marshal(g)
	if err != nil {
		panic(err)
	}
	return raw
}

// Only the current registry format is accepted at this boundary. Legacy
// fixture imports must first pass the explicit Store.InitGenesis migration.
func (AppModule) ValidateGenesis(_ codec.JSONCodec, _ client.TxEncodingConfig, raw json.RawMessage) error {
	var g Genesis
	if err := decode(raw, &g); err != nil {
		return err
	}
	if _,err:=g.validate();err!=nil{return err}
	return g.validatePortfolio()
}

func (m AppModule) InitGenesis(ctx sdk.Context, cdc codec.JSONCodec, raw json.RawMessage) {
	if err := m.ValidateGenesis(cdc, nil, raw); err != nil {
		panic(err)
	}
	if err := m.Store.InitGenesis(ctx, raw); err != nil {
		panic(err)
	}
}

func (m AppModule) ExportGenesis(ctx sdk.Context, _ codec.JSONCodec) json.RawMessage {
	raw, err := m.Store.ExportGenesis(ctx)
	if err != nil {
		panic(err)
	}
	return raw
}

// Install adds a previously absent module exactly at the agreed height.
// The caller owns the upgrade transaction and persists the returned map.
func (m AppModule) Install(ctx sdk.Context, height int64, from module.VersionMap) (module.VersionMap, error) {
	if _, exists := from[m.Name()]; exists || height <= 1 || ctx.BlockHeight() != height || len(from) == 0 {
		return nil, fmt.Errorf("unexpected creator activation height or version map")
	}
	if err := m.Store.InitGenesis(ctx, m.DefaultGenesis(nil)); err != nil {
		return nil, err
	}
	next := make(module.VersionMap, len(from)+1)
	for name, version := range from {
		next[name] = version
	}
	next[m.Name()] = m.ConsensusVersion()
	return next, nil
}
