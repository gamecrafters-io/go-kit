package grpc

import (
	"context"

	stdgrpc "google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/gamecrafters-io/go-kit/endpoint"
	"github.com/gamecrafters-io/go-kit/transport"
)

// Handler is implemented by Server and invoked from generated gRPC service bindings.
type Handler[ProtoReq, ProtoResp any] interface {
	ServeGRPC(ctx context.Context, req *ProtoReq) (context.Context, *ProtoResp, error)
}

// DecodeRequestFunc converts a protobuf request pointer into a domain request.
type DecodeRequestFunc[ProtoReq, Req any] func(context.Context, *ProtoReq) (Req, error)

// EncodeResponseFunc converts a domain response into a protobuf response pointer.
type EncodeResponseFunc[Resp, ProtoResp any] func(context.Context, Resp) (*ProtoResp, error)

// ServerRequestFunc extracts incoming gRPC metadata into ctx before decoding.
type ServerRequestFunc func(context.Context, metadata.MD) context.Context

// ServerResponseFunc mutates outgoing gRPC header or trailer metadata after the
// endpoint succeeds.
type ServerResponseFunc func(ctx context.Context, header *metadata.MD, trailer *metadata.MD) context.Context

// ServerFinalizerFunc executes at the end of every ServeGRPC invocation.
type ServerFinalizerFunc func(ctx context.Context, err error)

// Server wraps a typed Endpoint and implements Handler[ProtoReq, ProtoResp].
type Server[Req, Resp, ProtoReq, ProtoResp any] struct {
	e            endpoint.Endpoint[Req, Resp]
	dec          DecodeRequestFunc[ProtoReq, Req]
	enc          EncodeResponseFunc[Resp, ProtoResp]
	before       []ServerRequestFunc
	after        []ServerResponseFunc
	finalizer    []ServerFinalizerFunc
	errorHandler transport.ErrorHandler
}

// ServerOption configures optional behavior on a Server.
type ServerOption[Req, Resp, ProtoReq, ProtoResp any] func(*Server[Req, Resp, ProtoReq, ProtoResp])

// NewServer constructs a typed gRPC Server around e with compile-time
// proto.Message verification.
func NewServer[Req, Resp, ProtoReq, ProtoResp any, ProtoReqPtr PtrMessage[ProtoReq], ProtoRespPtr PtrMessage[ProtoResp]](e endpoint.Endpoint[Req, Resp], dec DecodeRequestFunc[ProtoReq, Req], enc EncodeResponseFunc[Resp, ProtoResp], opts ...ServerOption[Req, Resp, ProtoReq, ProtoResp]) *Server[Req, Resp, ProtoReq, ProtoResp] {
	s := &Server[Req, Resp, ProtoReq, ProtoResp]{
		e:            e,
		dec:          dec,
		enc:          enc,
		errorHandler: transport.NewSlogErrorHandler(nil),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ServerBefore appends ServerRequestFuncs executed before decoding.
func ServerBefore[Req, Resp, ProtoReq, ProtoResp any](before ...ServerRequestFunc) ServerOption[Req, Resp, ProtoReq, ProtoResp] {
	return func(s *Server[Req, Resp, ProtoReq, ProtoResp]) { s.before = append(s.before, before...) }
}

// ServerAfter appends ServerResponseFuncs executed after the endpoint succeeds.
func ServerAfter[Req, Resp, ProtoReq, ProtoResp any](after ...ServerResponseFunc) ServerOption[Req, Resp, ProtoReq, ProtoResp] {
	return func(s *Server[Req, Resp, ProtoReq, ProtoResp]) { s.after = append(s.after, after...) }
}

// ServerErrorHandler sets the diagnostic ErrorHandler for server failures.
func ServerErrorHandler[Req, Resp, ProtoReq, ProtoResp any](eh transport.ErrorHandler) ServerOption[Req, Resp, ProtoReq, ProtoResp] {
	return func(s *Server[Req, Resp, ProtoReq, ProtoResp]) { s.errorHandler = eh }
}

// ServerFinalizer appends callbacks invoked when ServeGRPC finishes.
func ServerFinalizer[Req, Resp, ProtoReq, ProtoResp any](f ...ServerFinalizerFunc) ServerOption[Req, Resp, ProtoReq, ProtoResp] {
	return func(s *Server[Req, Resp, ProtoReq, ProtoResp]) { s.finalizer = append(s.finalizer, f...) }
}

// ServeGRPC processes a single unary gRPC request through the wrapped Endpoint.
func (s *Server[Req, Resp, ProtoReq, ProtoResp]) ServeGRPC(ctx context.Context, protoReq *ProtoReq) (context.Context, *ProtoResp, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		md = metadata.MD{}
	}

	var runErr error
	if len(s.finalizer) > 0 {
		defer func() {
			for _, f := range s.finalizer {
				f(ctx, runErr)
			}
		}()
	}

	for _, f := range s.before {
		ctx = f(ctx, md)
	}

	req, err := s.dec(ctx, protoReq)
	if err != nil {
		runErr = err
		s.errorHandler.Handle(ctx, err)
		return ctx, nil, err
	}

	resp, err := s.e(ctx, req)
	if err != nil {
		runErr = err
		s.errorHandler.Handle(ctx, err)
		return ctx, nil, err
	}

	var mdHeader, mdTrailer metadata.MD
	if len(s.after) > 0 {
		mdHeader = metadata.MD{}
		mdTrailer = metadata.MD{}
		for _, f := range s.after {
			ctx = f(ctx, &mdHeader, &mdTrailer)
		}
	}

	protoResp, err := s.enc(ctx, resp)
	if err != nil {
		runErr = err
		s.errorHandler.Handle(ctx, err)
		return ctx, nil, err
	}

	if len(mdHeader) > 0 {
		if err := stdgrpc.SendHeader(ctx, mdHeader); err != nil {
			runErr = err
			s.errorHandler.Handle(ctx, err)
			return ctx, nil, err
		}
	}
	if len(mdTrailer) > 0 {
		if err := stdgrpc.SetTrailer(ctx, mdTrailer); err != nil {
			runErr = err
			s.errorHandler.Handle(ctx, err)
			return ctx, nil, err
		}
	}

	return ctx, protoResp, nil
}
