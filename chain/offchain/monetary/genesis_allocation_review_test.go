package monetary

import (
 "math/big"
 "strings"
 "testing"
)

func genesisAllocationFixture(t *testing.T)(GenesisAllocationManifest,LiquidityPolicyManifest,GenesisBankSnapshot,string){
 t.Helper()
 id:=LiquidityPolicyIdentity{ChainID:"fixture",GenesisHash:strings.Repeat("a",64),EngineHash:strings.Repeat("b",64),PoolID:"fixture-pool",BaseDenom:"uinpi",QuoteDenom:"liquidityquote",LPDenom:"liquiditylp",LPCustody:strings.Repeat("c",40),RosterHash:strings.Repeat("d",64)}
 policy,e:=BuildPlannedLiquidityPolicyManifest(id,LiquidityBudgetPolicy{Burst:"100",PerTx:"10"});if e!=nil{t.Fatal(e)}
 ph,e:=LiquidityPolicyManifestPin(policy);if e!=nil{t.Fatal(e)}
 // Synthetic amounts only, not a proposed validator or custody allocation.
 target,_:=budgetInt(PlannedGenesisUnits)
 matching:=new(big.Int).Mul(big.NewInt(100000000),unit)
 bonded:=new(big.Int).Mul(big.NewInt(4000000),unit)
 other:=new(big.Int).Mul(big.NewInt(1000000),unit)
 restricted:=new(big.Int).Sub(target,new(big.Int).Add(new(big.Int).Add(matching,bonded),other))
 m:=GenesisAllocationManifest{GenesisAllocationSchema,id.ChainID,id.GenesisHash,ph,"uinpi",[]GenesisAllocationRow{
  {strings.Repeat("1",40),"bonded",bonded.String()},
  {strings.Repeat("2",40),"matching",matching.String()},
  {strings.Repeat("3",40),"restricted",restricted.String()},
  {strings.Repeat("4",40),"other",other.String()},
 }}
 bank:=GenesisBankSnapshot{id.ChainID,id.GenesisHash,"uinpi",PlannedGenesisUnits,[]GenesisBankBalance{}}
 for i:=len(m.Accounts)-1;i>=0;i--{r:=m.Accounts[i];bank.Balances=append(bank.Balances,GenesisBankBalance{r.Address,r.Units})}
 pin,e:=GenesisAllocationPin(m);if e!=nil{t.Fatal(e)}
 return m,policy,bank,pin
}
func TestGenesisAllocationExactBankReview(t *testing.T){
 m,p,b,pin:=genesisAllocationFixture(t)
 got,e:=ReviewGenesisAllocations(m,pin,p,b);if e!=nil{t.Fatal(e)}
 if got.Total!=PlannedGenesisUnits||got.Bonded!=m.Accounts[0].Units||got.Matching!=m.Accounts[1].Units||got.Restricted!=m.Accounts[2].Units||got.Other!=m.Accounts[3].Units||got.GenesisCapReservation!=PlannedGenesisUnits||got.RemainingLiquidityCapacity!=p.InitialCapacity||!got.BankAmountsMatched||got.CustodyLockVerified||got.AllocationAuthorized||got.ProductionAuthorized{t.Fatal(got)}
 // An equivalent plan with changed roles cannot pass the original pin.
 m.Accounts[2].Role,m.Accounts[3].Role=m.Accounts[3].Role,m.Accounts[2].Role
 alternate,e:=GenesisAllocationPin(m);if e!=nil||alternate==pin{t.Fatal("role binding",e)}
 if _,e=ReviewGenesisAllocations(m,pin,p,b);e==nil{t.Fatal("substituted plan accepted")}
}
func TestGenesisAllocationRejectsInvalidManifest(t *testing.T){
 for name,change:=range map[string]func(*GenesisAllocationManifest){
  "duplicate address":func(m *GenesisAllocationManifest){m.Accounts[1].Address=m.Accounts[0].Address},
  "unsorted":func(m *GenesisAllocationManifest){m.Accounts[0],m.Accounts[1]=m.Accounts[1],m.Accounts[0]},
  "bad address":func(m *GenesisAllocationManifest){m.Accounts[0].Address=strings.Repeat("A",40)},
  "unknown role":func(m *GenesisAllocationManifest){m.Accounts[3].Role="mint"},
  "duplicate custody role":func(m *GenesisAllocationManifest){m.Accounts[3].Role="matching"},
  "no matching":func(m *GenesisAllocationManifest){m.Accounts[1].Role="other"},
  "no bonded":func(m *GenesisAllocationManifest){m.Accounts[0].Role="other"},
  "zero":func(m *GenesisAllocationManifest){m.Accounts[0].Units="0"},
  "leading zero":func(m *GenesisAllocationManifest){m.Accounts[0].Units="0"+m.Accounts[0].Units},
  "extra unit":func(m *GenesisAllocationManifest){n,_:=budgetInt(m.Accounts[2].Units);m.Accounts[2].Units=n.Add(n,big.NewInt(1)).String()},
  "matching over ceiling":func(m *GenesisAllocationManifest){n,_:=budgetInt(m.Accounts[1].Units);m.Accounts[1].Units=n.Add(n,big.NewInt(1)).String();n,_=budgetInt(m.Accounts[2].Units);m.Accounts[2].Units=n.Sub(n,big.NewInt(1)).String()},
  "sub-power bonded":func(m *GenesisAllocationManifest){n,_:=budgetInt(m.Accounts[0].Units);n.Sub(n,big.NewInt(1));m.Accounts[0].Units="1";r,_:=budgetInt(m.Accounts[2].Units);m.Accounts[2].Units=r.Add(r,n).String()},
  "wrong denom":func(m *GenesisAllocationManifest){m.Denom="stake"},
 }{t.Run(name,func(t *testing.T){m,_,_,_:=genesisAllocationFixture(t);change(&m);if _,e:=GenesisAllocationPin(m);e==nil{t.Fatal("invalid allocation accepted")}})}
}
func TestGenesisAllocationRejectsBankAndPolicySubstitution(t *testing.T){
 for name,change:=range map[string]func(*GenesisBankSnapshot){
  "foreign chain":func(b *GenesisBankSnapshot){b.ChainID="other"},
  "foreign genesis":func(b *GenesisBankSnapshot){b.GenesisHash=strings.Repeat("f",64)},
  "foreign denom":func(b *GenesisBankSnapshot){b.Denom="stake"},
  "wrong supply":func(b *GenesisBankSnapshot){b.Supply="1"},
  "duplicate":func(b *GenesisBankSnapshot){b.Balances[0]=b.Balances[1]},
  "missing":func(b *GenesisBankSnapshot){b.Balances=b.Balances[1:]},
  "foreign account":func(b *GenesisBankSnapshot){b.Balances[0].Address=strings.Repeat("9",40)},
  "balanced redistribution":func(b *GenesisBankSnapshot){n,_:=budgetInt(b.Balances[0].Units);b.Balances[0].Units=n.Add(n,big.NewInt(1)).String();n,_=budgetInt(b.Balances[1].Units);b.Balances[1].Units=n.Sub(n,big.NewInt(1)).String()},
 }{t.Run(name,func(t *testing.T){m,p,b,pin:=genesisAllocationFixture(t);change(&b);if _,e:=ReviewGenesisAllocations(m,pin,p,b);e==nil{t.Fatal("invalid bank snapshot accepted")}})}
 m,p,b,pin:=genesisAllocationFixture(t)
 for _,bad:=range []LiquidityPolicyManifest{func()LiquidityPolicyManifest{q:=p;q.Identity.ChainID="foreign";return q}(),func()LiquidityPolicyManifest{q:=p;q.InitialCapacity="14900000000000000000000000000";return q}(),func()LiquidityPolicyManifest{q:=p;q.Version="inpinity.liquidity-policy.review.v1";return q}()}{if _,e:=ReviewGenesisAllocations(m,pin,bad,b);e==nil{t.Fatal("substituted policy accepted")}}
}
