package cmd

import (
	"encoding/json"
	"os"
	"runtime"
	"runtime/debug"

	"cosmossdk.io/log/v2"
	cmtversion "github.com/cometbft/cometbft/version"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/spf13/cobra"

	"github.com/xpective/inpinity-pyramid/chain/app"
)

type profileHome string

func (home profileHome) Get(key string) any {
	if key == flags.FlagHome {
		return string(home)
	}
	return nil
}

// Report compiled module versions, never the active chain's upgrade store.
func releaseProfileCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "release-profile",
		Short: "Inspect compiled consensus versions in a disposable in-memory app",
		Args:  cobra.NoArgs,
		PersistentPreRunE: func(*cobra.Command, []string) error {
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, err := os.MkdirTemp("", "inpinity-profile-")
			if err != nil {
				return err
			}
			defer os.RemoveAll(dir)
			db := dbm.NewMemDB()
			defer db.Close()
			instance := app.New(log.NewNopLogger(), db, true, profileHome(dir))
			result := map[string]any{
				"schema":  "inpinity.compiled.v1",
			"block":   cmtversion.BlockProtocol,
				"go":      runtime.Version(),
				"modules": instance.ModuleManager.GetVersionMap(),
			}
			if info, ok := debug.ReadBuildInfo(); ok {
				result["app_version"] = info.Main.Version
				for _, item := range info.Settings {
					switch item.Key {
					case "vcs.revision", "vcs.modified":
						result[item.Key] = item.Value
					}
				}
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
		},
	}
}
