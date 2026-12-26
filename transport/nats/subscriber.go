// Package nats binds typed Endpoints to NATS subscribers and publishers.
package nats

import (
	"context"
	"encoding/json/v2"
	"strconv"
	"time"

	stdnats "github.com/nats-io/nats.go"

	"github.com/gamecrafters-io/go-kit/endpoint"
	"github.com/gamecrafters-io/go-kit/transport"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

const deadlineHeader = "X-Deadline-Unix-Nano"

// HeaderCarrier adapts nats.Header to text-map propagation carrier interfaces
// such as OpenTelemetry's propagation.TextMapCarrier.
type HeaderCarrier stdnats.Header

// Get returns the first header value associated with key.
func (hc HeaderCarrier) Get(key string) string {
	return stdnats.Header(hc).Get(key)
}

// Set sets key to value in the NATS header map.
func (hc HeaderCarrier) Set(key, value string) {
	stdnats.Header(hc).Set(key, value)
}

// Keys returns all header names in the NATS header map.
func (hc HeaderCarrier) Keys() []string {
	keys := make([]string, 0, len(hc))
	for k := range hc {
		keys = append(keys, k)
	}
	return keys
}

// DecodeRequestFunc extracts a domain request from an incoming NATS message.
type DecodeRequestFunc[Req any] func(context.Context, *stdnats.Msg) (Req, error)

// EncodeResponseFunc publishes an encoded domain response to reply over nc.
type EncodeResponseFunc[Resp any] func(ctx context.Context, reply string, nc *stdnats.Conn, resp Resp) error

// RequestFunc inspects or mutates a NATS message and returns an enriched context.
type RequestFunc func(context.Context, *stdnats.Msg) context.Context

// SubscriberResponseFunc runs after the endpoint succeeds and before publishing the reply.
type SubscriberResponseFunc func(context.Context, *stdnats.Conn) context.Context

// ErrorEncoder writes a processing error to reply over nc.
type ErrorEncoder func(ctx context.Context, err error, reply string, nc *stdnats.Conn)

// SubscriberFinalizerFunc runs when message handling finishes.
type SubscriberFinalizerFunc func(ctx context.Context, msg *stdnats.Msg, err error)

// DecodeJSON returns a DecodeRequestFunc that unmarshals msg.Data via encoding/json/v2.
func DecodeJSON[Req any](opts ...json.Options) DecodeRequestFunc[Req] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, msg *stdnats.Msg) (Req, error) {
		var req Req
		if err := json.Unmarshal(msg.Data, &req, joined); err != nil {
			return req, err
		}
		return req, nil
	}
}

// EncodeJSON returns an EncodeResponseFunc that marshals Resp as JSON and
// publishes it to reply.
func EncodeJSON[Resp any](opts ...json.Options) EncodeResponseFunc[Resp] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, reply string, nc *stdnats.Conn, resp Resp) error {
		b, err := json.Marshal(resp, joined)
		if err != nil {
			return err
		}
		return nc.Publish(reply, b)
	}
}

// DefaultErrorEncoder publishes a Google JSON Style Guide ErrorBody envelope to reply.
func DefaultErrorEncoder(_ context.Context, err error, reply string, nc *stdnats.Conn) {
	env := kithttp.Envelope[struct{}]{
		Error: &kithttp.ErrorBody{
			Code:    500,
			Message: err.Error(),
		},
	}
	b, marshalErr := json.Marshal(env)
	if marshalErr != nil {
		return
	}
	// Best-effort error reply publication on NATS subject.
	_ = nc.Publish(reply, b)
}

// Subscriber wraps a typed Endpoint to serve NATS messages.
type Subscriber[Req, Resp any] struct {
	e            endpoint.Endpoint[Req, Resp]
	dec          DecodeRequestFunc[Req]
	enc          EncodeResponseFunc[Resp]
	before       []RequestFunc
	after        []SubscriberResponseFunc
	errorEncoder ErrorEncoder
	finalizer    []SubscriberFinalizerFunc
	errorHandler transport.ErrorHandler
}

