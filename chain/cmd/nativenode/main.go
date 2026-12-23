// nativenode is a local development node, not a production daemon.
package main
import (
 "context"
 "encoding/json"
 "fmt"
 "os"
 "os/signal"
 "syscall"
 "github.com/xpective/inpinity-pyramid/chain/app"
)
func main(){
 var err error
 switch{
 case len(os.Args)==2&&os.Args[1]=="init":
  var id app.LocalNativeIdentity
  id,err=app.InitLocalNative();if err==nil{err=json.NewEncoder(os.Stdout).Encode(id)}
 case len(os.Args)==4&&os.Args[1]=="start"&&os.Args[2]=="--genesis-pin":
  ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer cancel()
  err=app.RunLocalNative(ctx,os.Args[3])
 default:err=fmt.Errorf("usage: nativenode init | nativenode start --genesis-pin SHA256")
 }
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
