package keeper

import (
	"fmt"

	"cosmossdk.io/collections"
	corestore "cosmossdk.io/core/store"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/types"
)

type Keeper struct {
	Schema collections.Schema

	PiDigits        collections.Item[[]byte]
	PhiDigits       collections.Item[[]byte]
	GenesisSlotRoot collections.Item[[]byte]
	CompleteRows    collections.Item[uint64]
	SlotCount       collections.Item[uint64]
}

func NewKeeper(storeService corestore.KVStoreService) Keeper {
	sb := collections.NewSchemaBuilder(storeService)

	k := Keeper{
		PiDigits: collections.NewItem(
			sb, types.PiDigitsKey, "pi_digits", collections.BytesValue,
		),
		PhiDigits: collections.NewItem(
			sb, types.PhiDigitsKey, "phi_digits", collections.BytesValue,
		),
		GenesisSlotRoot: collections.NewItem(
			sb, types.GenesisSlotRootKey, "genesis_slot_root", collections.BytesValue,
		),
		CompleteRows: collections.NewItem(
			sb, types.CompleteRowsKey, "complete_rows", collections.Uint64Value,
		),
		SlotCount: collections.NewItem(
			sb, types.SlotCountKey, "slot_count", collections.Uint64Value,
		),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(fmt.Errorf("build pyramid collections schema: %w", err))
	}

	k.Schema = schema
	return k
}
