//go:build p0_integration && migration_binary && !inpinity_evm_candidate

package app

import(
 "testing"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
)

// The existing SDK-only migration still exercises its synthetic records
// without linking the candidate VM into the production dependency graph.
const migrationExecutableEnabled=false
func prepareExecutableMigrationEVM(*testing.T,*App,sdk.Context,*storetypes.KVStoreKey,sdk.AccAddress){}
func resumeExecutableMigrationEVM(*testing.T,*App,sdk.Context,*storetypes.KVStoreKey){}
func reviewExecutableMigrationEVM(*testing.T,*App,sdk.Context,*storetypes.KVStoreKey)string{return ""}
