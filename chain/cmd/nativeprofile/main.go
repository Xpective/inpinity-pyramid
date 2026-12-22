// nativeprofile is a regular, non-overlay inspection executable. It has
// no start, import, home, keyring, RPC or migration command.
package main

import (
 "encoding/json"
 "fmt"
 "os"
 "runtime/debug"

 "github.com/xpective/inpinity-pyramid/chain/app"
)

func main(){
 if len(os.Args)!=1{fmt.Fprintln(os.Stderr,"nativeprofile takes no arguments");os.Exit(2)}
 p,err:=app.InspectNativeRelease()
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 build:=map[string]string{}
 if info,ok:=debug.ReadBuildInfo();ok{
  for _,setting:=range info.Settings{
   if setting.Key=="vcs.revision"||setting.Key=="vcs.modified"{build[setting.Key]=setting.Value}
  }
 }
 if err=json.NewEncoder(os.Stdout).Encode(map[string]any{"profile":p,"build":build});err!=nil{
  fmt.Fprintln(os.Stderr,err);os.Exit(1)
 }
}
