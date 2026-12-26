//go:build native_network_review && native_upgrade_review && native_upgrade_successor

package app

import money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"

const networkUpgradeRole="successor-v2"
func installNetworkEconomicUpgrade(a *App,k money.Keeper,height int64,plan string)error{
 return registerPrivateMonetaryMigration(a,k,height,plan,a.LastBlockHeight()<height-1)
}
