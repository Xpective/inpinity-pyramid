package keeper

import (
 "bytes"
 "crypto/ed25519"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "sort"
 "strings"
 "testing"

 dbm "github.com/cosmos/cosmos-db"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Test-only SDK store owner. The expected context and roster pin are fixed
// by the fixture, never inferred from the received observation.
func fixtureAdmit(k Keeper,ctx sdk.Context,o monetary.LiquidityObservation,
 signatures []monetary.LiquidityObservationSignature,roster monetary.LiquidityObservationRoster,
 pin string,expected monetary.LiquidityObservationContext)error{
 cache,write:=ctx.CacheContext()
 if ctx.ChainID()!=expected.ChainID{return fmt.Errorf("foreign chain")}
 // One explicitly configured route in this rehearsal.
 key:=[]byte("fixture/liquidity-observation/v1")
 var previous *monetary.LiquidityObservationContext
 if raw:=cache.KVStore(k.key).Get(key);raw!=nil{
  var c monetary.LiquidityObservationContext
  if err:=json.Unmarshal(raw,&c);err!=nil{return err};previous=&c
 }
 next,err:=monetary.AdvanceLiquidityObservation(previous,o,signatures,roster,pin,expected)
 if err!=nil{return err}
 raw,err:=json.Marshal(next);if err!=nil{return err}
 cache.KVStore(k.key).Set(key,raw);write();return nil
}

func TestLiquidityObservationSDKFixtureReplay(t *testing.T){
 dir:=t.TempDir()
 db,err:=dbm.NewGoLevelDB("liquidity-observation-review",dir,nil);require.NoError(t,err)
 k,_,ctx,ms:=open(t,db,false)
 keys:=map[string]ed25519.PrivateKey{}
 roster:=monetary.LiquidityObservationRoster{Threshold:2}
 for i:=byte(1);i<=3;i++{
  priv:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{i},32))
  pub:=hex.EncodeToString(priv.Public().(ed25519.PublicKey))
  keys[pub]=priv;roster.Keys=append(roster.Keys,pub)
 }
 sort.Strings(roster.Keys)
 pin,err:=monetary.LiquidityRosterPin(roster);require.NoError(t,err)
 expected:=monetary.LiquidityObservationContext{
  ChainID:ctx.ChainID(),GenesisHash:strings.Repeat("a",64),PolicyHash:strings.Repeat("b",64),
  PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"ibc/testquote",
  SnapshotHash:strings.Repeat("c",64),RosterHash:pin,EndOrdinal:100,
 }
 sign:=func(o monetary.LiquidityObservation)[]monetary.LiquidityObservationSignature{
  raw,e:=json.Marshal(o);require.NoError(t,e)
  raw=append([]byte("inpinity.liquidity.observation.review.v1\x00"),raw...)
  sigs:=[]monetary.LiquidityObservationSignature{}
  for _,pub:=range roster.Keys[:2]{sigs=append(sigs,monetary.LiquidityObservationSignature{
   PublicKey:pub,Signature:hex.EncodeToString(ed25519.Sign(keys[pub],raw)),
  })}
  return sigs
 }
 o:=monetary.LiquidityObservation{Context:expected,EvidenceHash:strings.Repeat("d",64),
  QuoteReserve:"20000000000",TradeNotional:"1000000000",ActivityOK:true,OwnershipOK:true}
 sigs:=sign(o)
 require.NoError(t,fixtureAdmit(k,ctx,o,sigs,roster,pin,expected))
 require.Error(t,fixtureAdmit(k,ctx,o,sigs,roster,pin,expected))
 id:=ms.Commit();require.NoError(t,db.Close())
 db,err=dbm.NewGoLevelDB("liquidity-observation-review",dir,nil);require.NoError(t,err);defer db.Close()
 k,_,ctx,ms=open(t,db,false);require.Equal(t,id,ms.LastCommitID())
 require.Error(t,fixtureAdmit(k,ctx,o,sigs,roster,pin,expected))
 gap:=expected;gap.EndOrdinal=300
 changed:=o;changed.Context=gap
 require.Error(t,fixtureAdmit(k,ctx,changed,sign(changed),roster,pin,gap))
 next:=expected;next.EndOrdinal=200;next.SnapshotHash=strings.Repeat("e",64)
 changed.Context=next
 require.Error(t,fixtureAdmit(k,ctx,changed,sigs,roster,pin,next))
 require.NoError(t,fixtureAdmit(k,ctx,changed,sign(changed),roster,pin,next))
 require.Error(t,fixtureAdmit(k,ctx,changed,sign(changed),roster,pin,next))
}
