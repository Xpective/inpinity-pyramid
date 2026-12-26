//go:build native_network_review && native_upgrade_review && !native_upgrade_successor

package app

import(
 "fmt"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)
const networkUpgradeRole="source-v1"
func installNetworkEconomicUpgrade(a *App,k money.Keeper,height int64,plan string)error{return fmt.Errorf("source cannot install successor")}
