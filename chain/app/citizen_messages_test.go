package app

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"

	msgv1 "cosmossdk.io/api/cosmos/msg/v1"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
	gogo "github.com/cosmos/gogoproto/proto"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
	d "google.golang.org/protobuf/types/descriptorpb"

	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	"github.com/xpective/inpinity-pyramid/chain/x/creator/claim"
	creator "github.com/xpective/inpinity-pyramid/chain/x/creator/store"
)

// Test-only Protobuf contract. The descriptor and router are absent from chaind.
const fixturePkg = "inpinity.citizen.fixture.v1"
const fixtureFile = "inpinity/citizen/fixture/v1/tx.proto"

type MsgClaimSlot struct {
	Owner    string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
	Row      uint64 `protobuf:"varint,2,opt,name=row,proto3" json:"row,omitempty"`
	Position uint64 `protobuf:"varint,3,opt,name=position,proto3" json:"position,omitempty"`
}
type MsgReleaseCitizen struct {
	Owner string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
}
type MsgLockNativeCitizen struct {
 Owner string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
}
type MsgOpenCreatorProject struct {
 Owner string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
 Root string `protobuf:"bytes,2,opt,name=root,proto3" json:"root,omitempty"`
 Slot uint64 `protobuf:"varint,3,opt,name=slot,proto3" json:"slot,omitempty"`
 Name string `protobuf:"bytes,4,opt,name=name,proto3" json:"name,omitempty"`
 Creator string `protobuf:"bytes,5,opt,name=creator,proto3" json:"creator,omitempty"`
 Cap string `protobuf:"bytes,6,opt,name=cap,proto3" json:"cap,omitempty"`
 Decimals uint32 `protobuf:"varint,7,opt,name=decimals,proto3" json:"decimals,omitempty"`
}
type MsgStartCreatorProject struct {
 Owner string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
 Name string `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
}
type MsgManageCreatorProject struct {
 Owner string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
 Project string `protobuf:"bytes,2,opt,name=project,proto3" json:"project,omitempty"`
 Kind string `protobuf:"bytes,3,opt,name=kind,proto3" json:"kind,omitempty"`
}
type CitizenResponse struct{}
type MsgFundCreatorDraft struct {
 Owner string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
 Name string `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
 Units string `protobuf:"bytes,3,opt,name=units,proto3" json:"units,omitempty"`
}
type MsgRegisterPublicProject struct {
 Owner string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
 IntentJson string `protobuf:"bytes,2,opt,name=intent_json,json=intentJson,proto3" json:"intent_json,omitempty"`
 FundingJson string `protobuf:"bytes,3,opt,name=funding_json,json=fundingJson,proto3" json:"funding_json,omitempty"`
 ApprovalJson string `protobuf:"bytes,4,opt,name=approval_json,json=approvalJson,proto3" json:"approval_json,omitempty"`
}
type MsgPublicLifecycle struct {
 Owner string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
 Denom string `protobuf:"bytes,2,opt,name=denom,proto3" json:"denom,omitempty"`
 Action string `protobuf:"bytes,3,opt,name=action,proto3" json:"action,omitempty"`
 Units string `protobuf:"bytes,4,opt,name=units,proto3" json:"units,omitempty"`
}
func(m *MsgPublicLifecycle) Reset(){*m=MsgPublicLifecycle{}}
func(*MsgPublicLifecycle) ProtoMessage(){}
func(m *MsgPublicLifecycle) String()string{return gogo.CompactTextString(m)}
func(*MsgPublicLifecycle) Descriptor()([]byte,[]int){return fixtureDescriptor,[]int{9}}

func(m *MsgRegisterPublicProject) Reset(){*m=MsgRegisterPublicProject{}}
func(*MsgRegisterPublicProject) ProtoMessage(){}
func(m *MsgRegisterPublicProject) String()string{return gogo.CompactTextString(m)}
func(*MsgRegisterPublicProject) Descriptor()([]byte,[]int){return fixtureDescriptor,[]int{8}}

func(m *MsgFundCreatorDraft) Reset(){*m=MsgFundCreatorDraft{}}
func(*MsgFundCreatorDraft) ProtoMessage(){}
func(m *MsgFundCreatorDraft) String()string{return gogo.CompactTextString(m)}
func(*MsgFundCreatorDraft) Descriptor()([]byte,[]int){return fixtureDescriptor,[]int{7}}

