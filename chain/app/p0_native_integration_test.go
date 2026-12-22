//go:build p0_integration

package app

import(
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/rand"
 "testing"
 "time"

 "cosmossdk.io/collections"
 "cosmossdk.io/log/v2"
 sdkmath "cosmossdk.io/math"
 abci "github.com/cometbft/cometbft/abci/types"
 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 dbm "github.com/cosmos/cosmos-db"
 "github.com/cosmos/cosmos-sdk/baseapp"
 "github.com/cosmos/cosmos-sdk/client/flags"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 "github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
 "github.com/cosmos/cosmos-sdk/runtime"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/cosmos/cosmos-sdk/types/module"
 upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
 govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
 govkeeper "github.com/cosmos/cosmos-sdk/x/gov/keeper"
 stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
 minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
 moneyModule "github.com/xpective/inpinity-pyramid/chain/x/monetary/module"
 "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"
)
const p0Denom="uinpi"
func p0Amount(t *testing.T,s string)sdkmath.Int{
 t.Helper();n,e:=monetary.Parse(s);require.NoError(t,e);return sdkmath.NewIntFromBigInt(n)
}
func p0Coins(n sdkmath.Int)sdk.Coins{return sdk.NewCoins(sdk.NewCoin(p0Denom,n))}
type p0Resolver struct{score uint32; row eligibility.Observed}
func(r p0Resolver)Score(f eligibility.Fund)(uint32,error){return r.score,nil}
func(r p0Resolver)Transaction(_ eligibility.Fund,_ uint64)(eligibility.Observed,error){return r.row,nil}

