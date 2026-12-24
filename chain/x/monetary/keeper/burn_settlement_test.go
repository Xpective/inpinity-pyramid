package keeper

import(
 "context"
 "fmt"
 "strings"
 "testing"

 sdkmath "cosmossdk.io/math"
 dbm "github.com/cosmos/cosmos-db"
 sdk "github.com/cosmos/cosmos-sdk/types"
 authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
 govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
 "github.com/stretchr/testify/require"
)

// Uses the same SDK multistore cache as the keeper. Deliberately faulty
// transfers can misdirect a debit/credit or mutate a checked account later.
type burnSettlementFixture struct{
 fixtureBank
 fault,lateKey string
}
func(b burnSettlementFixture) transfer(c context.Context,from,to string,coins sdk.Coins)error{
 n:=coins.AmountOf("uinpi");v:=b.read(c,from)
 if v.LT(n){return fmt.Errorf("fixture insufficient funds")}
 if b.fault!="debit"{b.write(c,from,v.Sub(n))}
 if b.fault!="credit"{b.write(c,to,b.read(c,to).Add(n))}
 if b.fault=="supply"{b.write(c,"supply",b.read(c,"supply").AddRaw(1))}
 return nil
}
func(b burnSettlementFixture) SendCoinsFromAccountToModule(c context.Context,from sdk.AccAddress,to string,v sdk.Coins)error{
 return b.transfer(c,"balance/"+from.String(),bankKey(to),v)
}
func(b burnSettlementFixture) SendCoinsFromModuleToAccount(c context.Context,from string,to sdk.AccAddress,v sdk.Coins)error{
 return b.transfer(c,bankKey(from),"balance/"+to.String(),v)
}
func(b burnSettlementFixture) SendCoinsFromModuleToModule(c context.Context,from,to string,v sdk.Coins)error{
 return b.transfer(c,bankKey(from),bankKey(to),v)
}
func(b burnSettlementFixture) BurnCoins(c context.Context,module string,v sdk.Coins)error{
 if e:=b.fixtureBank.BurnCoins(c,module,v);e!=nil{return e}
 if b.fault=="late"{b.write(c,b.lateKey,b.read(c,b.lateKey).AddRaw(1))}
 if b.fault=="failure"{return fmt.Errorf("injected late bank error")}
 return nil
}

func TestBurnSettlementNamedAccountDeltas(t *testing.T){
 for _,kind:=range []string{"voluntary","humanity","gov","fee"}{
  for _,fault:=range []string{"debit","credit","supply","late","failure",""}{
   t.Run(kind+"/"+fault,func(t *testing.T){
    db:=dbm.NewMemDB();defer db.Close()
    k,b,ctx,_:=open(t,db,false)
    owner:=sdk.AccAddress([]byte(strings.Repeat("a",20)))
    recipient:=sdk.AccAddress([]byte(strings.Repeat("b",20)))
    ownerKey,recipientKey:="balance/"+owner.String(),"balance/"+recipient.String()
    b.write(ctx,"supply",sdkmath.NewInt(1000))
    b.write(ctx,ownerKey,sdkmath.NewInt(400))
    b.write(ctx,recipientKey,sdkmath.NewInt(200))
    b.write(ctx,bankKey(govtypes.ModuleName),sdkmath.NewInt(200))
    b.write(ctx,bankKey(authtypes.FeeCollectorName),sdkmath.NewInt(200))
    require.NoError(t,k.Init(ctx,sdkmath.NewInt(1000)))
    ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
    source:=ownerKey;burn:=int64(17);late:=ownerKey
    switch kind{
    case "humanity":source=bankKey(ModuleName+"_humanity");burn=1;late=recipientKey
    case "gov":source=bankKey(govtypes.ModuleName);late=source
    case "fee":source=bankKey(authtypes.FeeCollectorName);late=source
    }
    keys:=[]string{"supply",ownerKey,recipientKey,bankKey(ModuleName),bankKey(ModuleName+"_humanity"),bankKey(govtypes.ModuleName),bankKey(authtypes.FeeCollectorName)}
    before:=map[string]sdkmath.Int{}
    for _,key:=range keys{before[key]=b.read(ctx,key)}
    state,e:=k.State(ctx);require.NoError(t,e)
    k.bank=burnSettlementFixture{b,fault,late}
    id:=strings.Repeat("c",64)
    execute:=func()error{
     switch kind{
     case "voluntary":return k.BurnOwn(ctx,id,owner,sdkmath.NewInt(17))
     case "humanity":return k.SettleHumanity(ctx,id,recipient,sdkmath.NewInt(17))
     case "gov":return k.BurnApprovedModuleFunds(ctx,id,govtypes.ModuleName,sdkmath.NewInt(17))
     default:return k.BurnApprovedModuleFunds(ctx,id,authtypes.FeeCollectorName,sdkmath.NewInt(17))
     }
    }
    if fault!=""{
     require.Error(t,execute())
     for _,key:=range keys{require.Equal(t,before[key],b.read(ctx,key),key)}
     after,e:=k.State(ctx);require.NoError(t,e);require.Equal(t,state,after)
     require.False(t,ctx.KVStore(k.key).Has([]byte(burnPrefix+id)))
     k.bank=burnSettlementFixture{b,"",""}
    }
    require.NoError(t,execute())
    require.Equal(t,before[source].SubRaw(17),b.read(ctx,source))
    if kind=="humanity"{require.Equal(t,before[recipientKey].AddRaw(16),b.read(ctx,recipientKey))}
    require.Equal(t,before["supply"].SubRaw(burn),b.read(ctx,"supply"))
    require.True(t,b.read(ctx,bankKey(ModuleName)).IsZero())
    audit,e:=k.AuditBurns(ctx,1);require.NoError(t,e)
    require.Equal(t,sdkmath.NewInt(burn),audit.ExternalBurned)
    require.Error(t,execute())
   })
  }
 }
}

func TestHumanityZeroBurnAndAliases(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
 k.bank=burnSettlementFixture{b,"",""}
 id:=strings.Repeat("d",64)
 for _,module:=range []string{ModuleName,ModuleName+"_humanity"}{
  require.ErrorContains(t,k.SettleHumanity(ctx,id,authtypes.NewModuleAddress(module),sdkmath.NewInt(9)),"aliases")
  require.False(t,ctx.KVStore(k.key).Has([]byte(burnPrefix+id)))
 }
 require.ErrorContains(t,k.BurnOwn(ctx,id,authtypes.NewModuleAddress(ModuleName),sdkmath.OneInt()),"aliases")
 recipient:=sdk.AccAddress([]byte(strings.Repeat("e",20)))
 supply:=b.read(ctx,"supply");reserve:=b.read(ctx,bankKey(ModuleName+"_humanity"))
 require.NoError(t,k.SettleHumanity(ctx,id,recipient,sdkmath.NewInt(9)))
 require.Equal(t,supply,b.read(ctx,"supply"))
 require.Equal(t,reserve.SubRaw(9),b.read(ctx,bankKey(ModuleName+"_humanity")))
 require.Equal(t,sdkmath.NewInt(9),b.GetBalance(ctx,recipient,"uinpi").Amount)
 audit,e:=k.AuditBurns(ctx,1);require.NoError(t,e)
 require.True(t,audit.ExternalBurned.IsZero());require.Equal(t,uint64(1),audit.PassportRecords)
}
