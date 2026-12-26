package grpc

import (
	"context"
	"strings"

	stdgrpc "google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

type methodKey struct{}

// PtrMessage constrains a type parameter to be a pointer to M implementing
// proto.Message.
type PtrMessage[M any] interface {
	*M
	proto.Message
}

// Interceptor is a grpc.UnaryServerInterceptor that records info.FullMethod in
// ctx so downstream middlewares can retrieve it via MethodFromContext.
func Interceptor(ctx context.Context, req any, info *stdgrpc.UnaryServerInfo, handler stdgrpc.UnaryHandler) (any, error) {
	ctx = context.WithValue(ctx, methodKey{}, info.FullMethod)
	return handler(ctx, req)
}

// MethodFromContext extracts the gRPC full method name (such as
// "/pkg.Service/Method") from ctx.
func MethodFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(methodKey{}).(string)
	return v, ok && v != ""
}

// MetadataCarrier adapts metadata.MD to text-map propagation carrier interfaces
// such as OpenTelemetry's propagation.TextMapCarrier.
type MetadataCarrier metadata.MD

// Get returns the first value associated with key (case-insensitive).
func (mc MetadataCarrier) Get(key string) string {
	vals := metadata.MD(mc).Get(key)
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}

// Set stores value under key in lowercase as required by HTTP/2 metadata.
func (mc MetadataCarrier) Set(key, value string) {
	metadata.MD(mc).Set(strings.ToLower(key), value)
}

// Keys returns all metadata keys present in the carrier.
func (mc MetadataCarrier) Keys() []string {
	keys := make([]string, 0, len(mc))
	for k := range mc {
		keys = append(keys, k)
	}
	return keys
}
