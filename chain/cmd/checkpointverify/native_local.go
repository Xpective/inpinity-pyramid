package main

import (
 "encoding/json"
 "fmt"
 "io"
 "os"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

func runNativeLocal(in io.Reader,out io.Writer,genesisPath,pin string,four ...bool)error{
 f,err:=os.Open(genesisPath);if err!=nil{return err};defer f.Close()
 raw,err:=io.ReadAll(io.LimitReader(f,64*1024*1024+1))
 if err!=nil||len(raw)>64*1024*1024{return fmt.Errorf("local genesis size")}
 b,err:=io.ReadAll(io.LimitReader(in,2*1024*1024+1))
 if err!=nil||len(b)>2*1024*1024{return fmt.Errorf("local proof size")}
 var proof money.LocalNativeProof
 if err=json.Unmarshal(b,&proof);err!=nil{return err}
 verify:=money.VerifyLocalNativeProof;if len(four)==1&&four[0]{verify=money.VerifyFourNativeProof}
 result,err:=verify(raw,pin,proof);if err!=nil{return err}
 return json.NewEncoder(out).Encode(result)
}

func runEVMReceipt(in io.Reader,out io.Writer,genesisPath,pin,tx string,native ...bool)error{
 f,err:=os.Open(genesisPath);if err!=nil{return err};defer f.Close()
 raw,err:=io.ReadAll(io.LimitReader(f,64*1024*1024+1))
 if err!=nil||len(raw)>64*1024*1024{return fmt.Errorf("EVM genesis size")}
 b,err:=io.ReadAll(io.LimitReader(in,2*1024*1024+1))
 if err!=nil||len(b)>2*1024*1024{return fmt.Errorf("EVM proof size")}
 var proof money.EVMReceiptProof
 if err=json.Unmarshal(b,&proof);err!=nil{return err}
 verify:=money.VerifyEVMReceiptProof
 if len(native)==1&&native[0]{verify=money.VerifyNativeMonetaryEVMReceiptProof}
 result,err:=verify(raw,pin,tx,proof);if err!=nil{return err}
 return json.NewEncoder(out).Encode(result)
}
