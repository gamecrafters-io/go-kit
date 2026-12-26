package amqp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json/v2"
	"errors"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/gamecrafters-io/go-kit/endpoint"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

// EncodeRequestFunc populates an outgoing AMQP Publishing from a domain request.
type EncodeRequestFunc[Req any] func(context.Context, *amqp.Publishing, Req) error

// DecodeResponseFunc extracts a domain response from an incoming reply Delivery.
type DecodeResponseFunc[Resp any] func(context.Context, *amqp.Delivery) (Resp, error)

// EncodeJSONRequest marshals Req as JSON into Publishing.Body.
func EncodeJSONRequest[Req any](opts ...json.Options) EncodeRequestFunc[Req] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, pub *amqp.Publishing, req Req) error {
		b, err := json.Marshal(req, joined)
		if err != nil {
			return err
		}
		pub.ContentType = "application/json"
		pub.Body = b
		return nil
	}
}

// DecodeJSONResponse unmarshals a reply Delivery into Resp, returning an error
// if the payload contains a Google JSON ErrorBody envelope.
func DecodeJSONResponse[Resp any](opts ...json.Options) DecodeResponseFunc[Resp] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, deliv *amqp.Delivery) (Resp, error) {
		var zero Resp
		var env kithttp.Envelope[struct{}]
		if err := json.Unmarshal(deliv.Body, &env); err == nil && env.Error != nil {
			return zero, errors.New(env.Error.Message)
		}
		var out Resp
		if err := json.Unmarshal(deliv.Body, &out, joined); err != nil {
			return zero, err
		}
		return out, nil
	}
}

// Publisher publishes AMQP request messages and optionally awaits correlated
// replies on replyQueue as a typed Endpoint.
type Publisher[Req, Resp any] struct {
	ch         Channel
	exchange   string
	key        string
	replyQueue string
	enc        EncodeRequestFunc[Req]
	dec        DecodeResponseFunc[Resp]
	before     []RequestFunc
	sendOnly   bool
}

// PublisherOption configures optional behavior on a Publisher.
type PublisherOption[Req, Resp any] func(*Publisher[Req, Resp])

// NewPublisher constructs a Request-Reply AMQP Publisher targeting exchange and
// routing key, consuming correlated replies from replyQueue.
func NewPublisher[Req, Resp any](ch Channel, exchange, key, replyQueue string, enc EncodeRequestFunc[Req], dec DecodeResponseFunc[Resp], opts ...PublisherOption[Req, Resp]) *Publisher[Req, Resp] {
	p := &Publisher[Req, Resp]{
		ch:         ch,
		exchange:   exchange,
		key:        key,
		replyQueue: replyQueue,
		enc:        enc,
		dec:        dec,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// PublisherBefore appends RequestFuncs executed before publishing a request.
func PublisherBefore[Req, Resp any](before ...RequestFunc) PublisherOption[Req, Resp] {
	return func(p *Publisher[Req, Resp]) { p.before = append(p.before, before...) }
}

// SendOnly configures Publisher to publish fire-and-forget messages without
// waiting for a reply Delivery.
func SendOnly[Req, Resp any](enabled bool) PublisherOption[Req, Resp] {
	return func(p *Publisher[Req, Resp]) { p.sendOnly = enabled }
}

// Endpoint returns a typed endpoint.Endpoint backed by the AMQP Publisher.
func (p *Publisher[Req, Resp]) Endpoint() endpoint.Endpoint[Req, Resp] {
	return func(ctx context.Context, req Req) (Resp, error) {
		var zero Resp
		corrID, err := newCorrelationID()
		if err != nil {
			return zero, err
		}

		pub := amqp.Publishing{
			ReplyTo:       p.replyQueue,
			CorrelationId: corrID,
		}
		if deadline, ok := ctx.Deadline(); ok {
			pub.Headers = amqp.Table{deadlineHeader: deadline.UnixNano()}
		}

		if err := p.enc(ctx, &pub, req); err != nil {
			return zero, err
		}
		for _, f := range p.before {
			ctx = f(ctx, &pub, nil)
		}

		if p.sendOnly {
			if err := p.ch.PublishWithContext(ctx, p.exchange, p.key, false, false, pub); err != nil {
				return zero, err
			}
			return zero, nil
		}

		subCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		replies, err := p.ch.ConsumeWithContext(subCtx, p.replyQueue, "", true, false, false, false, nil)
		if err != nil {
			return zero, err
		}

		if err := p.ch.PublishWithContext(ctx, p.exchange, p.key, false, false, pub); err != nil {
			return zero, err
		}

		for {
			select {
			case <-ctx.Done():
				return zero, ctx.Err()
			case deliv, ok := <-replies:
				if !ok {
					return zero, errors.New("amqp reply channel closed")
				}
				if deliv.CorrelationId != corrID {
					continue
				}
				return p.dec(ctx, &deliv)
			}
		}
	}
}

func newCorrelationID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
