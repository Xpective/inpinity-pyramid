//go:build p0_integration && migration_binary && !migration_successor

package app

import (
 "fmt"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

const migrationBinaryRole = "source-v1"

func installBinaryMigration(a *App,k money.Keeper)error{
 return fmt.Errorf("source binary has no successor handler")
}
