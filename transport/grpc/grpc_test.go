package grpc_test

import (
	"context"
	"net"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	stdgrpc "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/wrapperspb"

	kitgrpc "github.com/gamecrafters-io/go-kit/transport/grpc"
	"github.com/gamecrafters-io/go-kit/transport/grpc/internal/testpb"
)

type echoBinding struct {
	handler kitgrpc.Handler[wrapperspb.StringValue, wrapperspb.StringValue]
}

func (b *echoBinding) Echo(ctx context.Context, req *wrapperspb.StringValue) (*wrapperspb.StringValue, error) {
	_, resp, err := b.handler.ServeGRPC(ctx, req)
	return resp, err
}

type tenantKey struct{}

func TestBufconnUnaryRoundTripMetadataAndStatus(t *testing.T) {
	lis := bufconn.Listen(1 << 20)
	t.Cleanup(func() { _ = lis.Close() })

	var gotMethod string
	kitSrv := kitgrpc.NewServer(
		func(ctx context.Context, msg string) (string, error) {
			gotMethod, _ = kitgrpc.MethodFromContext(ctx)
			if msg == "fail" {
				return "", status.Error(codes.InvalidArgument, "bad message")
			}
			tenant, _ := ctx.Value(tenantKey{}).(string)
			return tenant + ":" + strings.ToUpper(msg), nil
		},
		func(_ context.Context, pb *wrapperspb.StringValue) (string, error) {
			return pb.GetValue(), nil
		},
		func(_ context.Context, resp string) (*wrapperspb.StringValue, error) {
			return wrapperspb.String(resp), nil
		},
		kitgrpc.ServerBefore[string, string, wrapperspb.StringValue, wrapperspb.StringValue](
			func(ctx context.Context, md metadata.MD) context.Context {
				carrier := kitgrpc.MetadataCarrier(md)
				return context.WithValue(ctx, tenantKey{}, carrier.Get("x-tenant"))
			},
		),
		kitgrpc.ServerAfter[string, string, wrapperspb.StringValue, wrapperspb.StringValue](
			func(ctx context.Context, header, _ *metadata.MD) context.Context {
				kitgrpc.MetadataCarrier(*header).Set("x-served-by", "go-kit-grpc")
				return ctx
			},
		),
	)

	grpcSrv := stdgrpc.NewServer(stdgrpc.UnaryInterceptor(kitgrpc.Interceptor))
	testpb.RegisterEchoServiceServer(grpcSrv, &echoBinding{handler: kitSrv})
	go func() {
		_ = grpcSrv.Serve(lis)
	}()
	t.Cleanup(grpcSrv.Stop)

	conn, err := stdgrpc.NewClient(
		"passthrough:///bufnet",
		stdgrpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		stdgrpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc.NewClient() unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	var respHeader string
	var gotProto *wrapperspb.StringValue
	clientEP := kitgrpc.NewClient(
		conn,
		"testpb.EchoService",
		"Echo",
		func(_ context.Context, msg string) (*wrapperspb.StringValue, error) {
			return wrapperspb.String(msg), nil
		},
		func(_ context.Context, pb *wrapperspb.StringValue) (string, error) {
			gotProto = pb
			return pb.GetValue(), nil
		},
		kitgrpc.ClientBefore[string, string, wrapperspb.StringValue, wrapperspb.StringValue](
			func(ctx context.Context, md *metadata.MD) context.Context {
				kitgrpc.MetadataCarrier(*md).Set("X-Tenant", "acme")
				return ctx
			},
		),
		kitgrpc.ClientAfter[string, string, wrapperspb.StringValue, wrapperspb.StringValue](
			func(ctx context.Context, header, _ metadata.MD) context.Context {
				respHeader = kitgrpc.MetadataCarrier(header).Get("x-served-by")
				return ctx
			},
		),
	).Endpoint()

	got, err := clientEP(t.Context(), "ping")
	if err != nil {
		t.Fatalf("clientEP(\"ping\") unexpected error: %v", err)
	}
	if got != "acme:PING" {
		t.Errorf("clientEP(\"ping\") = %q, want %q", got, "acme:PING")
	}
	wantProto := wrapperspb.String("acme:PING")
	if diff := cmp.Diff(wantProto, gotProto, protocmp.Transform()); diff != "" {
		t.Errorf("protobuf response mismatch (-want +got):\n%s", diff)
	}
	if gotMethod != "/testpb.EchoService/Echo" {
		t.Errorf("MethodFromContext() = %q, want %q", gotMethod, "/testpb.EchoService/Echo")
	}
	if respHeader != "go-kit-grpc" {
		t.Errorf("response header x-served-by = %q, want %q", respHeader, "go-kit-grpc")
	}

	_, err = clientEP(t.Context(), "fail")
	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("status.Code(clientEP(\"fail\")) = %v, want %v", status.Code(err), codes.InvalidArgument)
	}
}
