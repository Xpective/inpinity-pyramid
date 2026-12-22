package main

import "testing"

func TestLexicalSupplyInventory(t *testing.T){
 raw:=[]byte("package keeper\n// bank.MintCoins(x)\nfunc (k Keeper) BurnCoins() {}\nfunc (k Keeper) execute(){ k.bank.BurnCoins(); f:=k.bank.MintCoins; _=f; setSupply(); _=\"fake.BurnCoins()\" }\n")
 rows,err:=scan(ibcModule+"/modules/apps/transfer/keeper","relay.go",raw)
 if err!=nil{t.Fatal(err)}
 if len(rows)!=4{t.Fatalf("expected 4 references, got %+v",rows)}
 want:=[]string{"declaration","selector_call","selector_reference","direct_call"}
 for i,r:=range rows{
  if r.Kind!=want[i]||r.Review!="IBC_NATIVE_ESCROW_VOUCHER_SEPARATION_REVIEW"{t.Fatalf("unexpected row %+v",r)}
  if i>0&&r.Function!="Keeper.execute"{t.Fatalf("missing function context %+v",r)}
 }
 if _,err=scan(project,"bad.go",[]byte("not go"));err==nil{t.Fatal("invalid source accepted")}
}
