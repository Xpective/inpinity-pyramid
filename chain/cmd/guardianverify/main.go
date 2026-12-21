// Standalone offline verifier. Never imports or starts the blockchain app.
package main

import (
 "encoding/json"
 "fmt"
 "io"
 "os"
 "github.com/xpective/inpinity-pyramid/chain/offchain/guardian"
)

func run(args []string,in io.Reader,out io.Writer)error{
 raw,err:=io.ReadAll(io.LimitReader(in,4*1024*1024+1))
 if err!=nil||len(raw)>4*1024*1024{return fmt.Errorf("oversized input")}
 enc:=json.NewEncoder(out)
 if len(args)==1&&args[0]=="demo"{
  var t guardian.Target
  if err=json.Unmarshal(raw,&t);err!=nil{return err}
  b,err:=guardian.Demo(t);if err!=nil{return err}
  return enc.Encode(struct{
   Bundle guardian.Bundle `json:"bundle"`
   RegistryHead string `json:"registry_head"`
  }{b,guardian.RegistryHash(b.History[len(b.History)-1])})
 }
 if len(args)==3&&args[0]=="verify"{
  var b guardian.Bundle
  if err=json.Unmarshal(raw,&b);err!=nil{return err}
  r,err:=guardian.Verify(b,args[1],args[2]);if err!=nil{return err}
  return enc.Encode(r)
 }
 return fmt.Errorf("usage: guardianverify demo | guardianverify verify REGISTRY_HEAD CHECKPOINT_PIN")
}
func main(){if err:=run(os.Args[1:],os.Stdin,os.Stdout);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
