// Public Genesis inspection only; no node startup or user-supplied home.
package main
import("encoding/json";"fmt";"io";"os";"github.com/xpective/inpinity-pyramid/chain/app")
func main(){
 if len(os.Args)!=2{fmt.Fprintln(os.Stderr,"usage: nativegenesisreview GENESIS.json");os.Exit(2)}
 f,err:=os.Open(os.Args[1]);if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 defer f.Close()
 info,err:=f.Stat();if err!=nil||!info.Mode().IsRegular(){fmt.Fprintln(os.Stderr,"regular Genesis file required");os.Exit(1)}
 raw,err:=io.ReadAll(io.LimitReader(f,64*1024*1024+1));if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 report,err:=app.InspectNativeGenesisAccounts(raw);if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 if err=json.NewEncoder(os.Stdout).Encode(report);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
