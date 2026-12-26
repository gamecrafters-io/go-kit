// Package amqp binds typed Endpoints to AMQP 0-9-1 subscribers and publishers.
package amqp

import (
	"context"
	"encoding/json/v2"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/gamecrafters-io/go-kit/endpoint"
	"github.com/gamecrafters-io/go-kit/transport"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

const deadlineHeader = "x-deadline-unix-nano"

// Channel abstracts the *amqp.Channel operations required by Subscriber and Publisher.
type Channel interface {
	PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error
	ConsumeWithContext(ctx context.Context, queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error)
}

// DecodeRequestFunc extracts a domain request from an AMQP Delivery.
type DecodeRequestFunc[Req any] func(context.Context, *amqp.Delivery) (Req, error)

// EncodeResponseFunc populates an outgoing AMQP Publishing from a domain response.
type EncodeResponseFunc[Resp any] func(context.Context, *amqp.Publishing, Resp) error

// RequestFunc enriches ctx or mutates pub prior to decoding an incoming Delivery.
type RequestFunc func(ctx context.Context, pub *amqp.Publishing, deliv *amqp.Delivery) context.Context

// SubscriberResponseFunc runs after the endpoint succeeds and before encoding the reply.
type SubscriberResponseFunc func(ctx context.Context, deliv *amqp.Delivery, ch Channel, pub *amqp.Publishing) context.Context

// ResponsePublisher delivers an encoded reply Publishing back to the caller.
type ResponsePublisher func(ctx context.Context, deliv *amqp.Delivery, ch Channel, pub *amqp.Publishing) error

// ErrorEncoder handles processing errors on an incoming Delivery (such as Nack or error reply).
type ErrorEncoder func(ctx context.Context, err error, deliv *amqp.Delivery, ch Channel, pub *amqp.Publishing)

// DecodeJSON returns a DecodeRequestFunc that unmarshals Delivery.Body via encoding/json/v2.
func DecodeJSON[Req any](opts ...json.Options) DecodeRequestFunc[Req] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, deliv *amqp.Delivery) (Req, error) {
		var req Req
		if err := json.Unmarshal(deliv.Body, &req, joined); err != nil {
			return req, err
		}
		return req, nil
	}
}

// EncodeJSON returns an EncodeResponseFunc that marshals Resp as JSON into Publishing.Body.
func EncodeJSON[Resp any](opts ...json.Options) EncodeResponseFunc[Resp] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, pub *amqp.Publishing, resp Resp) error {
		b, err := json.Marshal(resp, joined)
		if err != nil {
			return err
		}
		pub.ContentType = "application/json"
		pub.Body = b
		return nil
	}
}

// DefaultResponsePublisher publishes pub to deliv.ReplyTo (if non-empty) with
// matching CorrelationId and acknowledges deliv.
func DefaultResponsePublisher(ctx context.Context, deliv *amqp.Delivery, ch Channel, pub *amqp.Publishing) error {
	if deliv.ReplyTo != "" {
		if pub.CorrelationId == "" {
			pub.CorrelationId = deliv.CorrelationId
		}
		if err := ch.PublishWithContext(ctx, "", deliv.ReplyTo, false, false, *pub); err != nil {
			return err
		}
	}
	return deliv.Ack(false)
}

// NopResponsePublisher acknowledges deliv without publishing a reply message.
func NopResponsePublisher(_ context.Context, deliv *amqp.Delivery, _ Channel, _ *amqp.Publishing) error {
	return deliv.Ack(false)
}

// SingleNackRequeueErrorEncoder negatively acknowledges deliv with requeue=true.
func SingleNackRequeueErrorEncoder(_ context.Context, _ error, deliv *amqp.Delivery, _ Channel, _ *amqp.Publishing) {
	// Best-effort negative acknowledgment on transport failure.
	_ = deliv.Nack(false, true)
}

// ReplyAndAckErrorEncoder publishes a Google JSON Style Guide ErrorBody to
// deliv.ReplyTo (if non-empty) and acknowledges deliv.
func ReplyAndAckErrorEncoder(ctx context.Context, err error, deliv *amqp.Delivery, ch Channel, pub *amqp.Publishing) {
	if deliv.ReplyTo != "" {
		if pub.CorrelationId == "" {
			pub.CorrelationId = deliv.CorrelationId
		}
		env := kithttp.Envelope[struct{}]{
			Error: &kithttp.ErrorBody{
				Code:    500,
				Message: err.Error(),
			},
		}
		if b, marshalErr := json.Marshal(env); marshalErr == nil {
			pub.ContentType = "application/json"
			pub.Body = b
			_ = ch.PublishWithContext(ctx, "", deliv.ReplyTo, false, false, *pub)
		}
	}
	_ = deliv.Ack(false)
}

