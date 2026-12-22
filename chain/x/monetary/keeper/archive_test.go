package keeper

import(
 "encoding/json"
 "strings"
 "testing"

 sdkmath "cosmossdk.io/math"
 dbm "github.com/cosmos/cosmos-db"
 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/stretchr/testify/require"
)

func TestMonetaryStoreArchive(t *testing.T){
 db:=dbm.NewMemDB();defer db.Close()
 k,b,ctx,_:=open(t,db,false)
 require.NoError(t,k.Init(ctx,sdkmath.ZeroInt()))
 ctx=ctx.WithBlockHeight(2);require.NoError(t,k.EmitBlock(ctx))
 id:=strings.Repeat("a",64)
 execute:=func(c sdk.Context)(sdkmath.Int,error){
  b.write(c,"supply",b.read(c,"supply").SubRaw(7));return sdkmath.NewInt(7),nil
 }
 _,err:=k.ApplyStakingBurn(ctx,id,execute);require.NoError(t,err)
 require.NoError(t,k.MigrateV1ToV2(ctx,2))
 raw,pin,err:=k.ExportStore(ctx);require.NoError(t,err)
 require.ErrorContains(t,k.ImportStore(ctx,raw,pin),"empty")
 db2:=dbm.NewMemDB();defer db2.Close()
 other,bank,target,_:=open(t,db2,false);target=target.WithBlockHeight(2)
 require.ErrorContains(t,other.ImportStore(target,raw,pin),"backing")
 bank.write(target,"supply",b.read(ctx,"supply"))
 for _,name:=range buckets{
  key:=bankKey(ModuleName+"_"+name)
  bank.write(target,key,b.read(ctx,key))
 }
 require.ErrorContains(t,other.ImportStore(target,raw,strings.Repeat("0",64)),"pin")
 var doc StoreArchive;require.NoError(t,json.Unmarshal(raw,&doc))
 changed:=doc
 changed.Rows=append([]ArchiveRow{},doc.Rows...)
 changed.Rows=append(changed.Rows,changed.Rows[len(changed.Rows)-1])
 bad,err:=json.Marshal(changed);require.NoError(t,err)
 require.ErrorContains(t,other.ImportStore(target,bad,archiveDigest(bad)),"order")
 manifest,manifestPin,pages,err:=k.ExportStorePages(ctx,1);require.NoError(t,err)
 require.GreaterOrEqual(t,len(pages),3)
 recovered,recoveredPin,err:=ReassembleStorePages(manifest,manifestPin,pages)
 require.NoError(t,err);require.Equal(t,raw,recovered);require.Equal(t,pin,recoveredPin)
 require.Error(t,other.ImportStorePages(target,manifest,strings.Repeat("0",64),pages))
 require.Error(t,other.ImportStorePages(target,manifest,manifestPin,pages[:len(pages)-1]))
 swapped:=append([][]byte{},pages...);swapped[0],swapped[1]=swapped[1],swapped[0]
 require.Error(t,other.ImportStorePages(target,manifest,manifestPin,swapped))
 modified:=append([][]byte{},pages...)
 var first ArchivePage;require.NoError(t,json.Unmarshal(modified[0],&first))
 first.Rows[0].Value=append(first.Rows[0].Value,byte('x'))
 modified[0],err=json.Marshal(first);require.NoError(t,err)
 require.Error(t,other.ImportStorePages(target,manifest,manifestPin,modified))
 var m PageManifest;require.NoError(t,json.Unmarshal(manifest,&m))
 m.Header.Supply="0";fake,err:=json.Marshal(m);require.NoError(t,err)
 require.ErrorContains(t,other.ImportStorePages(target,fake,pageDigest(ArchivePagesSchema,fake),pages),"pin")
 // Failure leaves the empty target intact; the same V1 import checks
 // remain authoritative even with separately transported pages.
 require.NoError(t,other.ImportStorePages(target,manifest,manifestPin,pages))
 again,againPin,err:=other.ExportStore(target);require.NoError(t,err)
 require.Equal(t,raw,again);require.Equal(t,pin,againPin)
 _,err=other.ApplyStakingBurn(target,id,nil)
 require.Error(t,err)
 _,err=other.ApplyStakingBurn(target,id,func(sdk.Context)(sdkmath.Int,error){
  t.Fatal("replayed burn executed");return sdkmath.ZeroInt(),nil
 });require.ErrorContains(t,err,"replay")
 require.NoError(t,k.EmitBlock(ctx.WithBlockHeight(3)))
 require.NoError(t,other.EmitBlock(target.WithBlockHeight(3)))
 a,ap,err:=k.ExportStore(ctx.WithBlockHeight(3));require.NoError(t,err)
 z,zp,err:=other.ExportStore(target.WithBlockHeight(3));require.NoError(t,err)
 require.Equal(t,a,z);require.Equal(t,ap,zp)
}
