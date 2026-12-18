package types

import "cosmossdk.io/errors"

var (
	ErrInvalidInput    = errors.Register(ModuleName, 2, "invalid AI input")
	ErrUnauthorized    = errors.Register(ModuleName, 3, "unauthorized AI operation")
	ErrDuplicate       = errors.Register(ModuleName, 4, "duplicate AI record")
	ErrNotFound        = errors.Register(ModuleName, 5, "AI record not found")
	ErrVersionConflict = errors.Register(ModuleName, 6, "AI version conflict")
	ErrInvalidGenesis  = errors.Register(ModuleName, 7, "invalid AI genesis")
)
