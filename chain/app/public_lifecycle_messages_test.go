package app

import(
 "context"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "google.golang.org/grpc"
)

type fixtureLifecycleHandler func(sdk.Context,sdk.AccAddress,string,string,string)error

func fixturePublicLifecycleMethod(handle fixtureLifecycleHandler)grpc.MethodDesc{
 return grpc.MethodDesc{MethodName:"PublicLifecycle",Handler:func(server any,ctx context.Context,decode func(any)error,interceptor grpc.UnaryServerInterceptor)(any,error){
  req:=new(MsgPublicLifecycle)
  if e:=decode(req);e!=nil{return nil,e}
  call:=func(c context.Context,m any)(any,error){
   if handle==nil{return nil,fmt.Errorf("public lifecycle fixture disabled")}
   v:=m.(*MsgPublicLifecycle)
   actor,e:=sdk.AccAddressFromBech32(v.Owner);if e!=nil{return nil,e}
   if len(actor)!=20||actor.String()!=v.Owner||len(v.Denom)>128||len(v.Action)>16||len(v.Units)>78{return nil,fmt.Errorf("invalid public lifecycle payload")}
   if e=handle(sdk.UnwrapSDKContext(c),actor,v.Denom,v.Action,v.Units);e!=nil{return nil,e}
   return &CitizenResponse{},nil
  }
  if interceptor==nil{return call(ctx,req)}
  return interceptor(ctx,req,&grpc.UnaryServerInfo{Server:server,FullMethod:"/"+fixturePkg+".Msg/PublicLifecycle"},call)
 }}
}
