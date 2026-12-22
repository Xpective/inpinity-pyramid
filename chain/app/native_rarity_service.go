//go:build rarity_service

package app

import (
 "encoding/hex"
 "fmt"

 sdkmath "cosmossdk.io/math"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/msgserver"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)

// Private explicit review authority; the ordinary app and nativeprofile
// inspection never enable this service, even with generated bindings.
// Reuse the already tested slot 108 policy. General fund selection,
// public authority governance and final liveness rules are not approved.
func(a *App) installNativeRarityService()error{
 n:=a.nativeRelease
 if n==nil||len(n.rarityAuthority)!=20||n.genesisPin==""{
  return fmt.Errorf("pinned native Rarity review required")
 }
 keeper:=func(c sdk.Context)(money.Keeper,error){
  if c.ChainID()!=nativeReleaseNetwork{return money.Keeper{},fmt.Errorf("native Rarity review chain mismatch")}
  return money.New(n.key,a.BankKeeper,n.monetaryConfig())
 }
 service,err:=msgserver.NewServer(msgserver.Config{
  Authority:n.rarityAuthority,Keeper:keeper,
  Terms:func(c sdk.Context,slot uint64)(msgserver.Terms,error){
   if slot!=108||c.BlockHeight()<=109{return msgserver.Terms{},fmt.Errorf("historical review slot 108 required")}
   o,err:=eligibility.ReadObserved(c,n.key,109,0);if err!=nil{return msgserver.Terms{},err}
   k,err:=keeper(c);if err!=nil{return msgserver.Terms{},err}
   s,err:=k.State(c);if err!=nil{return msgserver.Terms{},err}
   budget,err:=money.RarityBudgetAt(slot,s.Genesis);if err!=nil{return msgserver.Terms{},err}
   return msgserver.Terms{Fund:o.Receipt.Fund,Minimum:sdkmath.NewInt(10000000000000000),
    Budget:budget,Expiry:200},nil
  },
  Score:func(c sdk.Context,f eligibility.Fund)(uint32,error){
   snapshot,err:=a.PyramidKeeper.ReadSlotSnapshot(c);if err!=nil{return 0,err}
   if _,err=snapshot.Descriptor();err!=nil{return 0,err}
   if f.Root!=hex.EncodeToString(snapshot.Root[:])||f.Slot!=108||f.Slot>snapshot.Count{return 0,fmt.Errorf("review Rarity identity")}
   dna,err:=rarity.AnalyzeV1(f.Slot-1,snapshot.Pi,snapshot.Phi);return dna.Score,err
  },
 })
 if err!=nil{return err}
 msgserver.RegisterInterfaces(a.InterfaceRegistry())
 msgserver.RegisterMsgServer(a.MsgServiceRouter(),service)
 return nil
}
