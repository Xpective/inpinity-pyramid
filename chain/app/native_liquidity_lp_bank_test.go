package app

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "strings"
 "testing"
 "time"

 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/stretchr/testify/require"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/liquidityproof"
)

// Ordinary disposable SDK only. Synthetic LP units are supplied at
// fixture Genesis, not minted by a pool. No production lock or permission.
func TestNativeLiquidityLPBankProofReview(t *testing.T) {
 genesis,_:=loadProductionGenesis(t)
 config:=simtestutil.DefaultStartUpConfig();defer config.DB.Close()
 vals,err:=config.ValidatorSet();require.NoError(t,err)
 owner:=config.GenesisAccounts[0]
 db:=dbm.NewMemDB();defer db.Close()
 key:=storetypes.NewKVStoreKey(liquidityproof.Store)
 a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir()},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key)})
 k:=nativeFixtureLedger{key,a.BankKeeper}
 initial:=reviewAmount("40000000000000000000000000")
 quote:=sdkmath.NewInt(20000000000)
 shares:=sdkmath.NewInt(100000)
 extras:=sdk.NewCoins(sdk.NewCoin(nativeFixtureDenom,initial),sdk.NewCoin(reviewQuoteDenom,quote),sdk.NewCoin(liquidityproof.LPDenom,shares))
 state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),vals,
 []authtypes.GenesisAccount{owner.GenesisAccount},
 banktypes.Balance{Address:owner.GetAddress().String(),Coins:owner.Coins.Add(extras...)})
 require.NoError(t,err)
 state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,err:=json.Marshal(state);require.NoError(t,err)
 start:=time.Unix(1700000000,0).UTC();params:=*simtestutil.DefaultConsensusParams
 _,err=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,err)
 commit:=func(height int64){
  t.Helper()
  _,e:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:height,Time:start.Add(time.Duration(height)*time.Second),NextValidatorsHash:vals.Hash()});require.NoError(t,e)
  _,e=a.Commit();require.NoError(t,e)
 }
 commit(1)
 ctx:=a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:1})
 pool:=liquidityproof.PoolAddress();custody:=liquidityproof.LPCustodyAddress()
 require.NoError(t,k.Bank.SendCoins(ctx,owner.GetAddress(),pool,reviewCoin(nativeFixtureDenom,initial)))
 require.NoError(t,k.Bank.SendCoins(ctx,owner.GetAddress(),pool,reviewCoin(reviewQuoteDenom,quote)))
 require.NoError(t,k.Bank.SendCoins(ctx,owner.GetAddress(),custody,reviewCoin(liquidityproof.LPDenom,shares)))
 g:=sha256.Sum256(raw)
 policyID:=monetary.LiquidityPolicyIdentity{
  ChainID:restoreChain,GenesisHash:hex.EncodeToString(g[:]),EngineHash:strings.Repeat("a",64),
  PoolID:liquidityproof.Pool,BaseDenom:liquidityproof.Base,QuoteDenom:liquidityproof.Quote,LPDenom:liquidityproof.LPDenom,
  LPCustody:hex.EncodeToString(custody),RosterHash:strings.Repeat("b",64),
 }
 // Zero allocation capacity: this proof test never funds any Hybrid budget.
 policy,err:=monetary.BuildLiquidityPolicyManifest(policyID,monetary.LiquidityBudgetPolicy{Burst:"100",PerTx:"10"},"0")
 require.NoError(t,err)
 pin,err:=monetary.LiquidityPolicyManifestPin(policy);require.NoError(t,err)
 id:=liquidityproof.Identity{ChainID:restoreChain,GenesisHash:policyID.GenesisHash,PolicyHash:pin,StateHeight:2,Ordinal:1}
 lp:=liquidityproof.Record{Identity:id,PoolID:liquidityproof.Pool,BaseDenom:liquidityproof.Base,QuoteDenom:liquidityproof.Quote,Shares:shares.String(),LockedShares:shares.String()}
 require.NoError(t,nativeFixtureWrite(ctx,key,[]byte(liquidityproof.LPKey),lp))
 commit(2)
 sk,ck,err:=liquidityproof.LPBankKeys();require.NoError(t,err)
 read:=func(height int64,key []byte)liquidityproof.Value{
  t.Helper()
  r,e:=a.Query(context.Background(),&abci.RequestQuery{Path:"/store/"+banktypes.StoreKey+"/key",Data:key,Height:height,Prove:true})
  require.NoError(t,e);require.Zero(t,r.Code,r.Log);require.Equal(t,height,r.Height)
  return liquidityproof.Value{Key:r.Key,Value:r.Value,Proof:r.ProofOps}
 }
 p:=readLiquidityFixtureProofs(t,a,id)
 evidence:=liquidityproof.LPBankEvidence{Supply:read(2,sk),Custody:read(2,ck)}
 root:=append([]byte(nil),a.LastCommitID().Hash...)
 verified,err:=liquidityproof.VerifyLPBankReview(root,id,p,evidence,policy,pin)
 require.NoError(t,err);require.True(t,verified.FullCustody)
 require.False(t,verified.WithdrawalLockVerified);require.False(t,verified.ProductionAuthorized)
 require.Equal(t,shares.String(),verified.Supply);require.Equal(t,shares.String(),verified.Custody)
 _,err=liquidityproof.VerifyLPBankReview(root,id,p,evidence,policy,strings.Repeat("0",64));require.Error(t,err)
 _,err=liquidityproof.VerifyLPBankReview(root,id,p,liquidityproof.LPBankEvidence{Supply:evidence.Custody,Custody:evidence.Supply},policy,pin);require.Error(t,err)
 bad:=evidence;bad.Custody.Value=[]byte("99999")
 _,err=liquidityproof.VerifyLPBankReview(root,id,p,bad,policy,pin);require.Error(t,err)
 // Demonstrate why full custody is not a lock: a test-only raw bank
 // transfer is possible. It must NOT qualify as full protocol custody.
 ctx=a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:2})
 require.NoError(t,k.Bank.SendCoins(ctx,custody,owner.GetAddress(),reviewCoin(liquidityproof.LPDenom,sdkmath.OneInt())))
 id.StateHeight=3
 lp.Identity=id
 // First retain the stale full-custody assertion to exercise mismatch.
 require.NoError(t,nativeFixtureWrite(ctx,key,[]byte(liquidityproof.LPKey),lp))
 commit(3)
 p3:=readLiquidityFixtureProofs(t,a,id)
 e3:=liquidityproof.LPBankEvidence{Supply:read(3,sk),Custody:read(3,ck)}
 root3:=append([]byte(nil),a.LastCommitID().Hash...)
 _,err=liquidityproof.VerifyLPBankReview(root3,id,p3,e3,policy,pin);require.Error(t,err)
 _,err=liquidityproof.VerifyLPBankReview(root3,id,p3,evidence,policy,pin);require.Error(t,err)
 ctx=a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:3})
 id.StateHeight=4;lp.Identity=id;lp.LockedShares="99999"
 require.NoError(t,nativeFixtureWrite(ctx,key,[]byte(liquidityproof.LPKey),lp))
 commit(4)
 result,err:=liquidityproof.VerifyLPBankReview(a.LastCommitID().Hash,id,readLiquidityFixtureProofs(t,a,id),
 liquidityproof.LPBankEvidence{Supply:read(4,sk),Custody:read(4,ck)},policy,pin)
 require.NoError(t,err);require.False(t,result.FullCustody)
 require.Equal(t,"99999",result.Custody);require.Equal(t,"100000",result.Supply)
 require.False(t,result.WithdrawalLockVerified);require.False(t,result.ProductionAuthorized)
}
