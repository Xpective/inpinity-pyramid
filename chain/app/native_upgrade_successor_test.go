//go:build native_upgrade_review && native_upgrade_successor

package app

import money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"

const nativeUpgradeRole="successor-v2"

func installNativeUpgradeReview(a *App,k money.Keeper)error{
 return installPrivateMonetaryMigration(a,k,nativeUpgradeHeight,nativeUpgradePlan)
}
