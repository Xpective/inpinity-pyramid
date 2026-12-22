package keeper

import(
 "bytes"
 "encoding/json"
 "fmt"
 sdk "github.com/cosmos/cosmos-sdk/types"
)
const StateSchemaV2="inpinity.monetary-state.v2"
type stateEnvelope struct{Schema string;State State}

// MigrateV1ToV2 performs one actual versioned storage transformation.
// No denomination or monetary counter changes. The authenticated SDK
// upgrade handler must supply the agreed activation height.
func(k Keeper) MigrateV1ToV2(ctx sdk.Context,height int64)error{
 if height<=1||ctx.BlockHeight()!=height{return fmt.Errorf("unexpected monetary migration height")}
 cache,write:=ctx.CacheContext()
 store:=cache.KVStore(k.key)
 if !store.Has([]byte("state/v1"))||store.Has([]byte("state/v2")){return fmt.Errorf("unexpected monetary source version")}
 before,err:=k.State(cache);if err!=nil{return err}
 if err=k.invariant(cache,before);err!=nil{return err}
 raw,err:=json.Marshal(stateEnvelope{StateSchemaV2,before});if err!=nil{return err}
 store.Set([]byte("state/v2"),raw);store.Delete([]byte("state/v1"))
 after,err:=k.State(cache);if err!=nil{return err}
 prior,err:=json.Marshal(before);if err!=nil{return err}
 next,err:=json.Marshal(after);if err!=nil||!bytes.Equal(prior,next){return fmt.Errorf("monetary migration changed counters")}
 if err=k.invariant(cache,after);err!=nil{return err}
 write();return nil
}


// RequireStateV2 prevents the successor lifecycle from silently using a
// V1 state or initializing an empty store at an arbitrary height.
func(k Keeper) RequireStateV2(ctx sdk.Context)error{
 if _,err:=k.State(ctx);err!=nil{return err}
 if !ctx.KVStore(k.key).Has([]byte("state/v2")){return fmt.Errorf("monetary V2 state required")}
 return nil
}
