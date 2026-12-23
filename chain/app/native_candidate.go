package app

import (
	"fmt"
	"regexp"
	"slices"
	"sort"

	sdkmath "cosmossdk.io/math"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
	moneymodule "github.com/xpective/inpinity-pyramid/chain/x/monetary/module"
)

// validateNativeCandidatePermissions checks configuration before registration.
// It does not prove that every SDK/IBC caller of the raw bank is mediated.
func validateNativeCandidatePermissions(perms map[string][]string, blocked map[string]bool) error {
	legacy, ok := perms["mint"]
	if !ok || len(legacy) != 0 || !blocked["mint"] {
		return fmt.Errorf("legacy mint account must be present, blocked and unprivileged")
	}
	plan := money.PermissionPlan()
	names := make([]string, 0, len(plan))
	for name := range plan { names = append(names, name) }
	sort.Strings(names)
	for _, name := range names {
		want := sortedCandidatePermissions(plan[name])
		got, ok := perms[name]
		if !ok || !blocked[name] || !slices.Equal(sortedCandidatePermissions(got), want) {
			return fmt.Errorf("native account permission or recipient mismatch: %s", name)
		}
	}
	// IBC voucher authority is not authorization to mint the native denom.
	names = names[:0]
	for name := range perms { names = append(names, name) }
	sort.Strings(names)
	for _, name := range names {
		if name != money.ModuleName && name != "transfer" && slices.Contains(perms[name], "minter") {
			return fmt.Errorf("unexpected mint authority: %s", name)
		}
	}
	// Explicit burner inventory includes the SDK key-rotation fee pool.
	// Its authorization/reachability is still an open runtime obligation.
	allowedBurners:=map[string]bool{money.ModuleName:true,"transfer":true,"gov":true,
	 stakingtypes.BondedPoolName:true,stakingtypes.NotBondedPoolName:true,stakingtypes.KeyRotationFeePoolName:true}
	for _,name:=range names{
	 if slices.Contains(perms[name],"burner")&&!allowedBurners[name]{return fmt.Errorf("unexpected burn authority: %s",name)}
	}
	if !slices.Equal(sortedCandidatePermissions(perms["transfer"]), []string{"burner", "minter"}) {
		return fmt.Errorf("unexpected IBC transfer permissions")
	}
	return nil
}

func sortedCandidatePermissions(perms []string) []string {
	out := slices.Clone(perms)
	sort.Strings(out)
	return out
}

var nativeCandidateNetwork = regexp.MustCompile("^inpinity-native-[0-9a-f]{12}$")

// registerNativeMonetaryCandidate is an internal pre-Load assembly seam for
// the existing disposable network builder. It is not called by ordinary New.
// The builder must enforce exact generated homes and mount the store,
// disable legacy mint, configure block ordering and select scoped burn DI.
// No runtime flag or public constructor activates this candidate.
func (a *App) registerNativeMonetaryCandidate(key *storetypes.KVStoreKey, network string) error {
	if a == nil || a.App == nil || key == nil || key.Name() != "p0_native_network_fixture" ||
		!nativeCandidateNetwork.MatchString(network) {
		return fmt.Errorf("guarded native candidate identity required")
	}
	if sdk.DefaultBondDenom != "uinpi" ||
		!sdk.DefaultPowerReduction.Equal(sdkmath.NewInt(1000000000000000000)) {
		return fmt.Errorf("native unit configuration mismatch")
	}
	if err := validateNativeCandidatePermissions(GetMaccPerms(), BlockedAddresses()); err != nil {
		return err
	}
	return a.registerNativeMonetary(key, network)
}

// Shared registration, used by the guarded overlay and the regular
// in-memory release review. Callers must validate the profile first.
func (a *App) registerNativeMonetary(key *storetypes.KVStoreKey, network string) error {
	if _, exists := a.ModuleManager.Modules[money.ModuleName]; exists {
		return fmt.Errorf("native monetary module already registered")
	}
	k, err := money.New(key, a.BankKeeper, money.Config{
		ChainID: network, Denom: "uinpi", Root: money.GenesisRoot, StartHeight: 2,
	})
	if err != nil { return err }
	m, err := moneymodule.New(k, a.AuthKeeper, a.StakingKeeper, a.DistrKeeper)
	if err != nil { return err }
	return a.RegisterModules(m)
}
