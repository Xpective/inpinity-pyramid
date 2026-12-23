//go:build ai_knowledge_app && ai_knowledge_tx

// Package ai provides the isolated AI module integration candidate.
package ai

import (
	"bytes"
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

// The wrapper pin checks integrity, not independent provenance. The
// operator must independently authenticate the complete chain genesis.
// Keep the original protobuf JSON profile for registry-only state.
const completeGenesisSchema = "inpinity.ai.app-genesis.candidate.v1"
const policyCompleteGenesisSchema = "inpinity.ai.app-genesis.candidate.v2"
const maxCompleteGenesisBytes = 146 * 1024 * 1024

type completeGenesis struct {
 Schema string
 Archive json.RawMessage
 ArchiveSHA256 string
}

// Compact tolerates SDK pretty-printing, but not alternate key order,
// duplicate fields, unknown fields or re-encoded archive values.
func parseCompleteGenesis(raw json.RawMessage)(*completeGenesis,error){
 if len(raw)==0 || len(raw)>maxCompleteGenesisBytes{return nil,fmt.Errorf("AI genesis size")}
 var probe map[string]json.RawMessage
 if err:=json.Unmarshal(raw,&probe);err!=nil || probe==nil{return nil,fmt.Errorf("AI genesis object required")}
 if _,ok:=probe["Schema"];!ok{
  // Reject partially formed or case-altered versioned envelopes instead
  // of falling back to protobuf's legacy JSON handling.
  for key:=range probe{
   if key!="registry" && key!="knowledge" {return nil,fmt.Errorf("unknown legacy AI genesis field")}
  }
  return nil,nil
 }
 var compact bytes.Buffer
 if err:=json.Compact(&compact,raw);err!=nil{return nil,err}
 var a completeGenesis
 if err:=json.Unmarshal(compact.Bytes(),&a);err!=nil{return nil,err}
 canonical,err:=json.Marshal(a)
 if err!=nil || (a.Schema!=completeGenesisSchema && a.Schema!=policyCompleteGenesisSchema) || !bytes.Equal(canonical,compact.Bytes()){
  return nil,fmt.Errorf("invalid complete AI genesis envelope")
 }
 return &a,nil
}

func (m AppModule) ValidateGenesis(cdc codec.JSONCodec, _ client.TxEncodingConfig, raw json.RawMessage) error {
	archive,err:=parseCompleteGenesis(raw)
	if err!=nil{return err}
	if archive!=nil{
 if archive.Schema==policyCompleteGenesisSchema{return m.k.ValidatePolicyGenesisEnvelope(archive.Archive,archive.ArchiveSHA256)}
 return m.k.ValidatePrivateGenomeGenesisEnvelope(archive.Archive,archive.ArchiveSHA256)
 }
	var state types.KnowledgeGenesis
	if err := cdc.UnmarshalJSON(raw, &state); err != nil {
		return err
	}
	// The basic validation hook has no chain height. Init checks the actual height.
	return m.k.ValidateKnowledgeGenesis(sdk.Context{}.WithBlockHeight(math.MaxInt64), &state)
}

func (m AppModule) InitGenesis(ctx sdk.Context, cdc codec.JSONCodec, raw json.RawMessage) {
	archive,err:=parseCompleteGenesis(raw)
	if err!=nil{panic(fmt.Errorf("decode AI genesis: %w",err))}
	if archive!=nil{
  if archive.Schema==policyCompleteGenesisSchema{
   if err=m.k.InitPolicyGenesis(ctx,archive.Archive,archive.ArchiveSHA256);err!=nil{panic(fmt.Errorf("init policy AI genesis: %w",err))}
   return
  }
	 if err=m.k.InitPrivateGenomeGenesis(ctx,archive.Archive,archive.ArchiveSHA256);err!=nil{panic(fmt.Errorf("init complete AI genesis: %w",err))}
	 return
	}
	var state types.KnowledgeGenesis
	cdc.MustUnmarshalJSON(raw, &state)
	if err := m.k.InitKnowledgeGenesis(ctx, &state); err != nil {
		panic(fmt.Errorf("init AI genesis: %w", err))
	}
}

func (m AppModule) ExportGenesis(ctx sdk.Context, cdc codec.JSONCodec) json.RawMessage {
	state, err := m.k.ExportKnowledgeGenesis(ctx)
	if err == nil {return cdc.MustMarshalJSON(state)}
	// The legacy export deliberately rejects populated checkpoint maps.
	// The full codec revalidates every supported map and also fails on corruption.
	raw,pin,err:=m.k.ExportPrivateGenomeGenesis(ctx)
 schema:=completeGenesisSchema
 if err!=nil{
  raw,pin,err=m.k.ExportPolicyGenesis(ctx)
  if err!=nil{panic(fmt.Errorf("export complete AI genesis: %w",err))}
  schema=policyCompleteGenesisSchema
 }
	wrapped,err:=json.Marshal(completeGenesis{Schema:schema,Archive:raw,ArchiveSHA256:pin})
	if err!=nil || len(wrapped)>maxCompleteGenesisBytes{panic("complete AI genesis encoding or size")}
	return wrapped
}
