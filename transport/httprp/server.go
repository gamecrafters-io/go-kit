// Package httprp wraps net/http/httputil reverse proxies with pre-request hooks.
package httprp

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gamecrafters-io/go-kit/transport"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

// Server proxies incoming HTTP requests to a target base URL.
type Server struct {
	proxy        *httputil.ReverseProxy
	before       []kithttp.RequestFunc
	errorEncoder kithttp.ErrorEncoder
	errorHandler transport.ErrorHandler
}

// ServerOption configures optional behavior on a reverse-proxy Server.
type ServerOption func(*Server)

// NewServer constructs a reverse-proxy Server forwarding requests to baseURL.
func NewServer(baseURL *url.URL, opts ...ServerOption) *Server {
	s := &Server{
		proxy:        httputil.NewSingleHostReverseProxy(baseURL),
		errorEncoder: kithttp.DefaultErrorEncoder,
		errorHandler: transport.NewSlogErrorHandler(nil),
	}
	s.proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		s.errorHandler.Handle(r.Context(), err)
		s.errorEncoder(r.Context(), err, w)
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ServerBefore appends RequestFuncs executed before forwarding the request.
func ServerBefore(before ...kithttp.RequestFunc) ServerOption {
	return func(s *Server) { s.before = append(s.before, before...) }
}

// ServerErrorEncoder sets the ErrorEncoder used when upstream proxying fails.
func ServerErrorEncoder(ee kithttp.ErrorEncoder) ServerOption {
	return func(s *Server) { s.errorEncoder = ee }
}

// ServerErrorHandler sets the diagnostic ErrorHandler for proxy failures.
func ServerErrorHandler(eh transport.ErrorHandler) ServerOption {
	return func(s *Server) { s.errorHandler = eh }
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	for _, f := range s.before {
		ctx = f(ctx, r)
	}
	s.proxy.ServeHTTP(w, r.WithContext(ctx))
}
