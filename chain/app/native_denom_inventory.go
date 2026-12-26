package app

import (
 "context"
 "encoding/hex"
 "fmt"
 "sort"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/cosmos/cosmos-sdk/types/query"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// DenomOwners uses the SDK's denomination reverse index. The index is
// used solely to select candidate keys. Every amount is independently
// verified by membership and the complete positive supply sum.
type nativeDenomQuery func(context.Context,*banktypes.QueryDenomOwnersRequest)(*banktypes.QueryDenomOwnersResponse,error)

func collectNativeDenomAddresses(ctx context.Context,view sdk.Context,read nativeDenomQuery,budget *custodyCollectionBudget)([]string,error){
 if read==nil||budget==nil{return nil,fmt.Errorf("native denomination query missing")}
 var addresses []string
 var cursor []byte
 seen:=map[string]bool{}
 cursors:=map[string]bool{}
 for {
  if err:=ctx.Err();err!=nil{return nil,err}
  page,err:=read(view,&banktypes.QueryDenomOwnersRequest{Denom:lock.NativeDenom,Pagination:&query.PageRequest{Key:cursor,Limit:money.NativeBankProofPageLimit}})
  if err!=nil{return nil,err}
  if page==nil||page.Pagination==nil||len(page.DenomOwners)>money.NativeBankProofPageLimit{return nil,fmt.Errorf("native denomination page shape")}
  for _,row:=range page.DenomOwners{
   if !budget.visit(){return nil,fmt.Errorf("native custody balance scan limit")}
   if row==nil||row.Balance.Denom!=lock.NativeDenom||row.Balance.Amount.IsNil()||!row.Balance.Amount.IsPositive(){return nil,fmt.Errorf("native denomination owner")}
   addr,err:=sdk.AccAddressFromBech32(row.Address)
   if err!=nil||len(addr)!=20&&len(addr)!=32||addr.String()!=row.Address{return nil,fmt.Errorf("native denomination address")}
   key:=hex.EncodeToString(addr)
   if seen[key]||len(addresses)>=money.NativeCustodyAccountLimit{return nil,fmt.Errorf("native denomination inventory limit or duplicate")}
   seen[key]=true;addresses=append(addresses,key)
  }
  next:=page.Pagination.NextKey
  if len(next)==0{break}
  if len(page.DenomOwners)==0||len(next)>256||cursors[string(next)]||len(addresses)>=money.NativeCustodyAccountLimit{return nil,fmt.Errorf("native denomination cursor or inventory limit")}
  cursors[string(next)]=true
  cursor=append([]byte(nil),next...)
 }
 if err:=ctx.Err();err!=nil{return nil,err}
 if len(addresses)==0{return nil,fmt.Errorf("native denomination inventory empty")}
 sort.Strings(addresses)
 return addresses,nil
}

func(a *App) nativeDenomAddresses(ctx context.Context,view sdk.Context,budget *custodyCollectionBudget)([]string,error){
 // Do not silently fall back to an unbounded all-denomination scan.
 bank,ok:=a.BankKeeper.(interface{
  DenomOwners(context.Context,*banktypes.QueryDenomOwnersRequest)(*banktypes.QueryDenomOwnersResponse,error)
 })
 if !ok{return nil,fmt.Errorf("native bank denomination index unavailable")}
 return collectNativeDenomAddresses(ctx,view,bank.DenomOwners,budget)
}
