// Package lambda binds typed Endpoints to byte-oriented serverless handlers
// compatible with AWS Lambda's lambda.Handler interface.
package lambda

import (
	"context"
	"encoding/json/v2"

	"github.com/gamecrafters-io/go-kit/endpoint"
	"github.com/gamecrafters-io/go-kit/transport"
)

// DecodeRequestFunc deserializes a raw payload byte slice into a domain request.
type DecodeRequestFunc[Req any] func(context.Context, []byte) (Req, error)

// EncodeResponseFunc serializes a domain response into a raw payload byte slice.
type EncodeResponseFunc[Resp any] func(context.Context, Resp) ([]byte, error)

// BeforeFunc inspects the incoming payload and returns an enriched context.
type BeforeFunc func(ctx context.Context, payload []byte) context.Context

// AfterFunc inspects the domain response and returns an enriched context before encoding.
type AfterFunc[Resp any] func(ctx context.Context, resp Resp) context.Context

// ErrorEncoder transforms an error into a serialized payload and/or terminal error.
type ErrorEncoder func(ctx context.Context, err error) ([]byte, error)

// FinalizerFunc executes at the end of every Invoke call.
type FinalizerFunc func(ctx context.Context, resp []byte, err error)

// DefaultErrorEncoder returns nil bytes and the unmodified error.
func DefaultErrorEncoder(_ context.Context, err error) ([]byte, error) {
	return nil, err
}

// DecodeJSON returns a DecodeRequestFunc backed by encoding/json/v2.
func DecodeJSON[Req any](opts ...json.Options) DecodeRequestFunc[Req] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, payload []byte) (Req, error) {
		var req Req
		if err := json.Unmarshal(payload, &req, joined); err != nil {
			return req, err
		}
		return req, nil
	}
}

// EncodeJSON returns an EncodeResponseFunc backed by encoding/json/v2.
func EncodeJSON[Resp any](opts ...json.Options) EncodeResponseFunc[Resp] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, resp Resp) ([]byte, error) {
		return json.Marshal(resp, joined)
	}
}

// Handler wraps a typed Endpoint and implements Invoke(ctx, payload).
type Handler[Req, Resp any] struct {
	e            endpoint.Endpoint[Req, Resp]
	dec          DecodeRequestFunc[Req]
	enc          EncodeResponseFunc[Resp]
	before       []BeforeFunc
	after        []AfterFunc[Resp]
	errorEncoder ErrorEncoder
	finalizer    []FinalizerFunc
	errorHandler transport.ErrorHandler
}

// Option configures optional behavior on a Handler.
type Option[Req, Resp any] func(*Handler[Req, Resp])

// NewHandler constructs a serverless Handler wrapping e.
func NewHandler[Req, Resp any](e endpoint.Endpoint[Req, Resp], dec DecodeRequestFunc[Req], enc EncodeResponseFunc[Resp], opts ...Option[Req, Resp]) *Handler[Req, Resp] {
	h := &Handler[Req, Resp]{
		e:            e,
		dec:          dec,
		enc:          enc,
		errorEncoder: DefaultErrorEncoder,
		errorHandler: transport.NewSlogErrorHandler(nil),
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// HandlerBefore appends BeforeFuncs executed prior to decoding payload.
func HandlerBefore[Req, Resp any](before ...BeforeFunc) Option[Req, Resp] {
	return func(h *Handler[Req, Resp]) { h.before = append(h.before, before...) }
}

// HandlerAfter appends AfterFuncs executed after the endpoint succeeds.
func HandlerAfter[Req, Resp any](after ...AfterFunc[Resp]) Option[Req, Resp] {
	return func(h *Handler[Req, Resp]) { h.after = append(h.after, after...) }
}

// HandlerErrorEncoder sets the ErrorEncoder used when Invoke encounters an error.
func HandlerErrorEncoder[Req, Resp any](ee ErrorEncoder) Option[Req, Resp] {
	return func(h *Handler[Req, Resp]) { h.errorEncoder = ee }
}

// HandlerErrorHandler sets the diagnostic ErrorHandler for invocation errors.
func HandlerErrorHandler[Req, Resp any](eh transport.ErrorHandler) Option[Req, Resp] {
	return func(h *Handler[Req, Resp]) { h.errorHandler = eh }
}

// HandlerFinalizer appends callbacks invoked after Invoke completes.
func HandlerFinalizer[Req, Resp any](f ...FinalizerFunc) Option[Req, Resp] {
	return func(h *Handler[Req, Resp]) { h.finalizer = append(h.finalizer, f...) }
}

// Invoke processes payload through the wrapped Endpoint and returns the
// encoded response bytes.
func (h *Handler[Req, Resp]) Invoke(ctx context.Context, payload []byte) ([]byte, error) {
	var (
		out    []byte
		runErr error
	)
	if len(h.finalizer) > 0 {
		defer func() {
			for _, f := range h.finalizer {
				f(ctx, out, runErr)
			}
		}()
	}

	for _, f := range h.before {
		ctx = f(ctx, payload)
	}

	req, err := h.dec(ctx, payload)
	if err != nil {
		runErr = err
		h.errorHandler.Handle(ctx, err)
		out, runErr = h.errorEncoder(ctx, err)
		return out, runErr
	}

	resp, err := h.e(ctx, req)
	if err != nil {
		runErr = err
		h.errorHandler.Handle(ctx, err)
		out, runErr = h.errorEncoder(ctx, err)
		return out, runErr
	}

	for _, f := range h.after {
		ctx = f(ctx, resp)
	}

	out, err = h.enc(ctx, resp)
	if err != nil {
		runErr = err
		h.errorHandler.Handle(ctx, err)
		out, runErr = h.errorEncoder(ctx, err)
		return out, runErr
	}
	return out, nil
}