func (m *MsgClaimSlot) Reset()                   { *m = MsgClaimSlot{} }
func (*MsgClaimSlot) ProtoMessage()              {}
func (m *MsgClaimSlot) String() string           { return gogo.CompactTextString(m) }
func (*MsgClaimSlot) Descriptor() ([]byte, []int) { return fixtureDescriptor, []int{0} }

func (m *MsgReleaseCitizen) Reset()              { *m = MsgReleaseCitizen{} }
func (*MsgReleaseCitizen) ProtoMessage()         {}
func (m *MsgReleaseCitizen) String() string      { return gogo.CompactTextString(m) }
func (*MsgReleaseCitizen) Descriptor() ([]byte, []int) { return fixtureDescriptor, []int{1} }

func (m *CitizenResponse) Reset()                { *m = CitizenResponse{} }
func (*CitizenResponse) ProtoMessage()           {}
func (*CitizenResponse) String() string          { return "{}" }
func (*CitizenResponse) Descriptor() ([]byte, []int) { return fixtureDescriptor, []int{6} }

func (m *MsgLockNativeCitizen) Reset() { *m = MsgLockNativeCitizen{} }
func (*MsgLockNativeCitizen) ProtoMessage() {}
func (m *MsgLockNativeCitizen) String() string { return gogo.CompactTextString(m) }
func (*MsgLockNativeCitizen) Descriptor() ([]byte, []int) { return fixtureDescriptor, []int{2} }

func (m *MsgOpenCreatorProject) Reset() { *m = MsgOpenCreatorProject{} }
func (*MsgOpenCreatorProject) ProtoMessage() {}
func (m *MsgOpenCreatorProject) String() string { return gogo.CompactTextString(m) }
func (*MsgOpenCreatorProject) Descriptor() ([]byte, []int) { return fixtureDescriptor, []int{3} }

func (m *MsgStartCreatorProject) Reset() { *m = MsgStartCreatorProject{} }
func (*MsgStartCreatorProject) ProtoMessage() {}
func (m *MsgStartCreatorProject) String() string { return gogo.CompactTextString(m) }
func (*MsgStartCreatorProject) Descriptor() ([]byte, []int) { return fixtureDescriptor, []int{4} }

func (m *MsgManageCreatorProject) Reset() { *m = MsgManageCreatorProject{} }
func (*MsgManageCreatorProject) ProtoMessage() {}
func (m *MsgManageCreatorProject) String() string { return gogo.CompactTextString(m) }
func (*MsgManageCreatorProject) Descriptor() ([]byte, []int) { return fixtureDescriptor, []int{5} }

// SDK envelope signer is the relayer, not the inner Ethereum signer.
type MsgEVMDeliveryFixture struct {
 Owner string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
 Raw string `protobuf:"bytes,2,opt,name=raw,proto3" json:"raw,omitempty"`
}
func(m *MsgEVMDeliveryFixture) Reset(){*m=MsgEVMDeliveryFixture{}}
func(*MsgEVMDeliveryFixture) ProtoMessage(){}
func(m *MsgEVMDeliveryFixture) String()string{return gogo.CompactTextString(m)}
func(*MsgEVMDeliveryFixture) Descriptor()([]byte,[]int){return fixtureDescriptor,[]int{11}}

var fixtureDescriptor []byte

