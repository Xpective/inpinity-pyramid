package main

import(
 "encoding/json"
 "fmt"
 "io"
 "strconv"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rangestore"
)
func runRangeHistory(in io.Reader,out io.Writer,args []string)error{
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1));if err!=nil||len(raw)>limit{return fmt.Errorf("range history size")}
 h,err:=strconv.ParseInt(args[4],10,64);if err!=nil{return err}
 var b rangestore.HistoryBundle
 if err=json.Unmarshal(raw,&b);err!=nil{return err}
 v,err:=rangestore.VerifyHistoryBundle(b,args[0],args[1],args[2],args[3],h)
 if err!=nil{return err};return json.NewEncoder(out).Encode(v)
}
