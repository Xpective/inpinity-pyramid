package types

import "cosmossdk.io/collections"

const (
	ModuleName = "pyramid"
	StoreKey   = ModuleName
)

var (
	PiDigitsKey        = collections.NewPrefix(1)
	PhiDigitsKey       = collections.NewPrefix(2)
	GenesisSlotRootKey = collections.NewPrefix(3)
	CompleteRowsKey    = collections.NewPrefix(4)
	SlotCountKey       = collections.NewPrefix(5)
)
