// Package testpb defines a minimal gRPC service descriptor over standard
// protobuf wrapperspb messages for in-memory bufconn tests.
package testpb

import (
	"context"

	stdgrpc "google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// EchoServiceServer is the server API for EchoService.
type EchoServiceServer interface {
	Echo(context.Context, *wrapperspb.StringValue) (*wrapperspb.StringValue, error)
}

// RegisterEchoServiceServer registers srv on s.
func RegisterEchoServiceServer(s stdgrpc.ServiceRegistrar, srv EchoServiceServer) {
	s.RegisterService(&EchoServiceDesc, srv)
}

func echoHandler(srv any, ctx context.Context, dec func(any) error, interceptor stdgrpc.UnaryServerInterceptor) (any, error) {
	in := new(wrapperspb.StringValue)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(EchoServiceServer).Echo(ctx, in)
	}
	info := &stdgrpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/testpb.EchoService/Echo",
	}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(EchoServiceServer).Echo(ctx, req.(*wrapperspb.StringValue))
	}
	return interceptor(ctx, in, info, handler)
}

// EchoServiceDesc describes testpb.EchoService for grpc.Server registration.
var EchoServiceDesc = stdgrpc.ServiceDesc{
	ServiceName: "testpb.EchoService",
	HandlerType: (*EchoServiceServer)(nil),
	Methods: []stdgrpc.MethodDesc{
		{
			MethodName: "Echo",
			Handler:    echoHandler,
		},
	},
	Streams:  []stdgrpc.StreamDesc{},
	Metadata: "echo.proto",
}
