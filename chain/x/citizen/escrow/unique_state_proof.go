package escrow

import (
	"bytes"
	"cosmossdk.io/collections"
	"encoding/hex"
	"fmt"
	cmtmerkle "github.com/cometbft/cometbft/crypto/merkle"
	cmtcrypto "github.com/cometbft/cometbft/proto/tendermint/crypto"
	"github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"math"
)

// UniqueProofHead must be independently authenticated by a light-client host.
// HeaderHeight is H+1 for state committed after H; BlockTime is the verified
// timestamp of H, not the timestamp of H+1 or the wall clock.
// This verifier supports the isolated native Citizen fixture only.
type UniqueProofHead struct {
	ChainID, GenesisHash                 string
	StateHeight, HeaderHeight, BlockTime int64
	AppHash                              []byte
}
type UniqueStateValue struct {
	Key, Value []byte
	Proof      *cmtcrypto.ProofOps
}
type UniqueStateProof struct{ Profile, History, Binding, Vault, Supply UniqueStateValue }

func UniqueProofKeys(owner sdk.AccAddress) (profile, history, binding, vault, supply []byte, err error) {
	if len(owner) != 20 {
		err = fmt.Errorf("invalid Citizen owner")
		return
	}
	profile = []byte(nativeProfileKey)
	history = bytes.Clone(owner)
	binding = NativeVault(owner)
	vault, err = collections.EncodeKeyWithPrefix(banktypes.BalancesPrefix.Bytes(), collections.PairKeyCodec(sdk.AccAddressKey, collections.StringKey), collections.Join(NativeVault(owner), lock.NativeDenom))
	if err != nil {
		return
	}
	supply, err = collections.EncodeKeyWithPrefix(banktypes.SupplyKey.Bytes(), collections.StringKey, lock.NativeDenom)
	return
}

func uniqueMembership(root []byte, store string, key []byte, v UniqueStateValue, max int) error {
	if len(root) != 32 || !bytes.Equal(key, v.Key) || len(v.Value) == 0 || len(v.Value) > max || v.Proof == nil || len(v.Proof.Ops) != 2 {
		return fmt.Errorf("invalid Citizen proof envelope")
	}
	if v.Proof.Ops[0].Type != storetypes.ProofOpIAVLCommitment || v.Proof.Ops[1].Type != storetypes.ProofOpSimpleMerkleCommitment {
		return fmt.Errorf("invalid Citizen proof type")
	}
	for _, op := range v.Proof.Ops {
		if len(op.Data) == 0 || len(op.Data) > 4*1024*1024 {
			return fmt.Errorf("Citizen proof budget")
		}
	}
	path := cmtmerkle.KeyPath{}.AppendKey([]byte(store), cmtmerkle.KeyEncodingURL).AppendKey(key, cmtmerkle.KeyEncodingHex)
	return rootmulti.DefaultProofRuntime().VerifyValue(v.Proof, root, path.String(), v.Value)
}