func init() {
	field := func(name string, n int32, kind d.FieldDescriptorProto_Type) *d.FieldDescriptorProto {
		return &d.FieldDescriptorProto{Name: proto.String(name), Number: proto.Int32(n),
			Type: kind.Enum(), Label: d.FieldDescriptorProto_LABEL_OPTIONAL.Enum()}
	}
	svc := &d.ServiceDescriptorProto{Name: proto.String("Msg"), Options: &d.ServiceOptions{}}
	proto.SetExtension(svc.Options, msgv1.E_Service, true)
	fd := &d.FileDescriptorProto{Name: proto.String(fixtureFile), Package: proto.String(fixturePkg),
		Syntax: proto.String("proto3"), Dependency: []string{"cosmos/msg/v1/msg.proto"},
		Service: []*d.ServiceDescriptorProto{svc}}
	for _, name := range []string{"ClaimSlot", "ReleaseCitizen", "LockNativeCitizen", "OpenCreatorProject", "StartCreatorProject", "ManageCreatorProject"} {
		m := &d.DescriptorProto{Name: proto.String("Msg"+name), Options: &d.MessageOptions{},
			Field: []*d.FieldDescriptorProto{field("owner", 1, d.FieldDescriptorProto_TYPE_STRING)}}
		proto.SetExtension(m.Options, msgv1.E_Signer, []string{"owner"})
		if name == "ClaimSlot" {
			m.Field = append(m.Field, field("row", 2, d.FieldDescriptorProto_TYPE_UINT64), field("position", 3, d.FieldDescriptorProto_TYPE_UINT64))
		}
  if name == "OpenCreatorProject" {
   m.Field = append(m.Field, field("root",2,d.FieldDescriptorProto_TYPE_STRING),field("slot",3,d.FieldDescriptorProto_TYPE_UINT64),field("name",4,d.FieldDescriptorProto_TYPE_STRING),field("creator",5,d.FieldDescriptorProto_TYPE_STRING),field("cap",6,d.FieldDescriptorProto_TYPE_STRING),field("decimals",7,d.FieldDescriptorProto_TYPE_UINT32))
  }
  if name=="StartCreatorProject" {m.Field=append(m.Field,field("name",2,d.FieldDescriptorProto_TYPE_STRING))}
  if name=="ManageCreatorProject" {m.Field=append(m.Field,field("project",2,d.FieldDescriptorProto_TYPE_STRING),field("kind",3,d.FieldDescriptorProto_TYPE_STRING))}
		fd.MessageType = append(fd.MessageType, m)
		svc.Method = append(svc.Method, &d.MethodDescriptorProto{Name: proto.String(name),
			InputType: proto.String("."+fixturePkg+".Msg"+name), OutputType: proto.String("."+fixturePkg+".CitizenResponse")})
	}
	fd.MessageType = append(fd.MessageType, &d.DescriptorProto{Name: proto.String("CitizenResponse")})
 funding:=&d.DescriptorProto{Name:proto.String("MsgFundCreatorDraft"),Options:&d.MessageOptions{},
  Field:[]*d.FieldDescriptorProto{field("owner",1,d.FieldDescriptorProto_TYPE_STRING),field("name",2,d.FieldDescriptorProto_TYPE_STRING),field("units",3,d.FieldDescriptorProto_TYPE_STRING)}}
 proto.SetExtension(funding.Options,msgv1.E_Signer,[]string{"owner"})
 fd.MessageType=append(fd.MessageType,funding)
 svc.Method=append(svc.Method,&d.MethodDescriptorProto{Name:proto.String("FundCreatorDraft"),InputType:proto.String("."+fixturePkg+".MsgFundCreatorDraft"),OutputType:proto.String("."+fixturePkg+".CitizenResponse")})
 launch:=&d.DescriptorProto{Name:proto.String("MsgRegisterPublicProject"),Options:&d.MessageOptions{},
  Field:[]*d.FieldDescriptorProto{field("owner",1,d.FieldDescriptorProto_TYPE_STRING),field("intent_json",2,d.FieldDescriptorProto_TYPE_STRING),
   field("funding_json",3,d.FieldDescriptorProto_TYPE_STRING),field("approval_json",4,d.FieldDescriptorProto_TYPE_STRING)}}
 proto.SetExtension(launch.Options,msgv1.E_Signer,[]string{"owner"})
 fd.MessageType=append(fd.MessageType,launch)
 svc.Method=append(svc.Method,&d.MethodDescriptorProto{Name:proto.String("RegisterPublicProject"),InputType:proto.String("."+fixturePkg+".MsgRegisterPublicProject"),OutputType:proto.String("."+fixturePkg+".CitizenResponse")})
 lifecycle:=&d.DescriptorProto{Name:proto.String("MsgPublicLifecycle"),Options:&d.MessageOptions{},
  Field:[]*d.FieldDescriptorProto{field("owner",1,d.FieldDescriptorProto_TYPE_STRING),field("denom",2,d.FieldDescriptorProto_TYPE_STRING),
   field("action",3,d.FieldDescriptorProto_TYPE_STRING),field("units",4,d.FieldDescriptorProto_TYPE_STRING)}}
 proto.SetExtension(lifecycle.Options,msgv1.E_Signer,[]string{"owner"})
 fd.MessageType=append(fd.MessageType,lifecycle)
 svc.Method=append(svc.Method,&d.MethodDescriptorProto{Name:proto.String("PublicLifecycle"),InputType:proto.String("."+fixturePkg+".MsgPublicLifecycle"),OutputType:proto.String("."+fixturePkg+".CitizenResponse")})
 bundle:=&d.DescriptorProto{Name:proto.String("MsgBundleAnchorFixture"),Options:&d.MessageOptions{},Field:[]*d.FieldDescriptorProto{field("owner",1,d.FieldDescriptorProto_TYPE_STRING),field("candidate",2,d.FieldDescriptorProto_TYPE_STRING),field("manifest",3,d.FieldDescriptorProto_TYPE_STRING),field("pin",4,d.FieldDescriptorProto_TYPE_STRING)}}
 proto.SetExtension(bundle.Options,msgv1.E_Signer,[]string{"owner"})
 fd.MessageType=append(fd.MessageType,bundle)
 svc.Method=append(svc.Method,&d.MethodDescriptorProto{Name:proto.String("BundleAnchorFixture"),InputType:proto.String("."+fixturePkg+".MsgBundleAnchorFixture"),OutputType:proto.String("."+fixturePkg+".CitizenResponse")})
 evm:=&d.DescriptorProto{Name:proto.String("MsgEVMDeliveryFixture"),Options:&d.MessageOptions{},Field:[]*d.FieldDescriptorProto{field("owner",1,d.FieldDescriptorProto_TYPE_STRING),field("raw",2,d.FieldDescriptorProto_TYPE_STRING)}}
 proto.SetExtension(evm.Options,msgv1.E_Signer,[]string{"owner"})
 fd.MessageType=append(fd.MessageType,evm)
 svc.Method=append(svc.Method,&d.MethodDescriptorProto{Name:proto.String("EVMDeliveryFixture"),InputType:proto.String("."+fixturePkg+".MsgEVMDeliveryFixture"),OutputType:proto.String("."+fixturePkg+".CitizenResponse")})
	raw, err := proto.Marshal(fd)
	if err != nil { panic(err) }
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(raw); err != nil { panic(err) }
	if err := w.Close(); err != nil { panic(err) }
	fixtureDescriptor = buf.Bytes()
	gogo.RegisterType((*MsgClaimSlot)(nil), fixturePkg+".MsgClaimSlot")
	gogo.RegisterType((*MsgReleaseCitizen)(nil), fixturePkg+".MsgReleaseCitizen")
	gogo.RegisterType((*CitizenResponse)(nil), fixturePkg+".CitizenResponse")
 gogo.RegisterType((*MsgLockNativeCitizen)(nil), fixturePkg+".MsgLockNativeCitizen")
	gogo.RegisterType((*MsgOpenCreatorProject)(nil), fixturePkg+".MsgOpenCreatorProject")
 gogo.RegisterType((*MsgStartCreatorProject)(nil), fixturePkg+".MsgStartCreatorProject")
 gogo.RegisterType((*MsgManageCreatorProject)(nil), fixturePkg+".MsgManageCreatorProject")
 gogo.RegisterType((*MsgFundCreatorDraft)(nil),fixturePkg+".MsgFundCreatorDraft")
 gogo.RegisterType((*MsgRegisterPublicProject)(nil),fixturePkg+".MsgRegisterPublicProject")
 gogo.RegisterType((*MsgPublicLifecycle)(nil),fixturePkg+".MsgPublicLifecycle")
 gogo.RegisterType((*MsgBundleAnchorFixture)(nil),fixturePkg+".MsgBundleAnchorFixture")
 gogo.RegisterType((*MsgEVMDeliveryFixture)(nil),fixturePkg+".MsgEVMDeliveryFixture")
 gogo.RegisterFile(fixtureFile, fixtureDescriptor)
}

