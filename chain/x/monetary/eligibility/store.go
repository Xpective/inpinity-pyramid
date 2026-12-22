package eligibility

import(
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"

 sdkmath "cosmossdk.io/math"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
)
// AdmitOnce persists successful admissions in the supplied dedicated store.
// This consumes admission rights, not funds. Caller is privileged, resolver
// must be committed-state backed. No message server or payout wiring.
func AdmitOnce(ctx sdk.Context,key *storetypes.KVStoreKey,resolver Resolver,fund Fund,denom string,minimum sdkmath.Int,claims []Signed)([]Result,error){
 if key==nil||ctx.ChainID()!=fund.Chain||ctx.BlockHeight()<0||uint64(ctx.BlockHeight())<fund.Height{return nil,fmt.Errorf("admission context")}
 out,err:=Admit(resolver,fund,denom,minimum,claims);if err!=nil{return nil,err}
 raw,err:=json.Marshal(fund);if err!=nil{return nil,err}
 h:=sha256.Sum256(raw);prefix:="fund/"+hex.EncodeToString(h[:])+"/"
 cache,write:=ctx.CacheContext();store:=cache.KVStore(key)
 for _,r:=range out{
  owner:=[]byte(prefix+"owner/"+r.Owner);index:=[]byte(fmt.Sprintf("%sindex/%020d",prefix,r.TxIndex))
  tx:=[]byte("tx/"+r.TxHash)
  if store.Has(owner)||store.Has(index)||store.Has(tx){return nil,fmt.Errorf("persistent admission replay")}
  store.Set(owner,[]byte(r.TxHash));store.Set(index,[]byte(r.Owner));store.Set(tx,h[:])
 }
 write();return out,nil
}
