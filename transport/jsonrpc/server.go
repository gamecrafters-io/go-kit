package jsonrpc

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/gamecrafters-io/go-kit/endpoint"
	"github.com/gamecrafters-io/go-kit/transport"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

type methodKey struct{}

type rawHandler func(ctx context.Context, params jsontext.Value) (jsontext.Value, error)

// Server dispatches JSON-RPC 2.0 single and batch requests to typed Endpoints.
type Server struct {
	methods      map[string]rawHandler
	jsonOpts     json.Options
	before       []kithttp.RequestFunc
	after        []kithttp.ServerResponseFunc
	finalizer    []kithttp.ServerFinalizerFunc
	errorHandler transport.ErrorHandler
}

// ServerOption configures optional behavior on a JSON-RPC Server.
type ServerOption func(*Server)

// NewServer constructs an empty JSON-RPC 2.0 Server ready for method registration.
func NewServer(opts ...ServerOption) *Server {
	s := &Server{
		methods:      make(map[string]rawHandler),
		errorHandler: transport.NewSlogErrorHandler(nil),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ServerJSONOptions sets encoding/json/v2 options used for params and results.
func ServerJSONOptions(opts ...json.Options) ServerOption {
	joined := json.JoinOptions(opts...)
	return func(s *Server) { s.jsonOpts = joined }
}

// ServerBefore appends HTTP RequestFuncs run before parsing the JSON-RPC payload.
func ServerBefore(before ...kithttp.RequestFunc) ServerOption {
	return func(s *Server) { s.before = append(s.before, before...) }
}

// ServerAfter appends ServerResponseFuncs run before writing the HTTP response.
func ServerAfter(after ...kithttp.ServerResponseFunc) ServerOption {
	return func(s *Server) { s.after = append(s.after, after...) }
}

// ServerErrorHandler sets the diagnostic ErrorHandler for JSON-RPC errors.
func ServerErrorHandler(eh transport.ErrorHandler) ServerOption {
	return func(s *Server) { s.errorHandler = eh }
}

// ServerFinalizer appends callbacks invoked after each HTTP request completes.
func ServerFinalizer(f ...kithttp.ServerFinalizerFunc) ServerOption {
	return func(s *Server) { s.finalizer = append(s.finalizer, f...) }
}

// Register binds method to a typed Endpoint without exposing any in user code.
func (s *Server) Register[Req, Resp any](method string, ep endpoint.Endpoint[Req, Resp]) {
	s.methods[method] = func(ctx context.Context, params jsontext.Value) (jsontext.Value, error) {
		var req Req
		if len(params) > 0 && string(params) != "null" {
			if err := json.Unmarshal(params, &req, s.jsonOpts); err != nil {
				return nil, NewError(InvalidParamsCode, err.Error())
			}
		}
		resp, err := ep(ctx, req)
		if err != nil {
			return nil, err
		}
		out, err := json.Marshal(resp, s.jsonOpts)
		if err != nil {
			return nil, NewError(InternalErrorCode, err.Error())
		}
		return jsontext.Value(out), nil
	}
}

// MethodFromContext returns the JSON-RPC method name currently being served.
func MethodFromContext(ctx context.Context) (string, bool) {
	m, ok := ctx.Value(methodKey{}).(string)
	return m, ok && m != ""
}

// ServeHTTP implements http.Handler for single and batch JSON-RPC 2.0 requests.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var runErr error

	if len(s.finalizer) > 0 {
		fw := &finalizerWriter{ResponseWriter: w, code: http.StatusOK}
		defer func() {
			info := kithttp.FinalizerInfo{
				StatusCode:   fw.code,
				BytesWritten: fw.written,
				Header:       fw.Header(),
				Err:          runErr,
			}
			for _, f := range s.finalizer {
				f(ctx, info, r)
			}
		}()
		w = fw
	}

	if r.Method != http.MethodPost {
		runErr = errors.New("method not allowed")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusMethodNotAllowed)
		// Status 405 is already committed; a socket write failure cannot be recovered.
		_, _ = io.WriteString(w, "method not allowed\n")
		return
	}

	for _, f := range s.before {
		ctx = f(ctx, r)
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.errorHandler.Handle(ctx, err)
		s.writeJSON(ctx, w, Response{
			JSONRPC: Version,
			Error:   NewError(ParseErrorCode, err.Error()),
			ID:      jsontext.Value("null"),
		})
		return
	}

	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		rpcErr := NewError(ParseErrorCode, "empty request body")
		s.errorHandler.Handle(ctx, rpcErr)
		s.writeJSON(ctx, w, Response{JSONRPC: Version, Error: rpcErr, ID: jsontext.Value("null")})
		return
	}

	if trimmed[0] == '[' {
		var batch []jsontext.Value
		if err := json.Unmarshal(trimmed, &batch); err != nil {
			rpcErr := NewError(ParseErrorCode, err.Error())
			s.errorHandler.Handle(ctx, rpcErr)
			s.writeJSON(ctx, w, Response{JSONRPC: Version, Error: rpcErr, ID: jsontext.Value("null")})
			return
		}
		if len(batch) == 0 {
			rpcErr := NewError(InvalidRequestCode, "empty batch")
			s.errorHandler.Handle(ctx, rpcErr)
			s.writeJSON(ctx, w, Response{JSONRPC: Version, Error: rpcErr, ID: jsontext.Value("null")})
			return
		}
		var responses []Response
		for _, elem := range batch {
			if resp, hasReply := s.handleSingle(ctx, elem); hasReply {
				responses = append(responses, resp)
			}
		}
		if len(responses) == 0 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		s.writeJSON(ctx, w, responses)
		return
	}

	resp, hasReply := s.handleSingle(ctx, jsontext.Value(trimmed))
	if !hasReply {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.writeJSON(ctx, w, resp)
}