type fixtureServer struct {
	deposits escrow.Keeper
	claims creator.Keeper
}

func (s fixtureServer) handle(c context.Context, req any) (any, error) {
	ctx := sdk.UnwrapSDKContext(c)
	var err error
	switch m := req.(type) {
	case *MsgManageCreatorProject:
  addr,e:=sdk.AccAddressFromBech32(m.Owner)
  if e!=nil{return nil,e}
  if len(addr)!=20||addr.String()!=m.Owner{return nil,fmt.Errorf("noncanonical lifecycle actor")}
  err=s.claims.ManageFundedProjectFromSDK(ctx,s.deposits,addr,m.Project,m.Kind)
 case *MsgStartCreatorProject:
  addr,e:=sdk.AccAddressFromBech32(m.Owner)
  if e!=nil{return nil,e}
  if len(addr)!=20||addr.String()!=m.Owner{return nil,fmt.Errorf("noncanonical draft owner")}
  err=s.claims.StartProjectFromSDK(ctx,addr,m.Name)
 case *MsgOpenCreatorProject:
  addr,e:=sdk.AccAddressFromBech32(m.Owner)
  if e!=nil{return nil,e}
  if len(addr)!=20||addr.String()!=m.Owner||m.Decimals>18{return nil,fmt.Errorf("invalid creator signer or decimals")}
  err=s.claims.OpenProjectFromSDK(ctx,s.deposits,addr,creator.OpenProjectRequest{Root:m.Root,Name:m.Name,Creator:m.Creator,Cap:m.Cap,Slot:m.Slot,Decimals:uint8(m.Decimals)})
 case *MsgLockNativeCitizen:
  addr, e := sdk.AccAddressFromBech32(m.Owner)
  if e != nil { return nil, e }
  if len(addr)!=20 || addr.String()!=m.Owner { return nil, fmt.Errorf("noncanonical native citizen owner") }
  err = s.deposits.LockNative(ctx, addr)
 case *MsgClaimSlot:
		addr, e := sdk.AccAddressFromBech32(m.Owner)
		if e != nil { return nil, e }
		err = s.claims.ClaimFromSDK(ctx, s.deposits, addr, claim.Slot{Row: m.Row, Position: m.Position})
	case *MsgReleaseCitizen:
		addr, e := sdk.AccAddressFromBech32(m.Owner)
		if e != nil { return nil, e }
		err = s.claims.ReleaseFromSDK(ctx, s.deposits, addr)
	default:
		return nil, fmt.Errorf("unknown fixture request")
	}
	if err != nil { return nil, err }
	return &CitizenResponse{}, nil
}

