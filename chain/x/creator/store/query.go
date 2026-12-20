package store

import (
	"context"
	"strconv"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

const LookupMethod = "/inpinity.creator.fixture.v1.Query/Lookup"

type entry struct {
	owner, claimedAt, denom, state string
}

// View detaches validated public fields from the mutable SDK context before
// serving concurrent requests. Refresh explicitly after a new commit.
type View struct {
	slots map[uint64]entry
}

func (k Keeper) Snapshot(ctx sdk.Context) (View, error) {
	g, err := k.Store.load(ctx)
	if err != nil {
		return View{}, err
	}
	claims, err := g.validate()
	if err != nil {
		return View{}, err
	}
	v := View{slots: make(map[uint64]entry, len(claims))}
	for id, c := range claims {
		v.slots[id] = entry{owner: c.Owner, claimedAt: strconv.FormatInt(c.At, 10)}
	}
	for _, p := range g.Registry.Projects {
		e := v.slots[p.Slot]
		e.denom, e.state = p.Charter.Denom, p.Status
		v.slots[p.Slot] = e
	}
	return v, nil
}

type lookupServer interface {
	Lookup(context.Context, *wrapperspb.UInt64Value) (*structpb.Struct, error)
}

func (v View) Lookup(_ context.Context, req *wrapperspb.UInt64Value) (*structpb.Struct, error) {
	id := req.GetValue()
	if id == 0 || id > 1_000_000 {
		return nil, status.Error(codes.InvalidArgument, "outside Genesis")
	}
	e, ok := v.slots[id]
	if !ok {
		return nil, status.Error(codes.NotFound, "no claim in snapshot")
	}
	return structpb.NewStruct(map[string]any{
		"slot": strconv.FormatUint(id, 10), "owner": e.owner, "claimed_at": e.claimedAt,
		"project_denom": e.denom, "project_status": e.state,
	})
}

// Register exposes only the fixture method on a caller-owned gRPC server.
func (v View) Register(server grpc.ServiceRegistrar) {
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "inpinity.creator.fixture.v1.Query",
		HandlerType: (*lookupServer)(nil),
		Methods:     []grpc.MethodDesc{{MethodName: "Lookup", Handler: lookupHandler}},
	}, v)
}

func lookupHandler(srv any, ctx context.Context, decode func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(wrapperspb.UInt64Value)
	if err := decode(req); err != nil {
		return nil, err
	}
	call := func(ctx context.Context, in any) (any, error) {
		return srv.(lookupServer).Lookup(ctx, in.(*wrapperspb.UInt64Value))
	}
	if interceptor == nil {
		return call(ctx, req)
	}
	return interceptor(ctx, req, &grpc.UnaryServerInfo{Server: srv, FullMethod: LookupMethod}, call)
}
