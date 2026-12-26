package http

import (
	"context"
	"net/http"

	"github.com/gamecrafters-io/go-kit/endpoint"
	"github.com/gamecrafters-io/go-kit/transport"
)

type (
	authorizationKey struct{}
	requestIDKey     struct{}
	requestMethodKey struct{}
	requestURIKey    struct{}
)

// DecodeRequestFunc extracts a domain request from an incoming HTTP request.
type DecodeRequestFunc[Req any] func(context.Context, *http.Request) (Req, error)

// EncodeResponseFunc writes a domain response to an HTTP response writer.
type EncodeResponseFunc[Resp any] func(context.Context, http.ResponseWriter, Resp) error

// RequestFunc inspects or mutates an HTTP request and returns an enriched context.
type RequestFunc func(context.Context, *http.Request) context.Context

// ServerResponseFunc inspects or mutates an HTTP response writer after the
// endpoint succeeds and before the response body is encoded.
type ServerResponseFunc func(context.Context, http.ResponseWriter) context.Context

// ErrorEncoder writes a processing error to the HTTP response writer.
type ErrorEncoder func(context.Context, error, http.ResponseWriter)

// FinalizerInfo holds response metadata captured for ServerFinalizerFunc hooks.
type FinalizerInfo struct {
	StatusCode   int
	BytesWritten int64
	Header       http.Header
	Err          error
}

// ServerFinalizerFunc executes at the end of ServeHTTP after the response completes.
type ServerFinalizerFunc func(ctx context.Context, info FinalizerInfo, r *http.Request)

// Server wraps a typed Endpoint and implements http.Handler.
type Server[Req, Resp any] struct {
	e            endpoint.Endpoint[Req, Resp]
	dec          DecodeRequestFunc[Req]
	enc          EncodeResponseFunc[Resp]
	before       []RequestFunc
	after        []ServerResponseFunc
	errorEncoder ErrorEncoder
	finalizer    []ServerFinalizerFunc
	errorHandler transport.ErrorHandler
}

// ServerOption configures optional behavior on a Server.
type ServerOption[Req, Resp any] func(*Server[Req, Resp])

// NewServer constructs a Server that implements http.Handler around e.
func NewServer[Req, Resp any](e endpoint.Endpoint[Req, Resp], dec DecodeRequestFunc[Req], enc EncodeResponseFunc[Resp], opts ...ServerOption[Req, Resp]) *Server[Req, Resp] {
	s := &Server[Req, Resp]{
		e:            e,
		dec:          dec,
		enc:          enc,
		errorEncoder: DefaultErrorEncoder,
		errorHandler: transport.NewSlogErrorHandler(nil),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ServerBefore appends RequestFuncs executed before decoding the HTTP request.
func ServerBefore[Req, Resp any](before ...RequestFunc) ServerOption[Req, Resp] {
	return func(s *Server[Req, Resp]) { s.before = append(s.before, before...) }
}

// ServerAfter appends ServerResponseFuncs executed after the endpoint succeeds.
func ServerAfter[Req, Resp any](after ...ServerResponseFunc) ServerOption[Req, Resp] {
	return func(s *Server[Req, Resp]) { s.after = append(s.after, after...) }
}

// ServerErrorEncoder sets the ErrorEncoder used to render errors to clients.
func ServerErrorEncoder[Req, Resp any](ee ErrorEncoder) ServerOption[Req, Resp] {
	return func(s *Server[Req, Resp]) { s.errorEncoder = ee }
}

// ServerErrorHandler sets the diagnostic ErrorHandler for transport failures.
func ServerErrorHandler[Req, Resp any](eh transport.ErrorHandler) ServerOption[Req, Resp] {
	return func(s *Server[Req, Resp]) { s.errorHandler = eh }
}

// ServerFinalizer appends callbacks invoked after every HTTP request finishes.
func ServerFinalizer[Req, Resp any](f ...ServerFinalizerFunc) ServerOption[Req, Resp] {
	return func(s *Server[Req, Resp]) { s.finalizer = append(s.finalizer, f...) }
}

// ServeHTTP implements http.Handler.
func (s *Server[Req, Resp]) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var runErr error

	if len(s.finalizer) > 0 {
		iw := newInterceptingWriter(w)
		defer func() {
			info := FinalizerInfo{
				StatusCode:   iw.code,
				BytesWritten: iw.written,
				Header:       iw.Header(),
				Err:          runErr,
			}
			for _, f := range s.finalizer {
				f(ctx, info, r)
			}
		}()
		w = iw
	}

	for _, f := range s.before {
		ctx = f(ctx, r)
	}

	req, err := s.dec(ctx, r)
	if err != nil {
		runErr = err
		s.errorHandler.Handle(ctx, err)
		s.errorEncoder(ctx, err, w)
		return
	}

	resp, err := s.e(ctx, req)
	if err != nil {
		runErr = err
		s.errorHandler.Handle(ctx, err)
		s.errorEncoder(ctx, err, w)
		return
	}

	for _, f := range s.after {
		ctx = f(ctx, w)
	}

	if err := s.enc(ctx, w, resp); err != nil {
		runErr = err
		s.errorHandler.Handle(ctx, err)
		s.errorEncoder(ctx, err, w)
	}
}

// PopulateRequestContext copies common HTTP request metadata (Authorization,
// X-Request-Id, Method, and RequestURI) into ctx.
func PopulateRequestContext(ctx context.Context, r *http.Request) context.Context {
	if auth := r.Header.Get("Authorization"); auth != "" {
		ctx = context.WithValue(ctx, authorizationKey{}, auth)
	}
	if reqID := r.Header.Get("X-Request-Id"); reqID != "" {
		ctx = context.WithValue(ctx, requestIDKey{}, reqID)
	}
	ctx = context.WithValue(ctx, requestMethodKey{}, r.Method)
	ctx = context.WithValue(ctx, requestURIKey{}, r.RequestURI)
	return ctx
}

// WithAuthorization returns a copy of ctx carrying the raw Authorization header.
func WithAuthorization(ctx context.Context, auth string) context.Context {
	return context.WithValue(ctx, authorizationKey{}, auth)
}

// AuthorizationFromContext extracts the Authorization header value from ctx.
func AuthorizationFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(authorizationKey{}).(string)
	return v, ok && v != ""
}

// WithRequestID returns a copy of ctx carrying the request correlation ID.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestIDFromContext extracts the request correlation ID from ctx.
func RequestIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(requestIDKey{}).(string)
	return v, ok && v != ""
}

// RequestMethodFromContext extracts the HTTP method populated by PopulateRequestContext.
func RequestMethodFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(requestMethodKey{}).(string)
	return v, ok && v != ""
}

// RequestURIFromContext extracts the HTTP request URI populated by PopulateRequestContext.
func RequestURIFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(requestURIKey{}).(string)
	return v, ok && v != ""
}