func fixtureMethod(name string, newRequest func() sdk.Msg) grpc.MethodDesc {
	return grpc.MethodDesc{MethodName: name, Handler: func(server any, ctx context.Context, decode func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
		req := newRequest()
		if err := decode(req); err != nil { return nil, err }
		call := func(c context.Context, m any) (any, error) { return server.(fixtureServer).handle(c, m) }
		if interceptor == nil { return call(ctx, req) }
		return interceptor(ctx, req, &grpc.UnaryServerInfo{Server: server, FullMethod: "/"+fixturePkg+".Msg/"+name}, call)
	}}
}

type fixtureFundingHandler func(sdk.Context,sdk.AccAddress,string,string)error

func fixtureFundingMethod(fund fixtureFundingHandler)grpc.MethodDesc{
 return grpc.MethodDesc{MethodName:"FundCreatorDraft",Handler:func(server any,ctx context.Context,decode func(any)error,interceptor grpc.UnaryServerInterceptor)(any,error){
  req:=new(MsgFundCreatorDraft)
  if e:=decode(req);e!=nil{return nil,e}
  call:=func(c context.Context,m any)(any,error){
   if fund==nil{return nil,fmt.Errorf("draft funding fixture disabled")}
   v:=m.(*MsgFundCreatorDraft)
   owner,e:=sdk.AccAddressFromBech32(v.Owner);if e!=nil{return nil,e}
   if len(owner)!=20||owner.String()!=v.Owner{return nil,fmt.Errorf("noncanonical draft funding owner")}
   if e=fund(sdk.UnwrapSDKContext(c),owner,v.Name,v.Units);e!=nil{return nil,e}
   return &CitizenResponse{},nil
  }
  if interceptor==nil{return call(ctx,req)}
  return interceptor(ctx,req,&grpc.UnaryServerInfo{Server:server,FullMethod:"/"+fixturePkg+".Msg/FundCreatorDraft"},call)
 }}
}
func (s fixtureServer) register(a *App) {s.registerWithFunding(a,nil)}
func (s fixtureServer) registerWithFunding(a *App,fund fixtureFundingHandler) {s.registerWithLaunch(a,fund,nil)}
func (s fixtureServer) registerWithLaunch(a *App,fund fixtureFundingHandler,launch fixtureLaunchHandler) {s.registerWithLifecycle(a,fund,launch,nil)}
func (s fixtureServer) registerWithLifecycle(a *App,fund fixtureFundingHandler,launch fixtureLaunchHandler,lifecycle fixtureLifecycleHandler) {s.registerWithKnowledge(a,fund,launch,lifecycle,nil)}
func (s fixtureServer) registerWithKnowledge(a *App,fund fixtureFundingHandler,launch fixtureLaunchHandler,lifecycle fixtureLifecycleHandler,knowledge fixtureKnowledgeHandler) {
 s.registerWithEVM(a,fund,launch,lifecycle,knowledge,nil)
}
type fixtureEVMHandler func(sdk.Context,sdk.AccAddress,string)error
func fixtureEVMMethod(run fixtureEVMHandler)grpc.MethodDesc{
 return grpc.MethodDesc{MethodName:"EVMDeliveryFixture",Handler:func(server any,ctx context.Context,decode func(any)error,interceptor grpc.UnaryServerInterceptor)(any,error){
  req:=new(MsgEVMDeliveryFixture)
  if e:=decode(req);e!=nil{return nil,e}
  call:=func(c context.Context,m any)(any,error){
   if run==nil{return nil,fmt.Errorf("EVM delivery fixture disabled")}
   v:=m.(*MsgEVMDeliveryFixture)
   relay,e:=sdk.AccAddressFromBech32(v.Owner);if e!=nil{return nil,e}
   if len(relay)!=20||relay.String()!=v.Owner{return nil,fmt.Errorf("noncanonical relay")}
   if e=run(sdk.UnwrapSDKContext(c),relay,v.Raw);e!=nil{return nil,e}
   return &CitizenResponse{},nil
  }
  if interceptor==nil{return call(ctx,req)}
  return interceptor(ctx,req,&grpc.UnaryServerInfo{Server:server,FullMethod:"/"+fixturePkg+".Msg/EVMDeliveryFixture"},call)
 }}
}
func (s fixtureServer) registerWithEVM(a *App,fund fixtureFundingHandler,launch fixtureLaunchHandler,lifecycle fixtureLifecycleHandler,knowledge fixtureKnowledgeHandler,evm fixtureEVMHandler) {
	desc := &grpc.ServiceDesc{ServiceName: fixturePkg+".Msg", Metadata: fixtureFile, HandlerType: (*interface{})(nil),
		Methods: []grpc.MethodDesc{
			fixtureMethod("ClaimSlot", func() sdk.Msg { return new(MsgClaimSlot) }),
			fixtureMethod("ReleaseCitizen", func() sdk.Msg { return new(MsgReleaseCitizen) }),
   fixtureMethod("LockNativeCitizen", func() sdk.Msg { return new(MsgLockNativeCitizen) }),
   fixtureMethod("OpenCreatorProject", func() sdk.Msg { return new(MsgOpenCreatorProject) }),
   fixtureMethod("StartCreatorProject", func() sdk.Msg { return new(MsgStartCreatorProject) }),
   fixtureMethod("ManageCreatorProject", func() sdk.Msg { return new(MsgManageCreatorProject) }),
   fixtureFundingMethod(fund),
   fixturePublicLaunchMethod(launch),
   fixturePublicLifecycleMethod(lifecycle),
   fixtureKnowledgeMethod(knowledge),
   fixtureEVMMethod(evm),
		}}
	msgservice.RegisterMsgServiceDesc(a.InterfaceRegistry(), desc)
	a.MsgServiceRouter().RegisterService(desc, s)
}