func (s *Server) handleSingle(ctx context.Context, raw jsontext.Value) (Response, bool) {
	var req Request
	if err := json.Unmarshal(raw, &req); err != nil {
		s.errorHandler.Handle(ctx, err)
		return Response{
			JSONRPC: Version,
			Error:   NewError(InvalidRequestCode, err.Error()),
			ID:      jsontext.Value("null"),
		}, true
	}

	isNotification := len(req.ID) == 0
	replyID := req.ID
	if isNotification {
		replyID = jsontext.Value("null")
	}

	if req.JSONRPC != Version || req.Method == "" {
		rpcErr := NewError(InvalidRequestCode, "invalid jsonrpc version or empty method")
		s.errorHandler.Handle(ctx, rpcErr)
		return Response{JSONRPC: Version, Error: rpcErr, ID: replyID}, true
	}

	handler, ok := s.methods[req.Method]
	if !ok {
		rpcErr := NewError(MethodNotFoundCode, fmt.Sprintf("method %q not found", req.Method))
		s.errorHandler.Handle(ctx, rpcErr)
		if isNotification {
			return Response{}, false
		}
		return Response{JSONRPC: Version, Error: rpcErr, ID: replyID}, true
	}

	callCtx := context.WithValue(ctx, methodKey{}, req.Method)
	result, err := handler(callCtx, req.Params)
	if err != nil {
		s.errorHandler.Handle(callCtx, err)
		if isNotification {
			return Response{}, false
		}
		return Response{
			JSONRPC: Version,
			Error:   toRPCError(err),
			ID:      replyID,
		}, true
	}

	if isNotification {
		return Response{}, false
	}
	return Response{
		JSONRPC: Version,
		Result:  result,
		ID:      replyID,
	}, true
}

func (s *Server) writeJSON(ctx context.Context, w http.ResponseWriter, payload any) {
	for _, f := range s.after {
		ctx = f(ctx, w)
	}
	w.Header().Set("Content-Type", ContentType)
	w.WriteHeader(http.StatusOK)
	// Headers and status are already written; a subsequent write failure cannot be surfaced over HTTP.
	_ = json.MarshalWrite(w, payload, s.jsonOpts)
}

func toRPCError(err error) *Error {
	if rpcErr, ok := errors.AsType[*Error](err); ok {
		return rpcErr
	}
	code := InternalErrorCode
	if ec, ok := errors.AsType[ErrorCoder](err); ok {
		code = ec.ErrorCode()
	}
	return NewError(code, err.Error())
}

type finalizerWriter struct {
	http.ResponseWriter
	code        int
	written     int64
	wroteHeader bool
}

func (w *finalizerWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.code = code
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *finalizerWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	n, err := w.ResponseWriter.Write(p)
	w.written += int64(n)
	return n, err
}

func (w *finalizerWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