// SubscriberOption configures optional behavior on a Subscriber.
type SubscriberOption[Req, Resp any] func(*Subscriber[Req, Resp])

// NewSubscriber constructs a typed NATS Subscriber around e.
func NewSubscriber[Req, Resp any](e endpoint.Endpoint[Req, Resp], dec DecodeRequestFunc[Req], enc EncodeResponseFunc[Resp], opts ...SubscriberOption[Req, Resp]) *Subscriber[Req, Resp] {
	s := &Subscriber[Req, Resp]{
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

// SubscriberBefore appends RequestFuncs executed before decoding an incoming message.
func SubscriberBefore[Req, Resp any](before ...RequestFunc) SubscriberOption[Req, Resp] {
	return func(s *Subscriber[Req, Resp]) { s.before = append(s.before, before...) }
}

// SubscriberAfter appends SubscriberResponseFuncs executed after the endpoint succeeds.
func SubscriberAfter[Req, Resp any](after ...SubscriberResponseFunc) SubscriberOption[Req, Resp] {
	return func(s *Subscriber[Req, Resp]) { s.after = append(s.after, after...) }
}

// SubscriberErrorEncoder overrides the ErrorEncoder used for reply errors.
func SubscriberErrorEncoder[Req, Resp any](ee ErrorEncoder) SubscriberOption[Req, Resp] {
	return func(s *Subscriber[Req, Resp]) { s.errorEncoder = ee }
}

// SubscriberErrorHandler sets the diagnostic ErrorHandler for subscriber failures.
func SubscriberErrorHandler[Req, Resp any](eh transport.ErrorHandler) SubscriberOption[Req, Resp] {
	return func(s *Subscriber[Req, Resp]) { s.errorHandler = eh }
}

// SubscriberFinalizer appends callbacks invoked when message handling completes.
func SubscriberFinalizer[Req, Resp any](f ...SubscriberFinalizerFunc) SubscriberOption[Req, Resp] {
	return func(s *Subscriber[Req, Resp]) { s.finalizer = append(s.finalizer, f...) }
}

// Handler returns a nats.MsgHandler deriving per-message contexts from baseCtx
// and any deadline header attached to incoming messages.
func (s *Subscriber[Req, Resp]) Handler(baseCtx context.Context, nc *stdnats.Conn) stdnats.MsgHandler {
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	return func(msg *stdnats.Msg) {
		ctx, cancel := extractNATSDeadline(baseCtx, msg.Header)
		defer cancel()

		var runErr error
		if len(s.finalizer) > 0 {
			defer func() {
				for _, f := range s.finalizer {
					f(ctx, msg, runErr)
				}
			}()
		}

		for _, f := range s.before {
			ctx = f(ctx, msg)
		}

		req, err := s.dec(ctx, msg)
		if err != nil {
			runErr = err
			s.errorHandler.Handle(ctx, err)
			if msg.Reply != "" {
				s.errorEncoder(ctx, err, msg.Reply, nc)
			}
			return
		}

		resp, err := s.e(ctx, req)
		if err != nil {
			runErr = err
			s.errorHandler.Handle(ctx, err)
			if msg.Reply != "" {
				s.errorEncoder(ctx, err, msg.Reply, nc)
			}
			return
		}

		for _, f := range s.after {
			ctx = f(ctx, nc)
		}

		if msg.Reply == "" {
			return
		}
		if err := s.enc(ctx, msg.Reply, nc, resp); err != nil {
			runErr = err
			s.errorHandler.Handle(ctx, err)
			s.errorEncoder(ctx, err, msg.Reply, nc)
		}
	}
}

func extractNATSDeadline(ctx context.Context, hdr stdnats.Header) (context.Context, context.CancelFunc) {
	if raw := hdr.Get(deadlineHeader); raw != "" {
		if nanos, err := strconv.ParseInt(raw, 10, 64); err == nil && nanos > 0 {
			return context.WithDeadline(ctx, time.Unix(0, nanos))
		}
	}
	return context.WithCancel(ctx)
}
