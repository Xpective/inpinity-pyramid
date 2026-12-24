package app

import (
 "context"
 "encoding/json"
 "fmt"

 sdk "github.com/cosmos/cosmos-sdk/types"
 "google.golang.org/grpc"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

// Test-only JSON transport of the existing exact intent and attestations.
// This is not a production Protobuf or public API. The canonical encoding
// check rejects duplicate/unknown fields, noncanonical numbers/whitespace,
// trailing input and altered field order. Bounds apply before decoding.
const fixtureLaunchPayloadLimit=16384

func decodeFixtureLaunchJSON[T any](raw string)(T,error){
 var out T
 if len(raw)==0||len(raw)>fixtureLaunchPayloadLimit{return out,fmt.Errorf("invalid launch payload size")}
 if e:=json.Unmarshal([]byte(raw),&out);e!=nil{return out,e}
 canonical,e:=json.Marshal(out);if e!=nil{return out,e}
 if string(canonical)!=raw{return out,fmt.Errorf("noncanonical launch payload")}
 return out,nil
}

type fixtureLaunchHandler func(sdk.Context,sdk.AccAddress,access.LaunchIntent,creator.SignedLaunchEvidence,creator.SignedLaunchEvidence)error

func fixturePublicLaunchMethod(launch fixtureLaunchHandler)grpc.MethodDesc{
 return grpc.MethodDesc{MethodName:"RegisterPublicProject",Handler:func(server any,ctx context.Context,decode func(any)error,interceptor grpc.UnaryServerInterceptor)(any,error){
  req:=new(MsgRegisterPublicProject)
  if e:=decode(req);e!=nil{return nil,e}
  call:=func(c context.Context,m any)(any,error){
   if launch==nil{return nil,fmt.Errorf("public launch fixture disabled")}
   v:=m.(*MsgRegisterPublicProject)
   owner,e:=sdk.AccAddressFromBech32(v.Owner);if e!=nil{return nil,e}
   if len(owner)!=20||owner.String()!=v.Owner{return nil,fmt.Errorf("noncanonical public launch owner")}
   sc:=sdk.UnwrapSDKContext(c)
   // Only the SDK ante-authenticated Finalize path may write.
   if sc.ExecMode()!=sdk.ExecModeFinalize||sc.BlockHeight()<=0||sc.TxIndex()<0||sc.MsgIndex()<0||len(sc.TxBytes())==0{
    return nil,fmt.Errorf("invalid signed launch execution context")
   }
   intent,e:=decodeFixtureLaunchJSON[access.LaunchIntent](v.IntentJson);if e!=nil{return nil,e}
   funding,e:=decodeFixtureLaunchJSON[creator.SignedLaunchEvidence](v.FundingJson);if e!=nil{return nil,e}
   approval,e:=decodeFixtureLaunchJSON[creator.SignedLaunchEvidence](v.ApprovalJson);if e!=nil{return nil,e}
   if e=launch(sc,owner,intent,funding,approval);e!=nil{return nil,e}
   return &CitizenResponse{},nil
  }
  if interceptor==nil{return call(ctx,req)}
  return interceptor(ctx,req,&grpc.UnaryServerInfo{Server:server,FullMethod:"/"+fixturePkg+".Msg/RegisterPublicProject"},call)
 }}
}
