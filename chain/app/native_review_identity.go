package app

import (
 "bytes"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"

 dbm "github.com/cosmos/cosmos-db"
 sdk "github.com/cosmos/cosmos-sdk/types"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Local review marker, not a consensus state commitment or signature.
// It prevents accidental reuse of a disposable DB with a different
// Genesis or service authority. Never accepts an operator-supplied home.
type nativeReviewIdentity struct{
 Schema,Network,Root,Denom,PowerReduction,GenesisPin,RarityAuthority string
 StartHeight int64
}

func reviewIdentity(pin string,authority sdk.AccAddress)(nativeReviewIdentity,error){
 raw,err:=hex.DecodeString(pin)
 if err!=nil||len(raw)!=32||hex.EncodeToString(raw)!=pin||(len(authority)!=0&&len(authority)!=20){
  return nativeReviewIdentity{},fmt.Errorf("invalid native review identity")
 }
 return nativeReviewIdentity{"inpinity.native-review-db.v1",nativeReleaseNetwork,money.GenesisRoot,"uinpi",
  "1000000000000000000",pin,hex.EncodeToString(authority),2},nil
}

// Only internal serial tests use this helper with a fresh child of t.TempDir.
// Existing directories must already have the exact marker. No reset/import.
func withPinnedNativeReviewDB(dir,pin string,authority sdk.AccAddress,fn func(*App)error)error{
 identity,err:=reviewIdentity(pin,authority);if err!=nil{return err}
 if !filepath.IsAbs(dir)||filepath.Clean(dir)!=dir||filepath.Base(dir)!="native-review"{
  return fmt.Errorf("disposable native review directory required")
 }
 // The private parent must exist and must not traverse symlinks.
 parent:=filepath.Dir(dir)
 real,err:=filepath.EvalSymlinks(parent);if err!=nil||real!=parent{return fmt.Errorf("review parent not canonical")}
 expected,err:=json.Marshal(identity);if err!=nil{return err}
 marker:=filepath.Join(dir,"identity.json")
 info,err:=os.Lstat(dir)
 if os.IsNotExist(err){
  if err=os.Mkdir(dir,0700);err!=nil{return err}
  f,err:=os.OpenFile(marker,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{return err}
  _,err=f.Write(expected);closeErr:=f.Close()
  if err!=nil{return err};if closeErr!=nil{return closeErr}
 }else{
  if err!=nil{return err}
  if !info.IsDir()||info.Mode()&os.ModeSymlink!=0{return fmt.Errorf("invalid review directory")}
  info,err=os.Lstat(marker)
  if err!=nil||!info.Mode().IsRegular()||info.Size()!=int64(len(expected)){return fmt.Errorf("native review marker missing or invalid")}
  raw,err:=os.ReadFile(marker);if err!=nil||!bytes.Equal(raw,expected){return fmt.Errorf("native review identity mismatch")}
  dbPath:=filepath.Join(dir,"ledger.db")
  info,err=os.Lstat(dbPath)
  if err!=nil||!info.IsDir()||info.Mode()&os.ModeSymlink!=0{return fmt.Errorf("native review database missing or invalid")}
 }
 n,err:=newNativeReleaseOptions(filepath.Join(dir,"home"));if err!=nil{return err}
 n.genesisPin=pin;n.rarityAuthority=sdk.AccAddress(bytes.Clone(authority))
 db,err:=dbm.NewGoLevelDB("ledger",dir,nil);if err!=nil{return err}
 defer db.Close()
 return withNativeReviewOptions(n,db,fn)
}
