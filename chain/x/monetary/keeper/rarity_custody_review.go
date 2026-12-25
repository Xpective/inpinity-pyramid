package keeper

import(
 "encoding/hex"
 "fmt"
 "strconv"
 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// ReviewRarityLiabilities derives outstanding native commitments from the
// existing Rarity fund store. Expired but not yet closed funds remain held.
// This bounded diagnostic does not grant settlement authority or prove
// consensus finality; host must select a trusted committed context.
func(k Keeper) ReviewRarityLiabilities(ctx sdk.Context)(out []monetary.NativeCustodyClaim,err error){
 s,e:=k.State(ctx);if e!=nil{return nil,e}
 if e=k.invariant(ctx,s);e!=nil{return nil,e}
 if !k.currentOrdinal(ctx,s){return nil,fmt.Errorf("rarity review height")}
 held,e:=k.rarityHeld(ctx);if e!=nil{return nil,e}
 const prefix="rarity-fund/v1/"
 it:=ctx.KVStore(k.key).Iterator([]byte(prefix),[]byte("rarity-fund/v10"))
 defer func(){if e:=it.Close();err==nil&&e!=nil{out=nil;err=e}}()
 out=[]monetary.NativeCustodyClaim{}
 total:=sdkmath.ZeroInt()
 custody:=hex.EncodeToString(authtypes.NewModuleAddress(ModuleName+"_rarity"))
 rows:=0
 for ;it.Valid();it.Next(){
  if e:=it.Error();e!=nil{return nil,e}
  rows++;if rows>4096{return nil,fmt.Errorf("rarity review fund bound")}
  key:=it.Key()
  if len(key)!=len(prefix)+20{return nil,fmt.Errorf("rarity review key")}
  slot,e:=strconv.ParseUint(string(key[len(prefix):]),10,64);if e!=nil||string(rarityKey(slot))!=string(key){return nil,fmt.Errorf("rarity review key")}
  f,e:=k.RarityFund(ctx,slot);if e!=nil{return nil,e}
  if f.Closed{continue}
  for _,c:=range f.Claims{
   if c.Claimed{continue}
   if len(out)>=100000||c.Amount.GT(held.Sub(total)){return nil,fmt.Errorf("rarity review liability bound")}
   total=total.Add(c.Amount)
   out=append(out,monetary.NativeCustodyClaim{ID:fmt.Sprintf("rarity/%d/%s",slot,c.Owner),Module:"rarity",Custody:custody,Owner:c.Owner,Units:c.Amount.String()})
  }
 }
 if !total.Equal(held){return nil,fmt.Errorf("rarity review held mismatch")}
 return out,nil
}
