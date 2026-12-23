// nativedrill is a disposable local consensus rehearsal, not a public
// daemon or a general Genesis CLI. Run from chain/ in a clean checkout.
package main

import (
 "encoding/json"
 "fmt"
 "os"
 "github.com/xpective/inpinity-pyramid/chain/app"
)

func main(){
 if len(os.Args)!=1{fmt.Fprintln(os.Stderr,"nativedrill takes no arguments or external node home");os.Exit(2)}
 r,err:=app.RunNativeDaemonReview()
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 if err=json.NewEncoder(os.Stdout).Encode(r);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
