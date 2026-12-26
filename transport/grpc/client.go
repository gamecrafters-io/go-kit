package grpc

import (
	"context"
	"fmt"

	stdgrpc "google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

// EncodeRequestFunc converts a domain request into a protobuf request pointer.
type EncodeRequestFunc[Req, ProtoReq any] func(context.Context, Req) (*ProtoReq, error)

// DecodeResponseFunc converts a protobuf response pointer into a domain response.
type DecodeResponseFunc[ProtoResp, Resp any] func(context.Context, *ProtoResp) (Resp, error)

// ClientRequestFunc populates outgoing gRPC metadata before invoking the RPC.
type ClientRequestFunc func(context.Context, *metadata.MD) context.Context

// ClientResponseFunc inspects incoming gRPC header and trailer metadata before decoding.
type ClientResponseFunc func(ctx context.Context, header metadata.MD, trailer metadata.MD) context.Context

// ClientFinalizerFunc executes at the end of every client gRPC call.
type ClientFinalizerFunc func(ctx context.Context, err error)

// Client invokes a single remote gRPC unary method as a typed Endpoint without
// runtime reflection.
type Client[Req, Resp, ProtoReq, ProtoResp any] struct {
	fullMethod string
	invoke     func(ctx context.Context, req *ProtoReq, opts ...stdgrpc.CallOption) (*ProtoResp, error)
	enc        EncodeRequestFunc[Req, ProtoReq]
	dec        DecodeResponseFunc[ProtoResp, Resp]
	before     []ClientRequestFunc
	after      []ClientResponseFunc
	finalizer  []ClientFinalizerFunc
}

// ClientOption configures optional behavior on a Client.
type ClientOption[Req, Resp, ProtoReq, ProtoResp any] func(*Client[Req, Resp, ProtoReq, ProtoResp])

// NewClient constructs a typed gRPC Client for serviceName and method over cc.
func NewClient[Req, Resp, ProtoReq, ProtoResp any, ProtoReqPtr PtrMessage[ProtoReq], ProtoRespPtr PtrMessage[ProtoResp]](cc stdgrpc.ClientConnInterface, serviceName, method string, enc EncodeRequestFunc[Req, ProtoReq], dec DecodeResponseFunc[ProtoResp, Resp], opts ...ClientOption[Req, Resp, ProtoReq, ProtoResp]) *Client[Req, Resp, ProtoReq, ProtoResp] {
	fullMethod := fmt.Sprintf("/%s/%s", serviceName, method)
	invoker := func(ctx context.Context, req *ProtoReq, callOpts ...stdgrpc.CallOption) (*ProtoResp, error) {
		reply := new(ProtoResp)
		if err := cc.Invoke(ctx, fullMethod, ProtoReqPtr(req), ProtoRespPtr(reply), callOpts...); err != nil {
			return nil, err
		}
		return reply, nil
	}
	c := &Client[Req, Resp, ProtoReq, ProtoResp]{
		fullMethod: fullMethod,
		invoke:     invoker,
		enc:        enc,
		dec:        dec,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// ClientBefore appends ClientRequestFuncs applied before sending the gRPC call.
func ClientBefore[Req, Resp, ProtoReq, ProtoResp any](before ...ClientRequestFunc) ClientOption[Req, Resp, ProtoReq, ProtoResp] {
	return func(c *Client[Req, Resp, ProtoReq, ProtoResp]) { c.before = append(c.before, before...) }
}

// ClientAfter appends ClientResponseFuncs applied before decoding the gRPC reply.
func ClientAfter[Req, Resp, ProtoReq, ProtoResp any](after ...ClientResponseFunc) ClientOption[Req, Resp, ProtoReq, ProtoResp] {
	return func(c *Client[Req, Resp, ProtoReq, ProtoResp]) { c.after = append(c.after, after...) }
}

// ClientFinalizer appends callbacks executed when a client gRPC call finishes.
func ClientFinalizer[Req, Resp, ProtoReq, ProtoResp any](f ...ClientFinalizerFunc) ClientOption[Req, Resp, ProtoReq, ProtoResp] {
	return func(c *Client[Req, Resp, ProtoReq, ProtoResp]) { c.finalizer = append(c.finalizer, f...) }
}

// Endpoint returns a typed endpoint.Endpoint that invokes the remote gRPC method.
func (c *Client[Req, Resp, ProtoReq, ProtoResp]) Endpoint() endpoint.Endpoint[Req, Resp] {
	return func(ctx context.Context, req Req) (Resp, error) {
		var zero Resp
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()

		var runErr error
		if len(c.finalizer) > 0 {
			defer func() {
				for _, f := range c.finalizer {
					f(ctx, runErr)
				}
			}()
		}

		ctx = context.WithValue(ctx, methodKey{}, c.fullMethod)

		protoReq, err := c.enc(ctx, req)
		if err != nil {
			runErr = err
			return zero, err
		}

		md := &metadata.MD{}
		for _, f := range c.before {
			ctx = f(ctx, md)
		}
		if len(*md) > 0 {
			ctx = metadata.NewOutgoingContext(ctx, *md)
		}

		var header, trailer metadata.MD
		protoResp, err := c.invoke(ctx, protoReq, stdgrpc.Header(&header), stdgrpc.Trailer(&trailer))
		if err != nil {
			runErr = err
			return zero, err
		}

		for _, f := range c.after {
			ctx = f(ctx, header, trailer)
		}

		out, err := c.dec(ctx, protoResp)
		if err != nil {
			runErr = err
			return zero, err
		}
		return out, nil
	}
}
