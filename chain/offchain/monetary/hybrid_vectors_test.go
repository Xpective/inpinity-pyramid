package monetary

import (
    "encoding/json"
    "math/big"
    "os"
    "testing"
)

// Independent integer reference. This is deliberately not a keeper or
// production settlement path. The Python study reuses its existing AMM.
func TestHybridLiquidityReferenceVectors(t *testing.T) {
    raw, err := os.ReadFile("../../scripts/fixtures/hybrid_liquidity_vectors_v1.json")
    if err != nil {
        t.Fatal(err)
    }
    var rows []struct {
        Amount, Amm, Vault, Output, Back string
        Rate int64
    }
    if err := json.Unmarshal(raw, &rows); err != nil {
        t.Fatal(err)
    }
    if len(rows) != 15 {
        t.Fatal("wrong vector count")
    }
    x := new(big.Int).Mul(big.NewInt(40000000), new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
    y := big.NewInt(20000000000)
    out := func(reserveOut, reserveIn, amount *big.Int) *big.Int {
        effective := new(big.Int).Mul(amount, big.NewInt(9970))
        denominator := new(big.Int).Add(new(big.Int).Mul(reserveIn, big.NewInt(10000)), effective)
        return new(big.Int).Quo(new(big.Int).Mul(reserveOut, effective), denominator)
    }
    rates := []int64{0,3141,10000,16180,31410}
    amounts := []int64{100000000,1000000000,10000000000}
    for i, row := range rows {
        n, ok := new(big.Int).SetString(row.Amount,10)
        if !ok || n.Cmp(big.NewInt(amounts[i/5])) != 0 || row.Rate != rates[i%5] {
            t.Fatal("invalid fixture", i)
        }
        q := new(big.Int).Quo(new(big.Int).Mul(n,big.NewInt(row.Rate)),big.NewInt(1000000))
        b := out(x,y,n)
        a := out(x,y,new(big.Int).Sub(n,q))
        v := new(big.Int).Sub(b,a)
        xx := new(big.Int).Sub(x,a)
        yy := new(big.Int).Add(y,n)
        back := out(yy,xx,b)
        if a.String()!=row.Amm || v.String()!=row.Vault || b.String()!=row.Output || back.String()!=row.Back {
            t.Fatal("cross-language mismatch",i)
        }
        if v.Sign()<0 || back.Cmp(n)>0 ||
            new(big.Int).Mul(xx,yy).Cmp(new(big.Int).Mul(x,y))<0 ||
            new(big.Int).Add(x,v).Cmp(new(big.Int).Add(xx,b))!=0 {
            t.Fatal("invariant",i)
        }
    }
}
