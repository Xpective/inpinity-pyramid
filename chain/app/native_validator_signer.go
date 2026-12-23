package app

import(
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"

 cmtjson "github.com/cometbft/cometbft/libs/json"
 "github.com/cometbft/cometbft/privval"
)

type ValidatorSignerWatermark struct{
 Schema,GenesisSHA256,ValidatorAddress,StateSHA256 string
 Height int64
 Round int32
 Step int8
 ProductionAuthorized bool
}

// This local watermark is an additional lower bound, NOT an independent
// rollback-proof store. Retain the audit output outside the signing host.
// Never restore an older signer state or start the same key on two hosts.
func signerWatermark(path string,b LocalValidatorBinding)(ValidatorSignerWatermark,error){
 var w ValidatorSignerWatermark
 if err:=localCheckPath(path,false);err!=nil{return w,err}
 info,err:=os.Stat(path);if err!=nil{return w,err}
 if info.Mode().Perm()!=0600{return w,fmt.Errorf("private signer state required")}
 raw,err:=boundedReviewRead(path,65536);if err!=nil{return w,err}
 var s privval.FilePVLastSignState
 if err=cmtjson.Unmarshal(raw,&s);err!=nil{return w,err}
 if s.Height<0||s.Round<0||s.Step<0||s.Step>3||
  (s.Height==0&&(s.Round!=0||s.Step!=0||len(s.Signature)!=0||len(s.SignBytes)!=0))||
  (s.Height>0&&(s.Step==0||len(s.Signature)!=64||len(s.SignBytes)==0)){return w,fmt.Errorf("invalid signer watermark")}
 return ValidatorSignerWatermark{"inpinity.validator-signer-watermark.v1",b.GenesisSHA256,b.Identity.ValidatorAddress,reviewSHA(raw),s.Height,s.Round,s.Step,false},nil
}

func checkSignerFloor(current,floor ValidatorSignerWatermark)error{
 if current.Schema!="inpinity.validator-signer-watermark.v1"||floor.Schema!=current.Schema||
  floor.GenesisSHA256!=current.GenesisSHA256||floor.ValidatorAddress!=current.ValidatorAddress||
  !localPinPattern.MatchString(floor.StateSHA256)||floor.ProductionAuthorized||
  floor.Height<0||floor.Round<0||floor.Step<0||floor.Step>3{return fmt.Errorf("signer watermark identity mismatch")}
 if current.Height<floor.Height||(current.Height==floor.Height&&(current.Round<floor.Round||
  (current.Round==floor.Round&&(current.Step<floor.Step||(current.Step==floor.Step&&current.StateSHA256!=floor.StateSHA256))))){
  return fmt.Errorf("signer state rollback or conflicting same-HRS bytes")
 }
 return nil
}
func readSignerFloor(home string,b LocalValidatorBinding)(ValidatorSignerWatermark,error){
 var floor ValidatorSignerWatermark
 if err:=readValidatorJSON(filepath.Join(home,"signer-watermark.json"),8192,&floor);err!=nil{return floor,err}
 current,err:=signerWatermark(validatorConfig(home,b.Identity.Slot).PrivValidatorStateFile(),b);if err!=nil{return current,err}
 return current,checkSignerFloor(current,floor)
}
func persistSignerFloor(home string,current ValidatorSignerWatermark)error{
 raw,err:=json.Marshal(current);if err!=nil{return err}
 tmp,err:=os.CreateTemp(home,".signer-watermark-");if err!=nil{return err}
 defer os.Remove(tmp.Name())
 if _,err=tmp.Write(raw);err!=nil{tmp.Close();return err}
 if err=tmp.Sync();err!=nil{tmp.Close();return err}
 if err=tmp.Close();err!=nil{return err}
 if err=os.Rename(tmp.Name(),filepath.Join(home,"signer-watermark.json"));err!=nil{return err}
 dir,err:=os.Open(home);if err!=nil{return err};defer dir.Close();return dir.Sync()
}

// Audit requires the signer to be stopped. No file is restored or modified.
func AuditLocalValidator(slot int,genesisPin,rosterPin string)(ValidatorSignerWatermark,error){
 var out ValidatorSignerWatermark
 home,err:=localValidatorHome(slot);if err!=nil{return out,err}
 lock,err:=localLock(home);if err!=nil{return out,err};defer lock.Close()
 id,err:=validatorIdentity(home,slot);if err!=nil{return out,err}
 var b LocalValidatorBinding
 if err=readValidatorJSON(filepath.Join(home,"binding.json"),8192,&b);err!=nil{return out,err}
 cfg:=validatorConfig(home,slot)
 for _,p:=range []string{filepath.Join(home,"config"),filepath.Join(home,"data")}{if err=localCheckPath(p,true);err!=nil{return out,err}}
 if err=localCheckPath(cfg.GenesisFile(),false);err!=nil{return out,err}
 if err=localCheckPath(filepath.Join(home,"roster.json"),false);err!=nil{return out,err}
 raw,err:=boundedReviewRead(cfg.GenesisFile(),64*1024*1024);if err!=nil{return out,err}
 roster,err:=boundedReviewRead(filepath.Join(home,"roster.json"),65536);if err!=nil{return out,err}
 doc,_,err:=validatorInputs(raw,roster,genesisPin,rosterPin,id);if err!=nil{return out,err}
 if b!=(LocalValidatorBinding{"inpinity.local-validator-binding.v1",doc.ChainID,genesisPin,reviewSHA(doc.AppState),rosterPin,id}){return out,fmt.Errorf("validator binding changed")}
 return readSignerFloor(home,b)
}
