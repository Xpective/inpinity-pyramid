package keeper

import (
 "strings"
 "testing"
)
func TestCanonicalIBCVoucherDenom(t *testing.T){
 for _,d:=range []string{"uinpi","stake","inpi","factory/abc/token","ibc/","ibc/"+strings.Repeat("a",64),"IBC/"+strings.Repeat("A",64),"ibc/"+strings.Repeat("G",64),"ibc/"+strings.Repeat("A",63)}{
  if voucherDenom(d){t.Fatalf("invalid voucher accepted: %s",d)}
 }
 if !voucherDenom("ibc/"+strings.Repeat("A1",32)){t.Fatal("canonical voucher rejected")}
}
