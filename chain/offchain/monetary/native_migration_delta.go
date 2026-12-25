package monetary

import (
 "fmt"
 "math/big"
)

// NativeMonetaryCounters are cumulative native base-unit observations.
// No fee transfers are inferred from supply changes.
type NativeMonetaryCounters struct {
 Gross, RegularBurned, ExternalBurned, Supply, RarityReserve string
}

func parseMigrationCounters(c NativeMonetaryCounters)([]*big.Int,error){
 values:=[]string{c.Gross,c.RegularBurned,c.ExternalBurned,c.Supply,c.RarityReserve}
 out:=make([]*big.Int,len(values))
 for i,v:=range values{n,e:=evmNativeInt(v);if e!=nil{return nil,e};out[i]=n}
 if new(big.Int).Sub(new(big.Int).Sub(out[0],out[1]),out[2]).Cmp(out[3])!=0||out[4].Cmp(out[3])>0{return nil,fmt.Errorf("migration monetary conservation")}
 return out,nil
}

// ReviewNativeMigrationDelta checks a narrow scheduled no-economic-change
// migration across advancing heights. expected contains independently
// established cumulative counter deltas for ordinary blocks, including
// separately authorized external burns (zero in the existing drill).
// Rarity reserve must not decline in this profile. Fees are supply neutral;
// individual fee transfers and migration provenance require other evidence.
func ReviewNativeMigrationDelta(before,after,expected NativeMonetaryCounters)error{
 a,e:=parseMigrationCounters(before);if e!=nil{return e}
 b,e:=parseMigrationCounters(after);if e!=nil{return e}
 d,e:=parseMigrationCounters(expected);if e!=nil{return e}
 for i:=range a{
  if new(big.Int).Sub(b[i],a[i]).Cmp(d[i])!=0{return fmt.Errorf("unexpected migration monetary delta: field %d",i)}
 }
 return nil
}

// ReviewNativeCheckpointMonetary binds separately proven monetary values
// to the same pinned checkpoint. It does not authenticate the remaining
// inventory, claims, module digest or the supplied proof source itself.
func ReviewNativeCheckpointMonetary(s NativeCheckpointReview,id NativeCheckpointIdentity,pin,provenSupply,rarityAccount,provenRarity string)error{
 if err:=VerifyNativeCheckpoint(s,id,pin);err!=nil{return err}
 n,e:=evmNativeInt(provenRarity);if e!=nil||n.Sign()<=0||!evmNativeAddress.MatchString(rarityAccount){return fmt.Errorf("invalid proven reserve")}
 if s.State.Bank.Supply!=provenSupply||s.State.Bank.Balances[rarityAccount]!=provenRarity{return fmt.Errorf("proven monetary checkpoint mismatch")}
 return nil
}
