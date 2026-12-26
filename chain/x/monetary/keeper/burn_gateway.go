package keeper

import(
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "strconv"

 sdkmath "cosmossdk.io/math"
 storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
 stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

const gatewaySequenceKey="bank-burn-sequence/v1"
const gatewayDomain="inpinity.native-bank-burn.v1"

// Restricted port, not the raw BaseKeeper or unchecked balance setter.
type gatewayBank interface{
 Bank
 stakingtypes.BankKeeper
 govtypes.BankKeeper
}
type BurnGateway struct{
 gatewayBank
 ledger Keeper
}
var _ stakingtypes.BankKeeper=BurnGateway{}
var _ govtypes.BankKeeper=BurnGateway{}

// NewBurnGateway constructs a restricted bank port for privileged
// staking and governance consumers. It is not a public message. The raw
// bank must be the same SDK bank keeper used by the monetary ledger.
// Do not use together with ApplyHistoricalSlash/ApplyStakingBurn for
// the same operation: those wrappers already account for the burn.
func NewBurnGateway(key *storetypes.KVStoreKey,bank gatewayBank,cfg Config)(BurnGateway,error){
 if cfg.Denom!="uinpi"{return BurnGateway{},fmt.Errorf("native burn gateway denomination")}
 k,err:=New(key,bank,cfg);if err!=nil{return BurnGateway{},err}
 return BurnGateway{bank,k},nil
}

// Consumers of this port have no mint authority. Issuance remains the
// responsibility of the privileged Monetary keeper using the raw bank.
func(BurnGateway) MintCoins(context.Context,string,sdk.Coins)error{
 return fmt.Errorf("burn gateway cannot mint")
}
func(g BurnGateway) Sequence(ctx sdk.Context)(uint64,error){
 if err:=g.ledger.checkContext(ctx);err!=nil{return 0,err}
 raw:=ctx.KVStore(g.ledger.key).Get([]byte(gatewaySequenceKey))
 if raw==nil{return 0,nil}
 n,err:=strconv.ParseUint(string(raw),10,64)
 if err!=nil||n==0||strconv.FormatUint(n,10)!=string(raw){return 0,fmt.Errorf("invalid burn gateway sequence")}
 return n,nil
}

// BurnCoins intercepts only calls routed through this port. It records
// the exact bank burn, passport and monotonically increasing sequence in
// one SDK cache. Sequence gives a unique deterministic accounting ID,
// NOT evidence that a slash or governance decision was authorized or
// that the upstream operation itself is not a replay.
func(g BurnGateway) BurnCoins(c context.Context,module string,coins sdk.Coins)error{
 ctx:=sdk.UnwrapSDKContext(c)
 if ctx.ExecMode()!=sdk.ExecModeFinalize{return fmt.Errorf("burn gateway requires FinalizeBlock")}
 if !coins.IsValid()||(len(coins)!=0&&(len(coins)!=1||coins[0].Denom!=g.ledger.config.Denom||!coins[0].Amount.IsPositive())){
  return fmt.Errorf("burn gateway requires positive native amount or empty SDK no-op")
 }
 kind:=""
 switch module{
 case stakingtypes.BondedPoolName,stakingtypes.NotBondedPoolName,stakingtypes.KeyRotationFeePoolName:kind="staking-bank"
 case govtypes.ModuleName:kind=govtypes.ModuleName
 default:return fmt.Errorf("burn gateway module not allowed")
 }
 cache,write:=ctx.CacheContext()
 if err:=g.ledger.nativeParameters(cache);err!=nil{return err}
 state,err:=g.ledger.State(cache);if err!=nil{return err}
 if !g.ledger.currentOrdinal(cache,state){return fmt.Errorf("burn gateway ordinal mismatch")}
 // SDK gov.DeleteAndBurnDeposits calls BurnCoins even when the
 // proposal has no deposits. An empty set is an authorized no-op,
 // not a zero-valued passport or sequence increment.
 if len(coins)==0{return g.ledger.invariant(cache,state)}
 seq,err:=g.Sequence(cache);if err!=nil{return err}
 if seq==^uint64(0){return fmt.Errorf("burn gateway sequence exhausted")}
 seq++
 n:=coins[0].Amount
 id,err:=gatewayOperationID(g.ledger.config,module,n.String(),cache.BlockHeight(),state.Ordinal,seq)
 if err!=nil{return err}
 _,err=g.ledger.applyBurn(cache,kind,id,func(inner sdk.Context)(sdkmath.Int,error){
  before:=g.ledger.balance(inner,module)
  if before.LT(n){return sdkmath.ZeroInt(),fmt.Errorf("unfunded module burn")}
  if err:=g.gatewayBank.BurnCoins(inner,module,coins);err!=nil{return sdkmath.ZeroInt(),err}
  if !g.ledger.balance(inner,module).Equal(before.Sub(n)){return sdkmath.ZeroInt(),fmt.Errorf("module burn delta mismatch")}
  return n,nil
 })
 if err!=nil{return err}
 cache.KVStore(g.ledger.key).Set([]byte(gatewaySequenceKey),[]byte(strconv.FormatUint(seq,10)))
 write();return nil
}


// Consumer ports narrow both the method surface and burn-source scope.
// They implement only the corresponding SDK expected-keeper interfaces.
// They are supplied when constructing new privileged SDK keepers, not
// installed by mutating an existing keeper or exporting its raw bank.
type stakingBankPort interface{stakingtypes.BankKeeper}
type governanceBankPort interface{govtypes.BankKeeper}
type stakingPort struct{stakingBankPort}
type governancePort struct{governanceBankPort}
var _ stakingtypes.BankKeeper=stakingPort{}
var _ govtypes.BankKeeper=governancePort{}

func(g BurnGateway) StakingPort()stakingtypes.BankKeeper{return stakingPort{g}}
func(g BurnGateway) GovernancePort()govtypes.BankKeeper{return governancePort{g}}
func(p stakingPort) BurnCoins(ctx context.Context,module string,coins sdk.Coins)error{
 if module!=stakingtypes.BondedPoolName&&module!=stakingtypes.NotBondedPoolName&&module!=stakingtypes.KeyRotationFeePoolName{return fmt.Errorf("staking burn source not allowed")}
 return p.stakingBankPort.BurnCoins(ctx,module,coins)
}
func(p governancePort) BurnCoins(ctx context.Context,module string,coins sdk.Coins)error{
 if module!=govtypes.ModuleName{return fmt.Errorf("governance burn source not allowed")}
 return p.governanceBankPort.BurnCoins(ctx,module,coins)
}

func gatewayOperationID(cfg Config,module,units string,height int64,ordinal,seq uint64)(string,error){
 identity,err:=json.Marshal(struct{
  Domain,Chain,Root,Module,Denom,Amount string
  Height int64
  Ordinal,Sequence uint64
 }{gatewayDomain,cfg.ChainID,cfg.Root,module,cfg.Denom,units,height,ordinal,seq})
 if err!=nil{return "",err}
 sum:=sha256.Sum256(identity)
 return hex.EncodeToString(sum[:]),nil
}

// VerifyGatewayBurnSource re-derives the exact module and sequence binding
// of a proven passport. It does not authorize the upstream action.
func VerifyGatewayBurnSource(c Config,p BurnPassport,module string,sequence uint64)error{
 kind:=""
 switch module{
 case govtypes.ModuleName:kind=govtypes.ModuleName
 case stakingtypes.BondedPoolName,stakingtypes.NotBondedPoolName,stakingtypes.KeyRotationFeePoolName:kind="staking-bank"
 default:return fmt.Errorf("unknown gateway source")
 }
 if sequence==0||p.Kind!=kind||p.Amount.IsNil()||!p.Amount.IsPositive(){return fmt.Errorf("gateway burn scope")}
 id,err:=gatewayOperationID(c,module,p.Amount.String(),p.Height,p.Ordinal,sequence)
 if err!=nil||id!=p.OperationID{return fmt.Errorf("gateway burn identity")}
 return nil
}