// Subscriber wraps a typed Endpoint to handle AMQP Delivery messages.
type Subscriber[Req, Resp any] struct {
	e                 endpoint.Endpoint[Req, Resp]
	dec               DecodeRequestFunc[Req]
	enc               EncodeResponseFunc[Resp]
	before            []RequestFunc
	after             []SubscriberResponseFunc
	responsePublisher ResponsePublisher
	errorEncoder      ErrorEncoder
	errorHandler      transport.ErrorHandler
}

// SubscriberOption configures optional behavior on a Subscriber.
type SubscriberOption[Req, Resp any] func(*Subscriber[Req, Resp])

// NewSubscriber constructs a typed AMQP Subscriber around e.
func NewSubscriber[Req, Resp any](e endpoint.Endpoint[Req, Resp], dec DecodeRequestFunc[Req], enc EncodeResponseFunc[Resp], opts ...SubscriberOption[Req, Resp]) *Subscriber[Req, Resp] {
	s := &Subscriber[Req, Resp]{
		e:                 e,
		dec:               dec,
		enc:               enc,
		responsePublisher: DefaultResponsePublisher,
		errorEncoder:      ReplyAndAckErrorEncoder,
		errorHandler:      transport.NewSlogErrorHandler(nil),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// SubscriberBefore appends RequestFuncs executed before decoding a Delivery.
func SubscriberBefore[Req, Resp any](before ...RequestFunc) SubscriberOption[Req, Resp] {
	return func(s *Subscriber[Req, Resp]) { s.before = append(s.before, before...) }
}

// SubscriberAfter appends SubscriberResponseFuncs executed after the endpoint succeeds.
func SubscriberAfter[Req, Resp any](after ...SubscriberResponseFunc) SubscriberOption[Req, Resp] {
	return func(s *Subscriber[Req, Resp]) { s.after = append(s.after, after...) }
}

// SubscriberResponsePublisher overrides the ResponsePublisher used for replies.
func SubscriberResponsePublisher[Req, Resp any](rp ResponsePublisher) SubscriberOption[Req, Resp] {
	return func(s *Subscriber[Req, Resp]) { s.responsePublisher = rp }
}

// SubscriberErrorEncoder overrides the ErrorEncoder used when processing fails.
func SubscriberErrorEncoder[Req, Resp any](ee ErrorEncoder) SubscriberOption[Req, Resp] {
	return func(s *Subscriber[Req, Resp]) { s.errorEncoder = ee }
}

// SubscriberErrorHandler sets the diagnostic ErrorHandler for subscriber failures.
func SubscriberErrorHandler[Req, Resp any](eh transport.ErrorHandler) SubscriberOption[Req, Resp] {
	return func(s *Subscriber[Req, Resp]) { s.errorHandler = eh }
}

// ServeDelivery processes a single AMQP Delivery using ctx as its parent context.
func (s *Subscriber[Req, Resp]) ServeDelivery(ctx context.Context, ch Channel, deliv *amqp.Delivery) {
	msgCtx, cancel := extractDeadlineContext(ctx, deliv.Headers)
	defer cancel()

	var pub amqp.Publishing
	for _, f := range s.before {
		msgCtx = f(msgCtx, &pub, deliv)
	}

	req, err := s.dec(msgCtx, deliv)
	if err != nil {
		s.errorHandler.Handle(msgCtx, err)
		s.errorEncoder(msgCtx, err, deliv, ch, &pub)
		return
	}

	resp, err := s.e(msgCtx, req)
	if err != nil {
		s.errorHandler.Handle(msgCtx, err)
		s.errorEncoder(msgCtx, err, deliv, ch, &pub)
		return
	}

	for _, f := range s.after {
		msgCtx = f(msgCtx, deliv, ch, &pub)
	}

	if err := s.enc(msgCtx, &pub, resp); err != nil {
		s.errorHandler.Handle(msgCtx, err)
		s.errorEncoder(msgCtx, err, deliv, ch, &pub)
		return
	}

	if err := s.responsePublisher(msgCtx, deliv, ch, &pub); err != nil {
		s.errorHandler.Handle(msgCtx, err)
		s.errorEncoder(msgCtx, err, deliv, ch, &pub)
	}
}

// Run consumes deliveries sequentially until ctx is canceled or deliveries closes.
func (s *Subscriber[Req, Resp]) Run(ctx context.Context, deliveries <-chan amqp.Delivery, ch Channel) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case deliv, ok := <-deliveries:
			if !ok {
				return nil
			}
			s.ServeDelivery(ctx, ch, &deliv)
		}
	}
}

func extractDeadlineContext(ctx context.Context, headers amqp.Table) (context.Context, context.CancelFunc) {
	if headers != nil {
		if nanos, ok := headers[deadlineHeader].(int64); ok && nanos > 0 {
			return context.WithDeadline(ctx, time.Unix(0, nanos))
		}
	}
	return context.WithCancel(ctx)
}
