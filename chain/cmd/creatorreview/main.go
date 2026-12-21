// Read-only synthetic Creator Passport and security fixture.
package main
import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)
func main(){
	r,err:=policy.MonitorDemo()
	if err==nil{enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");err=enc.Encode(r)}
	if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
