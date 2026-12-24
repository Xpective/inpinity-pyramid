package keeper

import (
 "encoding/hex"
 "testing"

 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

func TestCitizenAdmissionHistoricalPrefix(t *testing.T){
 owner:=hex.EncodeToString(alice)
 at:=int64(100)+lock.Year
 deposit:=lock.Event{At:100,Purpose:lock.Citizen,Amount:lock.Minimum}
 h:=lock.History{Owner:owner,Budget:lock.Minimum,Events:[]lock.Event{deposit}}
 p:=CitizenAdmission{Version:CitizenAdmissionVersion,Owner:owner,VaultUnits:lock.NativeDepositUnits,At:at,PriorLaunches:1,History:h}
 require.NoError(t,validateCitizenPrefix(p,h))
 current:=h
 current.Events=append(append([]lock.Event{},h.Events...),lock.Event{At:at+1,Purpose:lock.Citizen,Amount:lock.Minimum,Release:true},lock.Event{At:at+2,Purpose:lock.Citizen,Amount:lock.Minimum})
 require.NoError(t,validateCitizenPrefix(p,current))
 // A later event in the same consensus second cannot be ordered by
 // the old escrow timestamp format alone; preserve historical prefix.
 current.Events[1].At=at
 require.NoError(t,validateCitizenPrefix(p,current))
 current.Events[1].At=at-1
 require.ErrorContains(t,validateCitizenPrefix(p,current),"omitted earlier")
 current.Events[0].At=99
 require.ErrorContains(t,validateCitizenPrefix(p,current),"prefix mismatch")
 require.Error(t,validateCitizenPrefix(p,lock.History{Owner:owner,Budget:lock.Minimum}))
 bad:=p;bad.At=at-1
 require.Error(t,validateCitizenPrefix(bad,h))
}

func TestCitizenAdmissionLifetimeRank(t *testing.T){
 owner:=hex.EncodeToString(alice)
 row:=func(name string,height int64,position *SignedRegistrationPosition,prior uint64)RegisteredLaunch{
  p:=&LaunchFundingReceipt{Registration:position}
  if prior>0{p.Citizen=&CitizenAdmission{Owner:owner,PriorLaunches:prior}}
  return RegisteredLaunch{State:State{Record:policy.Record{Creator:owner,Denom:name}},
   Registration:Receipt{Height:height,Funding:p}}
 }
 first:=row("first",1,nil,0)
 second:=row("second",2,&SignedRegistrationPosition{TxIndex:0,MsgIndex:1},1)
 third:=row("third",2,&SignedRegistrationPosition{TxIndex:0,MsgIndex:2},2)
 require.NoError(t,auditCitizenRanks([]RegisteredLaunch{third,first,second}))
 second.Registration.Funding.Citizen.PriorLaunches=2
 require.Error(t,auditCitizenRanks([]RegisteredLaunch{first,second,third}))
 second.Registration.Funding.Citizen.PriorLaunches=1
 third.Registration.Funding.Citizen.PriorLaunches=1
 require.Error(t,auditCitizenRanks([]RegisteredLaunch{first,second,third}))
 // A legacy host record in the same block can precede either signed
 // record; the known ranks must still respect signed relative order.
 host:=row("host",2,nil,0)
 third.Registration.Funding.Citizen.PriorLaunches=3
 require.NoError(t,auditCitizenRanks([]RegisteredLaunch{host,third,second,first}))
 second.Registration.Funding.Citizen.PriorLaunches=3
 require.Error(t,auditCitizenRanks([]RegisteredLaunch{host,third,second,first}))
 second.Registration.Funding.Citizen.PriorLaunches=2
 third.Registration.Funding.Citizen.PriorLaunches=2
 require.Error(t,auditCitizenRanks([]RegisteredLaunch{host,third,second,first}))
 // Independent owner resets the lifetime rank.
 other:=row("other",1,nil,0)
 other.State.Record.Creator=hex.EncodeToString(bob)
 second.Registration.Funding.Citizen.PriorLaunches=1
 third.Registration.Funding.Citizen.PriorLaunches=2
 require.NoError(t,auditCitizenRanks([]RegisteredLaunch{other,first,second,third}))
}
