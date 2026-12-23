// Public-only fixture builder. Run from chain directory.
package main
import("bytes";"encoding/json";"fmt";"io";"os";"path/filepath";"github.com/xpective/inpinity-pyramid/chain/app")
func main(){
 if len(os.Args)!=1{fmt.Fprintln(os.Stderr,"usage: nativegenesisbuild < public-spec.json");os.Exit(2)}
 raw,err:=io.ReadAll(io.LimitReader(os.Stdin,65537));if err!=nil||len(raw)>65536{fmt.Fprintln(os.Stderr,"invalid input size");os.Exit(1)}
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields()
 var spec app.NativeTestnetGenesisSpec
 if err=dec.Decode(&spec);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 var extra any
 if err=dec.Decode(&extra);err!=io.EOF{fmt.Fprintln(os.Stderr,"unexpected extra input");os.Exit(1)}
 out,err:=app.BuildNativeTestnetGenesis(spec,filepath.Join("..","artifacts","genesis"))
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 if _,err=os.Stdout.Write(out);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
