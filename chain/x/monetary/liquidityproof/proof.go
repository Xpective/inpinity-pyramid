// Package liquidityproof verifies an isolated liquidity fixture's committed
// bank balances and LP record. It cannot authorize production trading.
package liquidityproof

import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "regexp"

 "cosmossdk.io/collections"
 cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
 cmtcrypto "github.com/cometbft/cometbft/proto/tendermint/crypto"
 "github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

const Store = "native_liquidity_review"
const Base = "nativefixture"
const Quote = "liquidityquote"
const Pool = "fixture-pool"
const LPKey = "liquidity/lp/v1"

type Value struct { Key, Value []byte; Proof *cmtcrypto.ProofOps }
type Evidence struct { Base, Quote, LP Value }

// Identity is independently selected. GenesisHash is a binding to the
// selected fixture, not evidence that the actual genesis was verified.
type Identity struct {
 ChainID, GenesisHash, PolicyHash string
 StateHeight int64
 Ordinal uint64
}
type Record struct {
 Identity Identity
 PoolID, BaseDenom, QuoteDenom string
 Shares, LockedShares string
}

var hashPattern = regexp.MustCompile("^[0-9a-f]{64}$")

func PoolAddress() sdk.AccAddress {
 h:=sha256.Sum256([]byte("inpinity.native-fixture.v1/liquidity-pool"))
 return sdk.AccAddress(h[:20])
}
func BankKey(denom string)([]byte,error){
 if denom!=Base&&denom!=Quote{return nil,fmt.Errorf("unsupported fixture denomination")}
 return collections.EncodeKeyWithPrefix(banktypes.BalancesPrefix.Bytes(),
  collections.PairKeyCodec(sdk.AccAddressKey,collections.StringKey),collections.Join(PoolAddress(),denom))
}
func membership(root []byte,store string,key []byte,v Value,max int)error{
 if len(root)!=32||!bytes.Equal(key,v.Key)||len(v.Value)==0||len(v.Value)>max||v.Proof==nil||len(v.Proof.Ops)!=2{return fmt.Errorf("invalid liquidity membership")}
 if v.Proof.Ops[0].Type!=storetypes.ProofOpIAVLCommitment||v.Proof.Ops[1].Type!=storetypes.ProofOpSimpleMerkleCommitment{return fmt.Errorf("liquidity proof types")}
 for _,op:=range v.Proof.Ops{if len(op.Data)==0||len(op.Data)>4*1024*1024{return fmt.Errorf("liquidity proof budget")}}
 path:=cmtmerkle.KeyPath{}.AppendKey([]byte(store),cmtmerkle.KeyEncodingURL).AppendKey(key,cmtmerkle.KeyEncodingHex)
 return rootmulti.DefaultProofRuntime().VerifyValue(v.Proof,root,path.String(),v.Value)
}

// Verify requires a separately authenticated AppHash after StateHeight.
// Only positive balances are supported. The LP record is a fixture
// ownership assertion, not an actual minted LP-token supply proof.
func Verify(root []byte,id Identity,p Evidence)(monetary.LiquidityPoolSnapshot,error){
 var empty monetary.LiquidityPoolSnapshot
 if id.ChainID==""||len(id.ChainID)>128||!hashPattern.MatchString(id.GenesisHash)||!hashPattern.MatchString(id.PolicyHash)||id.StateHeight<1||id.Ordinal==0{return empty,fmt.Errorf("liquidity proof identity")}
 bk,err:=BankKey(Base);if err!=nil{return empty,err}
 qk,err:=BankKey(Quote);if err!=nil{return empty,err}
 if err=membership(root,banktypes.StoreKey,bk,p.Base,1024);err!=nil{return empty,err}
 if err=membership(root,banktypes.StoreKey,qk,p.Quote,1024);err!=nil{return empty,err}
 if err=membership(root,Store,[]byte(LPKey),p.LP,4096);err!=nil{return empty,err}
 x,err:=banktypes.BalanceValueCodec.Decode(p.Base.Value);if err!=nil{return empty,err}
 y,err:=banktypes.BalanceValueCodec.Decode(p.Quote.Value);if err!=nil{return empty,err}
 if x.IsNil()||y.IsNil()||!x.IsPositive()||!y.IsPositive(){return empty,fmt.Errorf("invalid reserve amount")}
 var r Record
 if err=json.Unmarshal(p.LP.Value,&r);err!=nil{return empty,err}
 canonical,err:=json.Marshal(r);if err!=nil{return empty,err}
 if !bytes.Equal(canonical,p.LP.Value)||r.Identity!=id||r.PoolID!=Pool||r.BaseDenom!=Base||r.QuoteDenom!=Quote{return empty,fmt.Errorf("LP fixture identity mismatch")}
 s:=monetary.LiquidityPoolSnapshot{BaseReserve:x.String(),QuoteReserve:y.String(),Shares:r.Shares,LockedShares:r.LockedShares}
 if _,err=monetary.LiquiditySnapshotPin(s);err!=nil{return empty,err}
 return s,nil
}
