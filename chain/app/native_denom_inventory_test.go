package app

import (
 "context"
 "encoding/binary"
 "fmt"
 "testing"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "github.com/cosmos/cosmos-sdk/types/query"
 banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
 "github.com/stretchr/testify/require"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

func TestNativeDenomInventoryBounds(t *testing.T){
 for _,n:=range []int{1,128,129,4096,4097,100000}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   offset:=0;calls:=0
   next:=func(_ context.Context,r *banktypes.QueryDenomOwnersRequest)(*banktypes.QueryDenomOwnersResponse,error){
    require.Equal(t,"uinpi",r.Denom);require.EqualValues(t,money.NativeBankProofPageLimit,r.Pagination.Limit)
    require.False(t,r.Pagination.CountTotal);require.Zero(t,r.Pagination.Offset)
    calls++
    page:=&banktypes.QueryDenomOwnersResponse{Pagination:&query.PageResponse{}}
    for len(page.DenomOwners)<money.NativeBankProofPageLimit&&offset<n{
     addr:=make([]byte,20);binary.BigEndian.PutUint64(addr[12:],uint64(offset+1));offset++
     page.DenomOwners=append(page.DenomOwners,&banktypes.DenomOwner{Address:sdk.AccAddress(addr).String(),Balance:sdk.NewInt64Coin("uinpi",1)})
    }
    if offset<n{page.Pagination.NextKey=[]byte(fmt.Sprint(offset))}
    return page,nil
   }
   budget:=custodyCollectionBudget{}
   rows,err:=collectNativeDenomAddresses(context.Background(),sdk.Context{},next,&budget)
   if n>money.NativeCustodyAccountLimit{
    require.Error(t,err);require.Nil(t,rows);require.Equal(t,32,calls)
   }else{require.NoError(t,err);require.Len(t,rows,n);require.Equal(t,n,budget.scanned)}
  })
 }
 addr:=make([]byte,20);addr[19]=1
 owner:=&banktypes.DenomOwner{Address:sdk.AccAddress(addr).String(),Balance:sdk.NewInt64Coin("uinpi",1)}
 for _,mode:=range []string{"foreign-denom","duplicate","empty-cursor","oversized-cursor","nil-page","repeated-cursor"}{
  t.Run(mode,func(t *testing.T){
   count:=0
   read:=func(_ context.Context,_ *banktypes.QueryDenomOwnersRequest)(*banktypes.QueryDenomOwnersResponse,error){
    count++;row:=*owner
    p:=&banktypes.QueryDenomOwnersResponse{DenomOwners:[]*banktypes.DenomOwner{&row},Pagination:&query.PageResponse{}}
    switch mode{
    case "foreign-denom":row.Balance=sdk.NewInt64Coin("other",1)
    case "duplicate":p.DenomOwners=append(p.DenomOwners,&row)
    case "empty-cursor":p.DenomOwners=nil;p.Pagination.NextKey=[]byte("next")
    case "oversized-cursor":p.Pagination.NextKey=make([]byte,257)
    case "nil-page":return nil,nil
    case "repeated-cursor":addr:=make([]byte,20);addr[19]=byte(count);row.Address=sdk.AccAddress(addr).String();p.Pagination.NextKey=[]byte("next")
    }
    return p,nil
   }
   rows,err:=collectNativeDenomAddresses(context.Background(),sdk.Context{},read,&custodyCollectionBudget{});require.Error(t,err);require.Nil(t,rows)
  })
 }
 cancelled,cancel:=context.WithCancel(context.Background());cancel()
 rows,err:=collectNativeDenomAddresses(cancelled,sdk.Context{},func(context.Context,*banktypes.QueryDenomOwnersRequest)(*banktypes.QueryDenomOwnersResponse,error){t.Fatal("cancelled query executed");return nil,nil},&custodyCollectionBudget{})
 require.Error(t,err);require.Nil(t,rows)
}
