package eligibility
import(
 "encoding/hex"
 "strings"
 "testing"
 sdkmath "cosmossdk.io/math"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)
type fixture struct{score uint32;rows map[uint64]Observed}
func(f fixture)Score(Fund)(uint32,error){return f.score,nil}
func(f fixture)Transaction(_ Fund,i uint64)(Observed,error){return f.rows[i],nil}
func TestAdmissionSignatureAndCommittedEvidence(t *testing.T){
 fund:=Fund{"fixture-1",strings.Repeat("a",64),strings.Repeat("b",64),rarity.PolicyV1,100,100,100}
 makeClaim:=func(i uint64,h string)(Signed,Observed){
  priv:=secp256k1.GenPrivKey()
  r:=Receipt{fund,h,hex.EncodeToString(priv.PubKey().Address()),i}
  raw,err:=r.SignBytes();require.NoError(t,err)
  sig,err:=priv.Sign(raw);require.NoError(t,err)
  return Signed{r,priv.PubKey().Bytes(),sig},Observed{r,0,sdkmath.NewInt(2),"uinpi",true}
 }
 a,oa:=makeClaim(0,strings.Repeat("c",64));b,ob:=makeClaim(1,strings.Repeat("d",64))
 f:=fixture{195,map[uint64]Observed{0:oa,1:ob}}
 out,err:=Admit(f,fund,"uinpi",sdkmath.OneInt(),[]Signed{b,a});require.NoError(t,err);require.Equal(t,a.Receipt.Owner,out[0].Owner)
 reject:=func(claims ...Signed){_,err:=Admit(f,fund,"uinpi",sdkmath.OneInt(),claims);require.Error(t,err)}
 reject(a,a)
 bad:=a;bad.Signature=append([]byte(nil),a.Signature...);bad.Signature[0]^=1;reject(bad)
 f.rows[0]=Observed{oa.Receipt,1,oa.PaidFee,"uinpi",true};reject(a)
 f.rows[0]=Observed{oa.Receipt,0,sdkmath.ZeroInt(),"uinpi",true};reject(a)
 f.rows[0]=Observed{oa.Receipt,0,oa.PaidFee,"uinpi",false};reject(a)
 f.rows[0]=oa;f.score=190;reject(a)
 f.score=195;fund.BlockHash=strings.Repeat("f",64);reject(a)
}
