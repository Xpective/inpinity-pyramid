package cmd

import (
 "encoding/json"
 "os"
 "runtime"
 "runtime/debug"

 "cosmossdk.io/log/v2"
 cmtversion "github.com/cometbft/cometbft/version"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/spf13/cobra"
 "github.com/xpective/inpinity-pyramid/chain/app"
)

func architectureProfileCmd() *cobra.Command {
 return &cobra.Command{
  Use:"architecture-profile",Short:"Inspect a disposable compiled application (no live state)",
  Args:cobra.NoArgs,
  PersistentPreRunE:func(*cobra.Command,[]string)error{return nil},
  RunE:func(cmd *cobra.Command,_ []string)error{
   dir,err:=os.MkdirTemp("","inpinity-architecture-")
   if err!=nil{return err}
   defer os.RemoveAll(dir)
   db:=dbm.NewMemDB()
   defer db.Close()
   instance:=app.New(log.NewNopLogger(),db,true,profileHome(dir))
   profile,err:=instance.InspectArchitecture()
   if err!=nil{return err}
   deps:=map[string]string{}
   revision:=""
   modified:=""
   if info,ok:=debug.ReadBuildInfo();ok{
    for _,dep:=range info.Deps{
     version:=dep.Version
     if dep.Replace!=nil{version=dep.Replace.Path+"@"+dep.Replace.Version}
     deps[dep.Path]=version
    }
    for _,setting:=range info.Settings{
     if setting.Key=="vcs.revision"{revision=setting.Value}
     if setting.Key=="vcs.modified"{modified=setting.Value}
    }
   }
   return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]any{
    "profile":profile,"block_protocol":cmtversion.BlockProtocol,"go":runtime.Version(),
    "dependencies":deps,"revision":revision,"modified":modified,
    "scope":"disposable_compiled_app_not_live_state"})
  },
 }
}