func TestP0NativeIntegratedBank(t *testing.T){
 // This tagged test runs alone in a subprocess. SDK v0.55.2 reduction
 // and default denom are process globals; restore even on failed tests.
 oldPower,oldDenom:=sdk.DefaultPowerReduction,sdk.DefaultBondDenom
 sdk.DefaultPowerReduction=p0Amount(t,"1");sdk.DefaultBondDenom=p0Denom
 t.Cleanup(func(){sdk.DefaultPowerReduction=oldPower;sdk.DefaultBondDenom=oldDenom})
 require.Empty(t,GetMaccPerms()[minttypes.ModuleName],"requires temporary overlay")
 for name,permissions:=range money.PermissionPlan(){require.ElementsMatch(t,permissions,GetMaccPerms()[name])}
 db:=dbm.NewMemDB();defer db.Close()
 key:=storetypes.NewKVStoreKey("p0_monetary_fixture")
 receipts:=storetypes.NewKVStoreKey("p0_receipt_fixture")
 a:=New(log.NewNopLogger(),db,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir(),"p0-monetary-key":key},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key,receipts)})
 k,err:=money.New(key,a.BankKeeper,money.Config{ChainID:restoreChain,Denom:p0Denom,Root:money.GenesisRoot,StartHeight:2})
 require.NoError(t,err)
 config:=simtestutil.DefaultStartUpConfig();defer config.DB.Close()
 validators,err:=config.ValidatorSet();require.NoError(t,err);require.Len(t,validators.Validators,1)
 val:=validators.Validators[0];op:=sdk.ValAddress(val.Address);cons:=sdk.ConsAddress(val.Address)
 priv:=secp256k1.GenPrivKey();peerKey:=secp256k1.GenPrivKey()
 owner:=sdk.AccAddress(priv.PubKey().Address());peer:=sdk.AccAddress(peerKey.PubKey().Address())
 state,err:=simtestutil.GenesisStateWithValSet(a.AppCodec(),a.DefaultGenesis(),validators,
 []authtypes.GenesisAccount{authtypes.NewBaseAccount(owner,priv.PubKey(),0,0),authtypes.NewBaseAccount(peer,peerKey.PubKey(),1,0)},
 banktypes.Balance{Address:owner.String(),Coins:p0Coins(p0Amount(t,"10"))},
 banktypes.Balance{Address:peer.String(),Coins:p0Coins(p0Amount(t,"10"))})
 require.NoError(t,err)
 // The helper stakes one reduction unit. Match the legacy mint Genesis
 // denom explicitly, even though its mint function is disabled here.
 var mg minttypes.GenesisState
 a.AppCodec().MustUnmarshalJSON(state[minttypes.ModuleName],&mg);mg.Params.MintDenom=p0Denom
 state[minttypes.ModuleName]=a.AppCodec().MustMarshalJSON(&mg)
 genesis,digits:=loadProductionGenesis(t);state["pyramid"]=a.AppCodec().MustMarshalJSON(genesis)
 raw,err:=json.Marshal(state);require.NoError(t,err)
 start:=time.Unix(1700000000,0).UTC();params:=*simtestutil.DefaultConsensusParams
 _,err=a.InitChain(&abci.RequestInitChain{ChainId:restoreChain,InitialHeight:1,Time:start,AppStateBytes:raw,ConsensusParams:&params});require.NoError(t,err)
 step:=func(h int64,txs ...[]byte)[]*abci.ExecTxResult{
  t.Helper()
  res,err:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:h,Time:start.Add(time.Duration(h)*time.Second),NextValidatorsHash:validators.Hash(),Txs:txs})
  require.NoError(t,err);_,err=a.Commit();require.NoError(t,err)
  assertBankSupply(t,a);return res.TxResults
 }
 view:=func()sdk.Context{return a.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:a.LastBlockHeight(),Time:start.Add(time.Duration(a.LastBlockHeight())*time.Second)})}
 step(1)
 ctx:=view()
 total:=a.BankKeeper.GetSupply(ctx,p0Denom).Amount
 require.Equal(t,p0Amount(t,"21"),total,"legacy mint unexpectedly active")
 require.Equal(t,sdk.DefaultPowerReduction,a.StakingKeeper.PowerReduction(ctx))
 v,err:=a.StakingKeeper.GetValidator(ctx,op);require.NoError(t,err)
 require.Equal(t,int64(1),v.ConsensusPower(sdk.DefaultPowerReduction))
 require.Equal(t,int64(0),a.StakingKeeper.TokensToConsensusPower(ctx,p0Amount(t,"0.999999999999999999")))
 require.Equal(t,int64(100000000000),a.StakingKeeper.TokensToConsensusPower(ctx,p0Amount(t,"100000000000")))
 // Force creation of the proposed actual module accounts in this test.
 for name,perms:=range money.PermissionPlan(){
  account:=a.AuthKeeper.GetModuleAccount(ctx,name);require.NotNil(t,account)
  require.ElementsMatch(t,perms,account.GetPermissions())
 }
 require.NoError(t,k.Init(ctx,total))
 // The SDK MintFn runs the new keeper in BeginBlock, including empty
 // blocks. No direct issuance calls are required.
 step(2)
 ctx=view()
 require.ErrorContains(t,k.EmitBlock(ctx),"ordinal gap or replay")
 st,err:=k.State(ctx);require.NoError(t,err)
 require.Equal(t,p0Amount(t,"121"),st.Gross)
 require.Equal(t,p0Amount(t,"10"),st.Burned)
 require.Equal(t,p0Amount(t,"111"),a.BankKeeper.GetSupply(ctx,p0Denom).Amount)
 for name,n:=range map[string]string{"validators":"45","rarity":"2","community":"10","humanity":"10","token_creator":"13","chain_creator":"10"}{
  require.Equal(t,p0Amount(t,n),a.BankKeeper.GetBalance(ctx,authtypes.NewModuleAddress(money.ModuleName+"_"+name),p0Denom).Amount)
 }
 // Signed SDK transaction with explicit paid fee, single known sender and
 // one bank transfer. Its success is read from the actual ABCI result.
 sign:=func(key *secp256k1.PrivKey,fee sdkmath.Int,msg sdk.Msg)[]byte{
  t.Helper()
  addr:=sdk.AccAddress(key.PubKey().Address());acc:=a.AuthKeeper.GetAccount(view(),addr)
  tx,err:=simtestutil.GenSignedMockTx(rand.New(rand.NewSource(2)),a.TxConfig(),[]sdk.Msg{msg},p0Coins(fee),500000,restoreChain,
  []uint64{acc.GetAccountNumber()},[]uint64{acc.GetSequence()},key);require.NoError(t,err)
  bz,err:=a.TxConfig().TxEncoder()(tx);require.NoError(t,err);return bz
 }
 fee:=p0Amount(t,"0.01");transfer:=p0Amount(t,"1")
 balance:=a.BankKeeper.GetBalance(ctx,owner,p0Denom).Amount
 recipientBefore:=a.BankKeeper.GetBalance(ctx,peer,p0Denom).Amount
 tx:=sign(priv,fee,banktypes.NewMsgSend(owner,peer,p0Coins(transfer)))
 results:=step(3,tx);require.Len(t,results,1);require.Zero(t,results[0].Code,results[0].Log)
 ctx=view()
 paid:=balance.Sub(a.BankKeeper.GetBalance(ctx,owner,p0Denom).Amount).Sub(transfer)
 require.Equal(t,fee,paid)
 // Synthetic fund height-to-ordinal mapping in this isolated app;
 // canonical Genesis score comes from actual immutable digits.
 var slot uint64;var score uint32
 for i:=uint64(0);i<1000000;i++{
  dna,e:=rarity.AnalyzeV1(i,digits.PiDigits[:999999],digits.PhiDigits[:999999]);require.NoError(t,e)
  if dna.Score>190{slot=i+1;score=dna.Score;break}
 }
 require.Positive(t,slot)
 txhash:=sha256.Sum256(tx);fixtureBlock:=sha256.Sum256([]byte("isolated ABCI block 3; not a Comet header"))
 fund:=eligibility.Fund{Chain:restoreChain,Root:money.GenesisRoot,BlockHash:hex.EncodeToString(fixtureBlock[:]),Policy:rarity.PolicyV1,Height:3,Ordinal:slot,Slot:slot}
 receipt:=eligibility.Receipt{Fund:fund,TxHash:hex.EncodeToString(txhash[:]),Owner:hex.EncodeToString(owner),TxIndex:0}
 raw,err=receipt.SignBytes();require.NoError(t,err)
 sig,err:=priv.Sign(raw);require.NoError(t,err)
 claim:=eligibility.Signed{Receipt:receipt,PublicKey:priv.PubKey().Bytes(),Signature:sig}
 observation:=eligibility.TransferObservation{SenderBefore:balance,SenderAfter:a.BankKeeper.GetBalance(ctx,owner,p0Denom).Amount,
 RecipientBefore:recipientBefore,RecipientAfter:a.BankKeeper.GetBalance(ctx,peer,p0Denom).Amount,Code:results[0].Code,TransactionCount:1}
 observed,err:=eligibility.ObserveBankSend(a.TxConfig().TxDecoder(),tx,fund,p0Denom,observation);require.NoError(t,err)
 require.Equal(t,receipt,observed.Receipt);require.Equal(t,fee,observed.PaidFee)
 bad:=observation;bad.RecipientAfter=bad.RecipientAfter.AddRaw(1)
 _,err=eligibility.ObserveBankSend(a.TxConfig().TxDecoder(),tx,fund,p0Denom,bad);require.Error(t,err)
 bad=observation;bad.Code=5
 _,err=eligibility.ObserveBankSend(a.TxConfig().TxDecoder(),tx,fund,p0Denom,bad);require.Error(t,err)
 resolver:=p0Resolver{score,observed}
 admitted,err:=eligibility.AdmitOnce(ctx,receipts,resolver,fund,p0Denom,fee,[]eligibility.Signed{claim});require.NoError(t,err);require.Len(t,admitted,1)
 _,err=eligibility.AdmitOnce(ctx,receipts,resolver,fund,p0Denom,fee,[]eligibility.Signed{claim});require.Error(t,err)
 // Actual staking keeper delegation, F1 allocation and withdrawal,
 // plus slash conversion. These are isolated keeper operations, not
 // a monetary counter integration for slashing yet.
 v,err=a.StakingKeeper.GetValidator(ctx,op);require.NoError(t,err)
 _,err=a.StakingKeeper.Delegate(ctx,peer,p0Amount(t,"2"),stakingtypes.Unbonded,v,true);require.NoError(t,err)
 v,err=a.StakingKeeper.GetValidator(ctx,op);require.NoError(t,err)
 require.Equal(t,int64(3),v.PotentialConsensusPower(sdk.DefaultPowerReduction))
 // F1 intentionally returns zero when startingInfo.Height equals the
 // withdrawal height. Commit the delegation first, then allocate rewards.
 step(4)
 ctx=view()
 v,err=a.StakingKeeper.GetValidator(ctx,op);require.NoError(t,err)
 require.Equal(t,int64(3),v.ConsensusPower(sdk.DefaultPowerReduction))
 // Route the actual emitted 45% share to the F1 keeper. Single-validator
 // fixture allocation, not yet the multivalidator voting policy.
 require.NoError(t,k.AllocateValidatorReward(ctx,func(c sdk.Context,coins sdk.Coins)error{
  return a.DistrKeeper.AllocateTokensToValidator(c,v,sdk.NewDecCoinsFromCoins(coins...))
 }))
 require.ErrorContains(t,k.AllocateValidatorReward(ctx,func(c sdk.Context,coins sdk.Coins)error{return nil}),"replay")
 allocated,err:=k.ValidatorRewardAllocated(ctx,3);require.NoError(t,err)
 require.Equal(t,p0Amount(t,"45"),allocated)
 payout,err:=a.DistrKeeper.WithdrawDelegationRewards(ctx,peer,op);require.NoError(t,err)
 require.True(t,payout.AmountOf(p0Denom).IsPositive())
 supply:=a.BankKeeper.GetSupply(ctx,p0Denom).Amount
 slashID:=sha256.Sum256([]byte("disposable current-height slash"))
 slash:=func(c sdk.Context)(sdkmath.Int,error){
  return a.StakingKeeper.Slash(c,cons,c.BlockHeight(),3,sdkmath.LegacyNewDecWithPrec(1,1))
 }
 burned,err:=k.ApplyStakingBurn(ctx,hex.EncodeToString(slashID[:]),slash);require.NoError(t,err)
 _,err=k.ApplyStakingBurn(ctx,hex.EncodeToString(slashID[:]),slash);require.ErrorContains(t,err,"replay")
 require.Equal(t,p0Amount(t,"0.3"),burned)
 require.Equal(t,supply.Sub(burned),a.BankKeeper.GetSupply(ctx,p0Denom).Amount)
 // A real staking burn now shares the same atomic accounting cache.
 // The temporary SDK MintFn must continue issuing at the next height.
 accounted,err:=k.State(ctx);require.NoError(t,err)
 require.Equal(t,burned,accounted.ExternalBurned)
 require.Equal(t,p0Amount(t,"321"),accounted.Gross)
 require.Equal(t,uint64(3),accounted.Ordinal)
 // Exercise actual bank paths with explicitly authorized fixture amounts.
 ownID:=sha256.Sum256([]byte("fixture voluntary"))
 helpID:=sha256.Sum256([]byte("fixture humanity"))
 govID:=sha256.Sum256([]byte("fixture approved gov"))
 feeID:=sha256.Sum256([]byte("fixture approved fee"))
 require.NoError(t,k.BurnOwn(ctx,hex.EncodeToString(ownID[:]),owner,p0Amount(t,"0.1")))
 require.ErrorContains(t,k.BurnOwn(ctx,hex.EncodeToString(ownID[:]),owner,p0Amount(t,"0.1")),"replay")
 require.NoError(t,k.SettleHumanity(ctx,hex.EncodeToString(helpID[:]),peer,p0Amount(t,"10")))
 require.NoError(t,a.BankKeeper.SendCoinsFromAccountToModule(ctx,owner,"gov",p0Coins(p0Amount(t,"0.1"))))
 require.NoError(t,k.BurnApprovedModuleFunds(ctx,hex.EncodeToString(govID[:]),"gov",p0Amount(t,"0.1")))
 require.NoError(t,a.BankKeeper.SendCoinsFromAccountToModule(ctx,owner,authtypes.FeeCollectorName,p0Coins(p0Amount(t,"0.1"))))
 require.NoError(t,k.BurnApprovedModuleFunds(ctx,hex.EncodeToString(feeID[:]),authtypes.FeeCollectorName,p0Amount(t,"0.1")))
 additional:=p0Amount(t,"1.3")
 step(5)
 after,err:=k.State(view());require.NoError(t,err)
 require.Equal(t,uint64(4),after.Ordinal)
 require.Equal(t,p0Amount(t,"421"),after.Gross)
 require.Equal(t,p0Amount(t,"40").Add(burned).Add(additional),after.Burned)
 image:=recoveryImage(t,db);fresh,err:=restoreImage(image,sha256.Sum256(image));require.NoError(t,err);defer fresh.Close()
 key2:=storetypes.NewKVStoreKey("p0_monetary_fixture");receipt2:=storetypes.NewKVStoreKey("p0_receipt_fixture")
 restored:=New(log.NewNopLogger(),fresh,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir(),"p0-monetary-key":key2},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(key2,receipt2)})
 require.Equal(t,a.LastCommitID().Hash,restored.LastCommitID().Hash)
 restoredCtx:=restored.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:restored.LastBlockHeight()})
 _,err=eligibility.AdmitOnce(restoredCtx,receipt2,resolver,fund,p0Denom,fee,[]eligibility.Signed{claim});require.Error(t,err)
 restoredMoney,err:=money.New(key2,restored.BankKeeper,money.Config{ChainID:restoreChain,Denom:p0Denom,Root:money.GenesisRoot,StartHeight:2});require.NoError(t,err)
 got,err:=restoredMoney.State(restoredCtx);require.NoError(t,err);require.Equal(t,after,got)
 _,err=restoredMoney.ApplyStakingBurn(restoredCtx,hex.EncodeToString(slashID[:]),func(c sdk.Context)(sdkmath.Int,error){t.Fatal("replayed burn invoked");return sdkmath.ZeroInt(),nil})
 require.ErrorContains(t,err,"replay")
 // After cold reopen, both copies must execute the next empty ABCI block
 // through the replacement MintFn and produce the identical AppHash.
 step(6)
 _,err=restored.FinalizeBlock(&abci.RequestFinalizeBlock{Height:6,Time:start.Add(6*time.Second),NextValidatorsHash:validators.Hash()});require.NoError(t,err)
 _,err=restored.Commit();require.NoError(t,err)
 require.Equal(t,a.LastCommitID().Hash,restored.LastCommitID().Hash)
 got,err=restoredMoney.State(restored.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:6}));require.NoError(t,err)
 require.Equal(t,uint64(5),got.Ordinal)
 require.Equal(t,p0Amount(t,"521"),got.Gross)
 require.Equal(t,p0Amount(t,"50").Add(burned).Add(additional),got.Burned)
 assertBankSupply(t,restored)
 t.Log("PASS isolated SDK MintFn replacement, native reduction, delegation/F1/slash, signed admission, atomic burn and deterministic restart")
 // Exercise the first real qualifying slot without changing the configured
 // height-to-ordinal mapping or jumping counters. ABCI headers are supplied
 // by this test fixture, not a network consensus process.
 require.Equal(t,uint64(108),slot)
 target:=int64(slot)+1
 for h:=int64(7);h<target;h++{step(h)}
 ctx=view()
 senderBefore:=a.BankKeeper.GetBalance(ctx,owner,p0Denom).Amount
 receiverBefore:=a.BankKeeper.GetBalance(ctx,peer,p0Denom).Amount
 tx=sign(priv,fee,banktypes.NewMsgSend(owner,peer,p0Coins(transfer)))
 // Explicitly bind the test's ABCI block hash to the actual Tx and
 // predecessor AppHash, and submit that exact hash to FinalizeBlock.
 hashInput:=append([]byte("inpinity-disposable-abci-fund/v1"),a.LastCommitID().Hash...)
 hashInput=append(hashInput,tx...)
 blockHash:=sha256.Sum256(hashInput)
 result,err:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:target,Hash:blockHash[:],Time:start.Add(time.Duration(target)*time.Second),NextValidatorsHash:validators.Hash(),Txs:[][]byte{tx}})
 require.NoError(t,err);require.Len(t,result.TxResults,1);require.Zero(t,result.TxResults[0].Code)
 _,err=a.Commit();require.NoError(t,err)
 ctx=view()
 actualFund:=eligibility.Fund{Chain:restoreChain,Root:money.GenesisRoot,BlockHash:hex.EncodeToString(blockHash[:]),Policy:rarity.PolicyV1,Height:uint64(target),Ordinal:slot,Slot:slot}
 actual,err:=eligibility.ObserveBankSend(a.TxConfig().TxDecoder(),tx,actualFund,p0Denom,eligibility.TransferObservation{
  SenderBefore:senderBefore,SenderAfter:a.BankKeeper.GetBalance(ctx,owner,p0Denom).Amount,
  RecipientBefore:receiverBefore,RecipientAfter:a.BankKeeper.GetBalance(ctx,peer,p0Denom).Amount,
  Code:result.TxResults[0].Code,TransactionCount:1,
 });require.NoError(t,err)
 raw,err=actual.Receipt.SignBytes();require.NoError(t,err)
 sig,err=priv.Sign(raw);require.NoError(t,err)
 signed:=eligibility.Signed{Receipt:actual.Receipt,PublicKey:priv.PubKey().Bytes(),Signature:sig}
 stored,err:=eligibility.ReadObserved(ctx,key,uint64(target),0);require.NoError(t,err)
 require.Equal(t,actual,stored)
 scoreOf:=func(c sdk.Context,f eligibility.Fund)(uint32,error){
  snapshot,err:=a.PyramidKeeper.ReadSlotSnapshot(c);if err!=nil{return 0,err}
  _,err=snapshot.Descriptor();if err!=nil{return 0,err}
  if f.Root!=hex.EncodeToString(snapshot.Root[:])||f.Slot==0||f.Slot>snapshot.Count{return 0,fmt.Errorf("fund score profile")}
  dna,err:=rarity.AnalyzeV1(f.Slot-1,snapshot.Pi,snapshot.Phi);return dna.Score,err
 }
 resolver2:=eligibility.CommittedResolver{Context:ctx,Key:key,ScoreOf:scoreOf}
 // Fund must be historical before reservation, and exactly ordinal 108.
 require.Error(t,k.ReserveRarity(ctx,resolver2,actualFund,fee,p0Amount(t,"2"),slot+10,[]eligibility.Signed{signed}))
 step(target+1);ctx=view()
 resolver2.Context=ctx
 forged:=actualFund;forged.BlockHash=hex.EncodeToString(make([]byte,32))
 _,err=resolver2.Transaction(forged,0);require.Error(t,err)
 beforeClaim:=a.BankKeeper.GetBalance(ctx,owner,p0Denom).Amount
 supplyBefore:=a.BankKeeper.GetSupply(ctx,p0Denom).Amount
 require.NoError(t,k.ReserveCompleteRarity(ctx,scoreOf,actualFund,fee,p0Amount(t,"2"),slot+10,[]eligibility.Signed{signed}))
 require.NoError(t,k.ClaimRarity(ctx,slot,actual.Receipt.Owner))
 require.Error(t,k.ClaimRarity(ctx,slot,actual.Receipt.Owner))
 require.Error(t,k.ReserveRarity(ctx,resolver2,actualFund,fee,p0Amount(t,"2"),slot+10,[]eligibility.Signed{signed}))
 require.Equal(t,beforeClaim.Add(p0Amount(t,"2")),a.BankKeeper.GetBalance(ctx,owner,p0Denom).Amount)
 require.Equal(t,supplyBefore,a.BankKeeper.GetSupply(ctx,p0Denom).Amount)
 step(target+2)
 record,err:=k.RarityFund(view(),slot);require.NoError(t,err)
 require.True(t,record.Closed);require.True(t,record.Claims[0].Claimed)
 // A real failed MsgSend still pays its ante fee, but must NOT get a
 // successful execution observation, even with a valid block hash.
 failedHeight:=target+3
 failed:=sign(priv,fee,banktypes.NewMsgSend(owner,peer,p0Coins(p0Amount(t,"1000000"))))
 failHash:=sha256.Sum256([]byte("disposable failed transfer header"))
 rejected,err:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:failedHeight,Hash:failHash[:],Time:start.Add(time.Duration(failedHeight)*time.Second),NextValidatorsHash:validators.Hash(),Txs:[][]byte{failed}})
 require.NoError(t,err);require.Len(t,rejected.TxResults,1);require.NotZero(t,rejected.TxResults[0].Code)
 _,err=a.Commit();require.NoError(t,err)
 _,err=eligibility.ReadObserved(view(),key,uint64(failedHeight),0);require.Error(t,err)
 t.Log("PASS actual SDK bank rarity payout at real Genesis slot 108 / ordinal 108 with committed ante/post receipt; failed send excluded; ABCI block hash fixture")
 // Historical slash: create a real unbonding entry, then slash an earlier
 // infraction. SDK Slash returns only the validator residual; the adapter
 // must book the actual unbonding burn too.
 ctx=view()
 delegation,err:=a.StakingKeeper.GetDelegation(ctx,peer,op);require.NoError(t,err)
 _,unbonded,err:=a.StakingKeeper.Undelegate(ctx,peer,op,delegation.Shares.Quo(sdkmath.LegacyNewDec(4)));require.NoError(t,err)
 require.True(t,unbonded.IsPositive())
 step(failedHeight+1);ctx=view()
 oldUBD,err:=a.StakingKeeper.GetUnbondingDelegation(ctx,peer,op);require.NoError(t,err);require.Len(t,oldUBD.Entries,1)
 before,err:=k.State(ctx);require.NoError(t,err)
 historicalID:=sha256.Sum256([]byte("disposable historical unbonding slash"))
 slashResult,err:=k.ApplyHistoricalSlash(ctx,hex.EncodeToString(historicalID[:]),a.StakingKeeper,cons,failedHeight-1,2,sdkmath.LegacyNewDecWithPrec(1,1))
 require.NoError(t,err);require.True(t,slashResult.OtherStake.IsPositive())
 newUBD,err:=a.StakingKeeper.GetUnbondingDelegation(ctx,peer,op);require.NoError(t,err)
 require.Equal(t,oldUBD.Entries[0].Balance.Sub(newUBD.Entries[0].Balance),slashResult.OtherStake)
 accountedHistory,err:=k.State(ctx);require.NoError(t,err)
 require.Equal(t,before.Gross,accountedHistory.Gross)
 require.Equal(t,before.Burned.Add(slashResult.Total),accountedHistory.Burned)
 _,err=k.ApplyHistoricalSlash(ctx,hex.EncodeToString(historicalID[:]),a.StakingKeeper,cons,failedHeight-1,2,sdkmath.LegacyNewDecWithPrec(1,1));require.ErrorContains(t,err,"replay")
 t.Log("PASS actual historical SDK slash with unbonding burn and conserved gross cap")
 // Exercise the SDK's real redelegation route. Create a distinct second
 // validator via an authenticated Msg, not by inserting fabricated entries.
 destination:=sdk.ValAddress(owner)
 rates:=stakingtypes.NewCommissionRates(sdkmath.LegacyNewDecWithPrec(1,1),sdkmath.LegacyOneDec(),sdkmath.LegacyNewDecWithPrec(1,1))
 create,err:=stakingtypes.NewMsgCreateValidator(destination.String(),ed25519.GenPrivKey().PubKey(),
  sdk.NewCoin(p0Denom,p0Amount(t,"1")),stakingtypes.Description{Moniker:"disposable-redelegation"},rates,sdkmath.OneInt())
 require.NoError(t,err)
 created:=step(a.LastBlockHeight()+1,sign(priv,fee,create))
 require.Len(t,created,1);require.Zero(t,created[0].Code,created[0].Log)
 ctx=view()
 source,err:=a.StakingKeeper.GetValidator(ctx,op);require.NoError(t,err);require.True(t,source.IsBonded())
 dst,err:=a.StakingKeeper.GetValidator(ctx,destination);require.NoError(t,err);require.True(t,dst.IsBonded())
 sourcePower:=source.ConsensusPower(sdk.DefaultPowerReduction);require.Positive(t,sourcePower)
 // The earlier unbonding predates this infraction, so it must not be
 // slashed again. The new redelegation does contribute to this infraction.
 infraction:=ctx.BlockHeight()
 remainingDelegation,err:=a.StakingKeeper.GetDelegation(ctx,peer,op);require.NoError(t,err)
 _,err=a.StakingKeeper.BeginRedelegation(ctx,peer,op,destination,remainingDelegation.Shares.Quo(sdkmath.LegacyNewDec(4)))
 require.NoError(t,err)
 red,err:=a.StakingKeeper.GetRedelegation(ctx,peer,op,destination);require.NoError(t,err);require.Len(t,red.Entries,1)
 require.True(t,red.Entries[0].InitialBalance.IsPositive())
 step(a.LastBlockHeight()+1);ctx=view()
 oldDst,err:=a.StakingKeeper.GetValidator(ctx,destination);require.NoError(t,err)
 oldSrc,err:=a.StakingKeeper.GetValidator(ctx,op);require.NoError(t,err)
 oldUBD,err=a.StakingKeeper.GetUnbondingDelegation(ctx,peer,op);require.NoError(t,err)
 beforeRed,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
 // Construct a genuine SDK staking keeper with the narrow bank port.
 // Use the identical pre-slash state in a discarded cache, not both
 // the gateway and the operation adapter on the same state.
 routed,_:=ctx.WithExecMode(sdk.ExecModeFinalize).CacheContext()
 routedGateway,err:=money.NewBurnGateway(key,a.BankKeeper,money.Config{ChainID:restoreChain,Denom:p0Denom,Root:money.GenesisRoot,StartHeight:2})
 require.NoError(t,err)
 stakeKey:=a.GetKey(stakingtypes.StoreKey);require.NotNil(t,stakeKey)
 routedStaking:=stakingkeeper.NewKeeper(a.AppCodec(),runtime.NewKVStoreService(stakeKey),a.AuthKeeper,routedGateway.StakingPort(),
  a.StakingKeeper.GetAuthority(),a.StakingKeeper.ValidatorAddressCodec(),a.StakingKeeper.ConsensusAddressCodec())
 routedStaking.SetHooks(a.StakingKeeper.Hooks())
 routeBefore,err:=k.AuditBurns(routed,1000);require.NoError(t,err)
 routeResidual,err:=routedStaking.Slash(routed,cons,infraction,sourcePower,sdkmath.LegacyNewDecWithPrec(1,1))
 require.NoError(t,err)
 routeAfter,err:=k.VerifyBlockSettlement(routed);require.NoError(t,err)
 routeAudit,err:=k.AuditBurns(routed,1000);require.NoError(t,err)
 routeSeq,err:=routedGateway.Sequence(routed);require.NoError(t,err)
 require.Positive(t,routeSeq)
 require.Equal(t,routeBefore.Records+routeSeq,routeAudit.Records)
 require.True(t,routeAudit.ExternalBurned.Sub(routeBefore.ExternalBurned).GT(routeResidual),"historical redelegation burn must also be captured")
 routedDestination,err:=routedStaking.GetValidator(routed,destination);require.NoError(t,err)
 routedSource,err:=routedStaking.GetValidator(routed,op);require.NoError(t,err)
 redID:=sha256.Sum256([]byte("disposable historical redelegation slash"))
 redSlash,err:=k.ApplyHistoricalSlash(ctx,hex.EncodeToString(redID[:]),a.StakingKeeper,cons,infraction,sourcePower,sdkmath.LegacyNewDecWithPrec(1,1))
 require.NoError(t,err);require.True(t,redSlash.OtherStake.IsPositive())
 newDst,err:=a.StakingKeeper.GetValidator(ctx,destination);require.NoError(t,err)
 newSrc,err:=a.StakingKeeper.GetValidator(ctx,op);require.NoError(t,err)
 require.Equal(t,oldDst.Tokens.Sub(newDst.Tokens),redSlash.OtherStake)
 require.Equal(t,oldSrc.Tokens.Sub(newSrc.Tokens),redSlash.ValidatorResidual)
 require.Equal(t,redSlash.Total,redSlash.OtherStake.Add(redSlash.ValidatorResidual))
 unchangedUBD,err:=a.StakingKeeper.GetUnbondingDelegation(ctx,peer,op);require.NoError(t,err)
 require.Equal(t,oldUBD,unchangedUBD)
 afterRed,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err)
 require.Equal(t,beforeRed.Gross,afterRed.Gross)
 require.Equal(t,beforeRed.ActualSupply.Sub(redSlash.Total),afterRed.ActualSupply)
 require.Equal(t,beforeRed.ExternalBurned.Add(redSlash.Total),afterRed.ExternalBurned)
 require.Equal(t,redSlash.ValidatorResidual,routeResidual)
 require.Equal(t,afterRed,routeAfter)
 require.Equal(t,newDst,routedDestination)
 require.Equal(t,newSrc,routedSource)
 t.Log("PASS actual SDK staking consumer through restricted BankKeeper port, historical multi-burn matches operation adapter")
 _,err=k.ApplyHistoricalSlash(ctx,hex.EncodeToString(redID[:]),a.StakingKeeper,cons,infraction,sourcePower,sdkmath.LegacyNewDecWithPrec(1,1));require.ErrorContains(t,err,"replay")
 accountedHistory,err=k.State(ctx);require.NoError(t,err)
 // A real BankKeeper burn outside the ledger must be detected, not
 // silently reconciled. Use a disposable cache that is never committed.
 stray,_:=ctx.CacheContext()
 require.NoError(t,a.BankKeeper.SendCoinsFromAccountToModule(stray,owner,money.ModuleName,p0Coins(sdkmath.OneInt())))
 require.NoError(t,a.BankKeeper.BurnCoins(stray,money.ModuleName,p0Coins(sdkmath.OneInt())))
 _,err=k.VerifyBlockSettlement(stray);require.ErrorContains(t,err,"monetary invariant")
 nativeModule,err:=moneyModule.New(k,a.AuthKeeper,a.StakingKeeper,a.DistrKeeper);require.NoError(t,err)
 manager:=module.NewManager(nativeModule)
 require.Equal(t,uint64(1),manager.GetVersionMap()[money.ModuleName])
 manager.SetOrderEndBlockers(money.ModuleName)
 _,err=manager.EndBlock(stray.WithExecMode(sdk.ExecModeFinalize));require.ErrorContains(t,err,"monetary invariant")
 end,err:=manager.EndBlock(ctx.WithExecMode(sdk.ExecModeFinalize));require.NoError(t,err)
 require.Len(t,end.Events,1);require.Equal(t,moneyModule.SettlementEvent,end.Events[0].Type)
 t.Log("PASS SDK ModuleManager EndBlock rejects actual unbooked burn and emits reconciled settlement")
 unchanged,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err);require.Equal(t,afterRed,unchanged)
 t.Log("PASS actual historical SDK redelegation slash: source/destination delta, old unbonding unchanged, gross conservation, unbooked burn rejected")
 // Actual native SDK BankKeeper through the restricted burn port.
 // This discarded cache does not alter the live test's staking or gov
 // decisions. Directly invoking the port tests accounting, not authority.
 trial,_:=ctx.WithExecMode(sdk.ExecModeFinalize).CacheContext()
 gateway,err:=money.NewBurnGateway(key,a.BankKeeper,money.Config{ChainID:restoreChain,Denom:p0Denom,Root:money.GenesisRoot,StartHeight:2});require.NoError(t,err)
 seq,err:=gateway.Sequence(trial);require.NoError(t,err);require.Zero(t,seq)
 require.Error(t,gateway.MintCoins(trial,money.ModuleName,p0Coins(sdkmath.OneInt())))
 require.Error(t,gateway.BurnCoins(trial,money.ModuleName,p0Coins(sdkmath.OneInt())))
 require.Error(t,gateway.BurnCoins(trial,govtypes.ModuleName,sdk.NewCoins(sdk.NewInt64Coin("stake",1))))
 require.Error(t,gateway.BurnCoins(trial.WithExecMode(sdk.ExecModeCheck),govtypes.ModuleName,p0Coins(sdkmath.OneInt())))
 beforeGateway,err:=k.VerifyBlockSettlement(trial);require.NoError(t,err)
 beforeAudit,err:=k.AuditBurns(trial,1000);require.NoError(t,err)
 require.NoError(t,a.BankKeeper.SendCoinsFromAccountToModule(trial,owner,govtypes.ModuleName,p0Coins(sdkmath.NewInt(17))))
 require.NoError(t,gateway.BurnCoins(trial,govtypes.ModuleName,p0Coins(sdkmath.NewInt(7))))
 require.NoError(t,gateway.BurnCoins(trial,govtypes.ModuleName,p0Coins(sdkmath.NewInt(10))))
 require.Error(t,gateway.BurnCoins(trial,govtypes.ModuleName,p0Coins(sdkmath.NewIntFromBigInt(beforeGateway.ActualSupply.BigInt()))))
 seq,err=gateway.Sequence(trial);require.NoError(t,err);require.Equal(t,uint64(2),seq)
 // The two SDK consumers cannot burn each other's account funds.
 require.ErrorContains(t,gateway.StakingPort().BurnCoins(trial,govtypes.ModuleName,sdk.NewCoins()),"source")
 require.ErrorContains(t,gateway.GovernancePort().BurnCoins(trial,stakingtypes.BondedPoolName,sdk.NewCoins()),"source")
 require.NoError(t,gateway.GovernancePort().BurnCoins(trial,govtypes.ModuleName,sdk.NewCoins()))
 seq,err=gateway.Sequence(trial);require.NoError(t,err);require.Equal(t,uint64(2),seq)
 afterGateway,err:=k.VerifyBlockSettlement(trial);require.NoError(t,err)
 require.Equal(t,beforeGateway.Gross,afterGateway.Gross)
 require.Equal(t,beforeGateway.ActualSupply.SubRaw(17),afterGateway.ActualSupply)
 require.Equal(t,beforeGateway.ExternalBurned.AddRaw(17),afterGateway.ExternalBurned)
 gatewayAudit,err:=k.AuditBurns(trial,1000);require.NoError(t,err)
 require.Equal(t,beforeAudit.Records+2,gatewayAudit.Records)
 require.Equal(t,beforeAudit.ExternalBurned.AddRaw(17),gatewayAudit.ExternalBurned)
 // Archive includes the sequence, so restoring the exact store cannot
 // reset this operation-ID namespace.
 gatewayArchive,gatewayPin,err:=k.ExportStore(trial);require.NoError(t,err)
 var gatewayDoc money.StoreArchive;require.NoError(t,json.Unmarshal(gatewayArchive,&gatewayDoc))
 recoveredGateway,_:=trial.CacheContext()
 for _,row:=range gatewayDoc.Rows{recoveredGateway.KVStore(key).Delete(row.Key)}
 require.NoError(t,k.ImportStore(recoveredGateway,gatewayArchive,gatewayPin))
 seq,err=gateway.Sequence(recoveredGateway);require.NoError(t,err);require.Equal(t,uint64(2),seq)
 // Construct the actual SDK governance keeper with the narrow port.
 // Seed only a disposable deposit record/backing to exercise the SDK's
 // real cancellation-charge/refund routine; no governance decision
 // or public authorization is simulated by this direct keeper call.
 govKey:=a.GetKey(govtypes.StoreKey);require.NotNil(t,govKey)
 routedGov:=govkeeper.NewKeeper(a.AppCodec(),runtime.NewKVStoreService(govKey),a.AuthKeeper,
  gateway.GovernancePort(),a.DistrKeeper,a.MsgServiceRouter(),govtypes.DefaultConfig(),a.GovKeeper.GetAuthority(),nil)
 proposalID:=uint64(987654321)
 depositKey:=collections.Join(proposalID,owner)
 require.NoError(t,a.BankKeeper.SendCoinsFromAccountToModule(recoveredGateway,owner,govtypes.ModuleName,p0Coins(sdkmath.NewInt(30))))
 require.NoError(t,routedGov.Deposits.Set(recoveredGateway,depositKey,govv1.Deposit{
  ProposalId:proposalID,Depositor:owner.String(),Amount:p0Coins(sdkmath.NewInt(30))}))
 ownerBefore:=a.BankKeeper.GetBalance(recoveredGateway,owner,p0Denom).Amount
 require.NoError(t,routedGov.ChargeDeposit(recoveredGateway,proposalID,"","0.5"))
 require.Equal(t,ownerBefore.AddRaw(15),a.BankKeeper.GetBalance(recoveredGateway,owner,p0Denom).Amount)
 deposits,err:=routedGov.GetDeposits(recoveredGateway,proposalID);require.NoError(t,err);require.Empty(t,deposits)
 require.NoError(t,routedGov.DeleteAndBurnDeposits(recoveredGateway,proposalID))
 seq,err=gateway.Sequence(recoveredGateway);require.NoError(t,err);require.Equal(t,uint64(3),seq)
 govAfter,err:=k.VerifyBlockSettlement(recoveredGateway);require.NoError(t,err)
 require.Equal(t,afterGateway.ActualSupply.SubRaw(15),govAfter.ActualSupply)
 require.Equal(t,afterGateway.ExternalBurned.AddRaw(15),govAfter.ExternalBurned)
 require.Equal(t,afterGateway.Gross,govAfter.Gross)
 govAudit,err:=k.AuditBurns(recoveredGateway,1000);require.NoError(t,err)
 require.Equal(t,gatewayAudit.Records+1,govAudit.Records)
 t.Log("PASS actual SDK governance cancellation charge/refund and empty deposit no-op through restricted BankKeeper port")
 unchangedGateway,err:=k.VerifyBlockSettlement(ctx);require.NoError(t,err);require.Equal(t,afterRed,unchangedGateway)
 t.Log("PASS restricted SDK BankKeeper burn gateway: actual gov module burns, two passports, mint/foreign/module/simulation rejection, atomic failure, archived sequence")
 // Same-chain SDK x/upgrade migration of the monetary store only. Existing
 // native balances, receipts, closed fund and Pyramid root are preserved.
 upgradeHeight:=a.LastBlockHeight()+2
 plan:=upgradetypes.Plan{Name:"p0-monetary-state-v2",Height:upgradeHeight}
 vm,err:=a.UpgradeKeeper.GetModuleVersionMap(ctx);require.NoError(t,err)
 vm[money.ModuleName]=1
 require.NoError(t,a.UpgradeKeeper.SetModuleVersionMap(ctx,vm))
 require.NoError(t,a.UpgradeKeeper.ScheduleUpgrade(ctx,plan))
 // The old application must finish H-1 without knowing the new handler.
 step(upgradeHeight-1)
 preUpgrade,err:=k.State(view());require.NoError(t,err)
 preImage:=recoveryImage(t,db)
 upgradeDB,err:=restoreImage(preImage,sha256.Sum256(preImage));require.NoError(t,err);defer upgradeDB.Close()
 upgradeKey:=storetypes.NewKVStoreKey("p0_monetary_fixture")
 upgradeReceipt:=storetypes.NewKVStoreKey("p0_receipt_fixture")
 upgraded:=New(log.NewNopLogger(),upgradeDB,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir(),"p0-monetary-key":upgradeKey},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(upgradeKey,upgradeReceipt)})
 require.Equal(t,a.LastCommitID().Hash,upgraded.LastCommitID().Hash)
 upgradedKeeper,err:=money.New(upgradeKey,upgraded.BankKeeper,money.Config{ChainID:restoreChain,Denom:p0Denom,Root:money.GenesisRoot,StartHeight:2});require.NoError(t,err)
 a=upgraded;k=upgradedKeeper;key=upgradeKey
 calls:=0
 installHandler:=func(instance *App,keeper money.Keeper){
  base,err:=moneyModule.New(keeper,instance.AuthKeeper,instance.StakingKeeper,instance.DistrKeeper);require.NoError(t,err)
  successor,err:=moneyModule.NewV2(base,upgradeHeight);require.NoError(t,err)
  manager:=module.NewManager(successor)
  require.Equal(t,uint64(2),manager.GetVersionMap()[money.ModuleName])
  cfg:=module.NewConfigurator(instance.AppCodec(),instance.MsgServiceRouter(),instance.GRPCQueryRouter())
  require.NoError(t,manager.RegisterServices(cfg))
  instance.UpgradeKeeper.SetUpgradeHandler(plan.Name,func(c context.Context,p upgradetypes.Plan,from module.VersionMap)(module.VersionMap,error){
   calls++
   if p.Height!=upgradeHeight||p.Name!=plan.Name{return nil,fmt.Errorf("unexpected monetary plan")}
   return successor.RunScheduledMigration(sdk.UnwrapSDKContext(c),cfg,from)
  })
 }
 installHandler(a,k)
 step(upgradeHeight)
 ctx=view()
 require.False(t,ctx.KVStore(key).Has([]byte("state/v1")));require.True(t,ctx.KVStore(key).Has([]byte("state/v2")))
 postUpgrade,err:=k.State(ctx);require.NoError(t,err)
 require.Equal(t,preUpgrade.Ordinal+1,postUpgrade.Ordinal)
 require.Equal(t,preUpgrade.Gross.Add(p0Amount(t,"100")),postUpgrade.Gross)
 require.Equal(t,preUpgrade.Burned.Add(p0Amount(t,"10")),postUpgrade.Burned)
 versions,err:=a.UpgradeKeeper.GetModuleVersionMap(ctx);require.NoError(t,err);require.Equal(t,uint64(2),versions[money.ModuleName])
 require.Len(t,versions,len(vm))
 for name,version:=range vm{if name!=money.ModuleName{require.Equal(t,version,versions[name])}}
 require.NoError(t,k.RequireStateV2(ctx))
 done,err:=a.UpgradeKeeper.GetDoneHeight(ctx,plan.Name);require.NoError(t,err);require.Equal(t,upgradeHeight,done)
 require.Error(t,k.MigrateV1ToV2(ctx,upgradeHeight))
 closed,err:=k.RarityFund(ctx,slot);require.NoError(t,err);require.Equal(t,record,closed)
 snapshot,err:=a.PyramidKeeper.ReadSlotSnapshot(ctx);require.NoError(t,err);require.Equal(t,money.GenesisRoot,hex.EncodeToString(snapshot.Root[:]))
 upgradedImage:=recoveryImage(t,upgradeDB);upgradedDB,err:=restoreImage(upgradedImage,sha256.Sum256(upgradedImage));require.NoError(t,err);defer upgradedDB.Close()
 newKey:=storetypes.NewKVStoreKey("p0_monetary_fixture");newReceipt:=storetypes.NewKVStoreKey("p0_receipt_fixture")
 reopened:=New(log.NewNopLogger(),upgradedDB,true,simtestutil.AppOptionsMap{flags.FlagHome:t.TempDir(),"p0-monetary-key":newKey},baseapp.SetChainID(restoreChain),func(b *baseapp.BaseApp){b.MountStores(newKey,newReceipt)})
 require.Equal(t,a.LastCommitID().Hash,reopened.LastCommitID().Hash)
 reopenedKeeper,err:=money.New(newKey,reopened.BankKeeper,money.Config{ChainID:restoreChain,Denom:p0Denom,Root:money.GenesisRoot,StartHeight:2});require.NoError(t,err)
 // SDK downgrade protection requires the completed plan's handler to
 // remain registered on all future restarts. It must not execute again.
 installHandler(reopened,reopenedKeeper)
 require.Equal(t,1,calls)
 step(upgradeHeight+1)
 _,err=reopened.FinalizeBlock(&abci.RequestFinalizeBlock{Height:upgradeHeight+1,Time:start.Add(time.Duration(upgradeHeight+1)*time.Second),NextValidatorsHash:validators.Hash()});require.NoError(t,err)
 _,err=reopened.Commit();require.NoError(t,err)
 require.Equal(t,a.LastCommitID().Hash,reopened.LastCommitID().Hash)
 require.Equal(t,1,calls)
 audit,err:=k.AuditBurns(view(),1000);require.NoError(t,err)
 require.Equal(t,accountedHistory.ExternalBurned,audit.ExternalBurned)
 reopenedAudit,err:=reopenedKeeper.AuditBurns(reopened.NewUncachedContext(false,cmtproto.Header{ChainID:restoreChain,Height:upgradeHeight+1}),1000);require.NoError(t,err)
 require.Equal(t,audit,reopenedAudit)
 t.Log("PASS same-chain SDK upgrade v1 to v2 monetary state, preserved closed rarity fund, Genesis and restart AppHash")
 // Preserve exact monetary history independently of the SDK DB image.
 // This test reimports only the dedicated store into a discarded cache
 // over identical actual SDK bank backing; no live store is cleared.
 ctx=view()
 archive,pin,err:=k.ExportStore(ctx);require.NoError(t,err)
 var doc money.StoreArchive;require.NoError(t,json.Unmarshal(archive,&doc))
 empty,_:=ctx.CacheContext()
 for _,row:=range doc.Rows{empty.KVStore(key).Delete(row.Key)}
 require.NoError(t,k.ImportStore(empty,archive,pin))
 recovered,recoveredPin,err:=k.ExportStore(empty);require.NoError(t,err)
 require.Equal(t,archive,recovered);require.Equal(t,pin,recoveredPin)
 recoveredFund,err:=k.RarityFund(empty,slot);require.NoError(t,err);require.Equal(t,record,recoveredFund)
 recoveredBurns,err:=k.AuditBurns(empty,1000);require.NoError(t,err);require.Equal(t,audit,recoveredBurns)
 _,err=k.ApplyHistoricalSlash(empty,hex.EncodeToString(redID[:]),a.StakingKeeper,cons,infraction,sourcePower,sdkmath.LegacyNewDecWithPrec(1,1));require.ErrorContains(t,err,"replay")
 require.Error(t,k.ClaimRarity(empty,slot,record.Claims[0].Owner))
 t.Log("PASS pinned complete monetary store archive with closed fund, receipts, expiry, replay and burn history")
}
