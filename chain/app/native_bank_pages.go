package app

import(
 "context"
 "encoding/hex"
 "fmt"

 cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// ReviewCommittedNativeBankPages collects only one page of proofs at a
// time. It returns a complete bank inventory, NOT a liability report.
// The host must authenticate id and header and serialize access to the
// idle app. No public RPC, consensus hook or production authority.
func(a *App) ReviewCommittedNativeBankPages(ctx context.Context,header cmtproto.Header,id monetary.NativeCheckpointIdentity)(monetary.EVMNativeSnapshot,error){
 var empty monetary.EVMNativeSnapshot
 if err:=ctx.Err();err!=nil{return empty,err}
 n:=a.nativeRelease
 if n==nil||n.key==nil||n.genesisPin==""||n.genesisPin!=id.GenesisHash||n.network!=id.ChainID||
  header.ChainID!=id.ChainID||header.Height!=id.StateHeight||header.Time.IsZero()||id.StateHeight<1{return empty,fmt.Errorf("native bank page scope")}
 current:=func()bool{c:=a.LastCommitID();return c.Version==id.StateHeight&&hex.EncodeToString(c.Hash)==id.AppHash}
 if !current(){return empty,fmt.Errorf("native bank page commit mismatch")}
 budget:=custodyCollectionBudget{remaining:nativeReviewPayloadLimit}
 view:=a.NewUncachedContext(false,header)
 addresses,err:=a.nativeDenomAddresses(ctx,view,&budget);if err!=nil{return empty,err}
 read:=a.nativeProofReader(ctx,id,&budget,current)
 _,supplyKey,_,err:=money.NativeMonetaryProofKeys();if err!=nil{return empty,err}
 supply,err:=read(banktypes.StoreKey,supplyKey);if err!=nil{return empty,err}
 offset:=0
 bank,err:=money.VerifyNativeCustodyBankPages(id,supply,func()(money.NativeBankProofPage,error){
  page:=money.NativeBankProofPage{Identity:id,Offset:uint64(offset)}
  for offset<len(addresses)&&len(page.Accounts)<money.NativeBankProofPageLimit{
   address:=addresses[offset]
   key,e:=money.NativeCustodyBankKey(address);if e!=nil{return money.NativeBankProofPage{},e}
   row,e:=read(banktypes.StoreKey,key);if e!=nil{return money.NativeBankProofPage{},e}
   page.Accounts=append(page.Accounts,money.NativeBankProofAccount{Address:address,Row:row});offset++
  }
  page.Final=offset==len(addresses)
  return page,nil
 })
 if err!=nil{return empty,err}
 if err=ctx.Err();err!=nil{return empty,err}
 if !current(){return empty,fmt.Errorf("native bank page commit changed")}
 return bank,nil
}
