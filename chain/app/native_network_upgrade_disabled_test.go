//go:build native_network_review && !native_upgrade_review

package app

import(
 "fmt"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)
const networkUpgradeRole="disabled"
func installNetworkEconomicUpgrade(a *App,k money.Keeper,height int64,plan string)error{return fmt.Errorf("network upgrade binary not enabled")}