// VerifyUniqueState verifies five memberships at one trusted state root, then
// replays the exact native lock history. It proves neither header authenticity
// nor freshness nor wallet ownership; the host must verify all three before
// calling the Python gateway. An absent, refunded or underfunded lock fails.
func VerifyUniqueState(h UniqueProofHead, owner sdk.AccAddress, p UniqueStateProof) (UniqueAccessView, error) {
	var out UniqueAccessView
	genesis, e := hex.DecodeString(h.GenesisHash)
	if e != nil || len(genesis) != 32 || hex.EncodeToString(genesis) != h.GenesisHash || bytes.Equal(genesis, make([]byte, 32)) || len(h.ChainID) == 0 || len(h.ChainID) > 128 || len(h.AppHash) != 32 || bytes.Equal(h.AppHash, make([]byte, 32)) || h.StateHeight <= 0 || h.StateHeight == math.MaxInt64 || h.HeaderHeight != h.StateHeight+1 || h.BlockTime <= 0 {
		return out, fmt.Errorf("invalid trusted Citizen head")
	}
	profile, history, binding, vault, supply, e := UniqueProofKeys(owner)
	if e != nil {
		return out, e
	}
	for _, r := range []struct {
		store string
		key   []byte
		value UniqueStateValue
		max   int
	}{
		{NativeFixtureStore, profile, p.Profile, 128}, {NativeFixtureStore, history, p.History, 8 * lock.NativeHistoryLimit}, {NativeFixtureStore, binding, p.Binding, 20},
		{banktypes.StoreKey, vault, p.Vault, 1024}, {banktypes.StoreKey, supply, p.Supply, 1024},
	} {
		if e = uniqueMembership(h.AppHash, r.store, r.key, r.value, r.max); e != nil {
			return out, e
		}
	}
	if string(p.Profile.Value) != h.ChainID || !bytes.Equal(p.Binding.Value, owner) {
		return out, fmt.Errorf("Citizen profile or owner binding mismatch")
	}
	_, b, e := lock.NativeHistory(hex.EncodeToString(owner), p.History.Value, h.BlockTime)
	if e != nil || !b.Eligible {
		return out, fmt.Errorf("Citizen lock is not mature")
	}
	held, e := banktypes.BalanceValueCodec.Decode(p.Vault.Value)
	if e != nil {
		return out, e
	}
	total, e := sdk.IntValue.Decode(p.Supply.Value)
	if e != nil {
		return out, e
	}
	if held.IsNil() || total.IsNil() || held.LT(NativeDeposit().Amount) || total.LT(held) {
		return out, fmt.Errorf("Citizen custody not covered")
	}
	return UniqueAccessView{Owner: hex.EncodeToString(owner), ChainID: h.ChainID, Denom: lock.NativeDenom, VaultUnits: held.String(), Height: h.StateHeight, BlockTime: h.BlockTime, LockSince: b.Since, Eligible: true}, nil
}

// VerifyUniqueGatewayView returns the exact existing UniqueService view
// shape. It must remain inside the trusted service process; possession of
// the JSON alone is not a proof, authenticated session, or access token.
func VerifyUniqueGatewayView(h UniqueProofHead, owner sdk.AccAddress, p UniqueStateProof) (map[string]any, error) {
	v, e := VerifyUniqueState(h, owner, p)
	if e != nil {
		return nil, e
	}
	return map[string]any{"owner": v.Owner, "chain_id": v.ChainID, "genesis_hash": h.GenesisHash, "height": v.Height, "app_hash": hex.EncodeToString(h.AppHash), "block_time": v.BlockTime, "lock_since": v.LockSince, "vault_units": v.VaultUnits, "denom": v.Denom, "eligible": v.Eligible}, nil
}

// VerifyUniqueCheckpointClaim binds ONE mature Citizen fixture claim and
// its exact vault balance and native supply to a pinned common observation.
// Other balances/claims and the module digest are not authenticated here.
// The host still authenticates the header, owner and snapshot completeness.
func VerifyUniqueCheckpointClaim(h UniqueProofHead, owner sdk.AccAddress,p UniqueStateProof,s monetary.NativeCheckpointReview,pin string)error{
 v,err:=VerifyUniqueState(h,owner,p);if err!=nil{return err}
 id:=monetary.NativeCheckpointIdentity{ChainID:h.ChainID,GenesisHash:h.GenesisHash,AppHash:hex.EncodeToString(h.AppHash),StateHeight:h.StateHeight}
 if err=monetary.VerifyNativeCheckpoint(s,id,pin);err!=nil{return err}
 total,err:=sdk.IntValue.Decode(p.Supply.Value);if err!=nil{return err}
 vault:=hex.EncodeToString(NativeVault(owner))
 if s.State.Bank.Supply!=total.String()||s.State.Bank.Balances[vault]!=v.VaultUnits{return fmt.Errorf("Citizen checkpoint bank mismatch")}
 claim:=monetary.NativeCustodyClaim{ID:"citizen/"+v.Owner,Module:"citizen",Custody:vault,Owner:v.Owner,Units:NativeDeposit().Amount.String()}
 for _,r:=range s.State.Claims{
  if r.ID==claim.ID{
   if r!=claim{return fmt.Errorf("Citizen checkpoint claim mismatch")}
   return nil
  }
 }
 return fmt.Errorf("Citizen checkpoint claim missing")
}
