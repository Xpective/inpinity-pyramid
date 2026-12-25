package liquidityproof

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"

 "cosmossdk.io/collections"
 sdk "github.com/cosmos/cosmos-sdk/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// Separate fixture denomination and custody address, never production LP.
const LPDenom = "liquiditylp"

func LPCustodyAddress() sdk.AccAddress {
 h:=sha256.Sum256([]byte("inpinity.native-fixture.v1/liquidity-lp-custody"))
 return sdk.AccAddress(h[:20])
}

type LPBankEvidence struct {
 Supply, Custody Value
}

type LPBankReview struct {
 Snapshot monetary.LiquidityPoolSnapshot
 Supply, Custody, PolicyHash string
 FullCustody bool
 // Balance proofs alone never demonstrate an enforced lock.
 WithdrawalLockVerified, ProductionAuthorized bool
}

// LPBankKeys exposes only the two fixed review keys.
func LPBankKeys()(supply,custody []byte,err error){
 supply,err=collections.EncodeKeyWithPrefix(banktypes.SupplyKey.Bytes(),collections.StringKey,LPDenom)
 if err!=nil{return}
 custody,err=collections.EncodeKeyWithPrefix(banktypes.BalancesPrefix.Bytes(),
  collections.PairKeyCodec(sdk.AccAddressKey,collections.StringKey),collections.Join(LPCustodyAddress(),LPDenom))
 return
}

// VerifyLPBankReview requires all five memberships under one independently
// authenticated AppHash and an independently selected full policy pin.
// It cannot authenticate the root, prove withdrawal restrictions or grant
// a positive Hybrid rate. Zero custody (non-membership) is unsupported.
func VerifyLPBankReview(root []byte,id Identity,p Evidence,lp LPBankEvidence,
 policy monetary.LiquidityPolicyManifest,expectedPin string)(LPBankReview,error){
 var empty LPBankReview
 pin,err:=monetary.LiquidityPolicyManifestPin(policy)
 if err!=nil{return empty,err}
 pi:=policy.Identity
 if !hashPattern.MatchString(expectedPin)||pin!=expectedPin||id.PolicyHash!=pin||
  pi.ChainID!=id.ChainID||pi.GenesisHash!=id.GenesisHash||pi.PoolID!=Pool||
  pi.BaseDenom!=Base||pi.QuoteDenom!=Quote||pi.LPDenom!=LPDenom||
  pi.LPCustody!=hex.EncodeToString(LPCustodyAddress()){
  return empty,fmt.Errorf("LP proof policy identity mismatch")
 }
 snapshot,err:=Verify(root,id,p);if err!=nil{return empty,err}
 sk,ck,err:=LPBankKeys();if err!=nil{return empty,err}
 if err=membership(root,banktypes.StoreKey,sk,lp.Supply,1024);err!=nil{return empty,err}
 if err=membership(root,banktypes.StoreKey,ck,lp.Custody,1024);err!=nil{return empty,err}
 s,err:=sdk.IntValue.Decode(lp.Supply.Value);if err!=nil{return empty,err}
 c,err:=banktypes.BalanceValueCodec.Decode(lp.Custody.Value);if err!=nil{return empty,err}
 if s.IsNil()||c.IsNil()||!s.IsPositive()||!c.IsPositive(){
  return empty,fmt.Errorf("unsupported LP bank balance")
 }
 full,err:=monetary.ReviewLiquidityLPCoverage(snapshot,s.String(),c.String())
 if err!=nil{return empty,err}
 return LPBankReview{Snapshot:snapshot,Supply:s.String(),Custody:c.String(),PolicyHash:pin,FullCustody:full},nil
}
