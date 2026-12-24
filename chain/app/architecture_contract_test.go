package app

import "testing"

const reviewMoney="inpinity_monetary"
var reviewBurners=[]string{"transfer","gov","bonded_tokens_pool","not_bonded_tokens_pool","key_rotation_fixture"}

func boundaryFixture(native bool) ArchitectureProfile {
 modules:=[]string{"auth","bank","staking","mint","distribution","gov","upgrade","pyramid","chain","ibc","transfer","interchainaccounts"}
 p:=ArchitectureProfile{Modules:modules,Genesis:append([]string{},modules...),StoreProbes:[]string{"pyramid","chain"},Versions:map[string]uint64{"pyramid":1,"chain":1},AccountPermissions:map[string][]string{"mint":{"minter"},"transfer":{"minter","burner"},"gov":{"burner"},"bonded_tokens_pool":{"burner","staking"},"not_bonded_tokens_pool":{"burner","staking"},"key_rotation_fixture":{"burner"}},DefaultBondDenom:"stake"}
 if native{p.Modules=append(p.Modules,reviewMoney);p.Versions[reviewMoney]=1;p.StoreProbes=append(p.StoreProbes,reviewMoney);p.AccountPermissions["mint"]=nil;p.AccountPermissions[reviewMoney]=[]string{"minter","burner"};p.DefaultBondDenom="uinpi"}
 return p
}

func TestArchitectureBoundaryContract(t *testing.T){
 for _,native:=range []bool{false,true}{
  if err:=validateArchitectureBoundary(boundaryFixture(native),native,reviewMoney,reviewBurners);err!=nil{t.Fatal(err)}
 }
 cases:=[]struct{name string;native bool;mutate func(*ArchitectureProfile)}{
  {"duplicate module",false,func(p *ArchitectureProfile){p.Modules=append(p.Modules,"pyramid")}},
  {"missing genesis",false,func(p *ArchitectureProfile){p.Genesis=nil}},
  {"missing core store",false,func(p *ArchitectureProfile){p.StoreProbes=nil}},
  {"changed core version",false,func(p *ArchitectureProfile){p.Versions["pyramid"]=2}},
  {"creator registration",false,func(p *ArchitectureProfile){p.Modules=append(p.Modules,"creator_fixture")}},
  {"unapproved EVM genesis",true,func(p *ArchitectureProfile){p.Genesis=append(p.Genesis,"evm")}},
  {"unapproved wasm module",false,func(p *ArchitectureProfile){p.Modules=append(p.Modules,"wasm")}},
  {"unapproved SVM version",true,func(p *ArchitectureProfile){p.Versions["svm"]=1}},
  {"unapproved fee market store",true,func(p *ArchitectureProfile){p.StoreProbes=append(p.StoreProbes,"feemarket")}},
  {"unapproved ERC20 module account",true,func(p *ArchitectureProfile){p.AccountPermissions["erc20"]=nil}},
  {"tokenfactory account",true,func(p *ArchitectureProfile){p.AccountPermissions["tokenfactory"]=nil}},
  {"ordinary native vault",false,func(p *ArchitectureProfile){p.AccountPermissions[reviewMoney+"_vault"]=nil}},
  {"ordinary native store",false,func(p *ArchitectureProfile){p.StoreProbes=append(p.StoreProbes,reviewMoney)}},
  {"native missing store",true,func(p *ArchitectureProfile){p.StoreProbes=p.StoreProbes[:2]}},
  {"native wrong denom",true,func(p *ArchitectureProfile){p.DefaultBondDenom="stake"}},
  {"native legacy mint",true,func(p *ArchitectureProfile){p.AccountPermissions["mint"]=[]string{"minter"}}},
  {"native missing legacy account",true,func(p *ArchitectureProfile){delete(p.AccountPermissions,"mint")}},
  {"native duplicate mint permission",true,func(p *ArchitectureProfile){p.AccountPermissions[reviewMoney]=[]string{"minter","burner","minter"}}},
  {"unknown minter",false,func(p *ArchitectureProfile){p.AccountPermissions["other"]=[]string{"minter"}}},
  {"unknown burner",true,func(p *ArchitectureProfile){p.AccountPermissions["other"]=[]string{"burner"}}},
  {"missing transfer",true,func(p *ArchitectureProfile){delete(p.AccountPermissions,"transfer")}},
  {"missing key rotation burner",true,func(p *ArchitectureProfile){p.AccountPermissions["key_rotation_fixture"]=nil}},
 }
 for _,c:=range cases{t.Run(c.name,func(t *testing.T){p:=boundaryFixture(c.native);c.mutate(&p);if err:=validateArchitectureBoundary(p,c.native,reviewMoney,reviewBurners);err==nil{t.Fatal("unexpected admission")}})}
}
