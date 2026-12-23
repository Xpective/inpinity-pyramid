// Separate review validator. No reset, key import or public RPC.
package main
import("context";"encoding/json";"fmt";"os";"os/signal";"strconv";"syscall";"github.com/xpective/inpinity-pyramid/chain/app")
func main(){
 if len(os.Args)<3{usage();return}
 slot,err:=strconv.Atoi(os.Args[2]);if err!=nil||slot<1||slot>4{usage();return}
 switch{
 case os.Args[1]=="init"&&len(os.Args)==3:
  var id app.LocalValidatorIdentity;id,err=app.InitLocalValidator(slot);if err==nil{err=json.NewEncoder(os.Stdout).Encode(id)}
 case os.Args[1]=="bind"&&len(os.Args)==7:
  var id app.LocalValidatorBinding;id,err=app.BindLocalValidator(slot,os.Args[3],os.Args[4],os.Args[5],os.Args[6]);if err==nil{err=json.NewEncoder(os.Stdout).Encode(id)}
 case os.Args[1]=="audit"&&len(os.Args)==5:
  var report app.ValidatorSignerWatermark;report,err=app.AuditLocalValidator(slot,os.Args[3],os.Args[4]);if err==nil{err=json.NewEncoder(os.Stdout).Encode(report)}
 case (os.Args[1]=="protect"&&len(os.Args)==8)||(os.Args[1]=="protect-private"&&len(os.Args)==11):
  var pin string;pin,err=app.ProtectLocalValidator(slot,os.Args[3],os.Args[4],os.Args[5],os.Args[6],os.Args[7],os.Args[8:]...);if err==nil{err=json.NewEncoder(os.Stdout).Encode(map[string]string{"policy_sha256":pin})}
 case (os.Args[1]=="first-start"&&len(os.Args)==6)||(os.Args[1]=="start"&&len(os.Args)==8):
  ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer cancel()
  start:=app.ValidatorRecoveryStart{First:os.Args[1]=="first-start",PolicyPin:os.Args[5]}
  if !start.First{start.ReceiptPath=os.Args[6];start.ReceiptPin=os.Args[7]}
  err=app.RunLocalValidator(ctx,slot,os.Args[3],os.Args[4],start)
 default:usage();return
 }
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
func usage(){fmt.Fprintln(os.Stderr,"usage: nativevalidator init SLOT | bind SLOT GENESIS ROSTER GENESIS_SHA ROSTER_SHA | audit SLOT GENESIS_SHA ROSTER_SHA | protect SLOT GENESIS_SHA LOCAL_ROSTER_SHA MANIFEST_SHA OPERATOR_ROSTER_SHA REVIEW_KEY_HEX | protect-private SLOT GENESIS_SHA LOCAL_ROSTER_SHA MANIFEST_SHA OPERATOR_ROSTER_SHA REVIEW_KEY_HEX PLAN PLAN_SHA ACKS | first-start SLOT GENESIS_SHA LOCAL_ROSTER_SHA POLICY_SHA | start SLOT GENESIS_SHA LOCAL_ROSTER_SHA POLICY_SHA RECEIPT RECEIPT_SHA");os.Exit(2)}
