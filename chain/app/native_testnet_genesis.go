package app
import(
 "encoding/hex"
 "fmt"
 "regexp"
 "sort"
 "time"
 cmted "github.com/cometbft/cometbft/crypto/ed25519"
 cmtjson "github.com/cometbft/cometbft/libs/json"
 cmttypes "github.com/cometbft/cometbft/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)
var nativeTestnetReviewPattern=regexp.MustCompile("^inpinity-testnet-review-[a-f0-9]{12}$")
type NativeTestnetPublicValidator struct{
 ConsensusKey string `json:"consensus_key_hex"`
 Account string `json:"account"`
}
type NativeTestnetGenesisSpec struct{
 Network string `json:"network"`
 GenesisTime string `json:"genesis_time"`
 Validators []NativeTestnetPublicValidator `json:"validators"`
}
// Public-only, fixed synthetic 10 liquid + 1 bonded per operator.
// No key generation, live home or production authorization.
func BuildNativeTestnetGenesis(spec NativeTestnetGenesisSpec,artifacts string)([]byte,error){
 if !nativeTestnetReviewPattern.MatchString(spec.Network)||len(spec.Validators)!=4{return nil,fmt.Errorf("four-validator testnet review identity required")}
 stamp,err:=time.Parse(time.RFC3339,spec.GenesisTime)
 if err!=nil||stamp.Year()<2000||stamp.Year()>2100||stamp.UTC().Format(time.RFC3339)!=spec.GenesisTime{return nil,fmt.Errorf("canonical UTC genesis time required")}
 rows:=append([]NativeTestnetPublicValidator(nil),spec.Validators...)
 sort.Slice(rows,func(i,j int)bool{return rows[i].ConsensusKey<rows[j].ConsensusKey})
 validators:=[]cmttypes.GenesisValidator{};accounts:=[]authtypes.GenesisAccount{}
 delegates:=map[string]string{};seenKeys,seenAccounts:=map[string]bool{},map[string]bool{}
 for idx,row:=range rows{
  key,err:=hex.DecodeString(row.ConsensusKey)
  if err!=nil||len(key)!=32||hex.EncodeToString(key)!=row.ConsensusKey||seenKeys[row.ConsensusKey]{return nil,fmt.Errorf("invalid or duplicate consensus public key")}
  pk:=cmted.PubKey(key)
  addr,err:=sdk.AccAddressFromBech32(row.Account)
  if err!=nil||len(addr)!=20||addr.String()!=row.Account||seenAccounts[row.Account]{return nil,fmt.Errorf("invalid or duplicate operator account")}
  seenKeys[row.ConsensusKey]=true;seenAccounts[row.Account]=true
  validators=append(validators,cmttypes.GenesisValidator{Address:pk.Address(),PubKey:pk,Power:1})
  accounts=append(accounts,authtypes.NewBaseAccount(addr,nil,uint64(idx),0))
  delegates[sdk.ValAddress(pk.Address()).String()]=row.Account
 }
 raw,err:=nativeDaemonGenesisWithAccounts(validators,artifacts,accounts,delegates);if err!=nil{return nil,err}
 doc:=cmttypes.GenesisDoc{GenesisTime:stamp,ChainID:spec.Network,InitialHeight:1,ConsensusParams:cmttypes.DefaultConsensusParams(),Validators:validators,AppState:raw}
 if err=doc.ValidateAndComplete();err!=nil{return nil,err}
 return cmtjson.Marshal(doc)
}
