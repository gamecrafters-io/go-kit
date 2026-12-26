package nats

import (
	"context"
	"encoding/json/v2"
	"errors"
	"strconv"

	stdnats "github.com/nats-io/nats.go"

	"github.com/gamecrafters-io/go-kit/endpoint"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

// EncodeRequestFunc populates an outgoing NATS message from a domain request.
type EncodeRequestFunc[Req any] func(context.Context, *stdnats.Msg, Req) error

// DecodeResponseFunc extracts a domain response from an incoming NATS reply message.
type DecodeResponseFunc[Resp any] func(context.Context, *stdnats.Msg) (Resp, error)

// EncodeJSONRequest marshals Req as JSON into msg.Data.
func EncodeJSONRequest[Req any](opts ...json.Options) EncodeRequestFunc[Req] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, msg *stdnats.Msg, req Req) error {
		b, err := json.Marshal(req, joined)
		if err != nil {
			return err
		}
		msg.Data = b
		return nil
	}
}

// DecodeJSONResponse unmarshals a NATS reply into Resp, surfacing an error if
// the reply carries a Google JSON ErrorBody envelope.
func DecodeJSONResponse[Resp any](opts ...json.Options) DecodeResponseFunc[Resp] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, msg *stdnats.Msg) (Resp, error) {
		var zero Resp
		var env kithttp.Envelope[struct{}]
		if err := json.Unmarshal(msg.Data, &env); err == nil && env.Error != nil {
			return zero, errors.New(env.Error.Message)
		}
		var out Resp
		if err := json.Unmarshal(msg.Data, &out, joined); err != nil {
			return zero, err
		}
		return out, nil
	}
}

// Publisher invokes a NATS subject using Request-Reply as a typed Endpoint.
type Publisher[Req, Resp any] struct {
	nc      *stdnats.Conn
	subject string
	enc     EncodeRequestFunc[Req]
	dec     DecodeResponseFunc[Resp]
	before  []RequestFunc
	after   []RequestFunc
}

// PublisherOption configures optional behavior on a Publisher.
type PublisherOption[Req, Resp any] func(*Publisher[Req, Resp])

// NewPublisher constructs a typed NATS Request-Reply Publisher for subject.
func NewPublisher[Req, Resp any](nc *stdnats.Conn, subject string, enc EncodeRequestFunc[Req], dec DecodeResponseFunc[Resp], opts ...PublisherOption[Req, Resp]) *Publisher[Req, Resp] {
	p := &Publisher[Req, Resp]{
		nc:      nc,
		subject: subject,
		enc:     enc,
		dec:     dec,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// PublisherBefore appends RequestFuncs applied to the outgoing NATS message.
func PublisherBefore[Req, Resp any](before ...RequestFunc) PublisherOption[Req, Resp] {
	return func(p *Publisher[Req, Resp]) { p.before = append(p.before, before...) }
}

// PublisherAfter appends RequestFuncs applied to the incoming NATS reply message.
func PublisherAfter[Req, Resp any](after ...RequestFunc) PublisherOption[Req, Resp] {
	return func(p *Publisher[Req, Resp]) { p.after = append(p.after, after...) }
}

// Endpoint returns a typed endpoint.Endpoint executing NATS RequestMsgWithContext.
func (p *Publisher[Req, Resp]) Endpoint() endpoint.Endpoint[Req, Resp] {
	return func(ctx context.Context, req Req) (Resp, error) {
		var zero Resp
		msg := &stdnats.Msg{
			Subject: p.subject,
			Header:  make(stdnats.Header),
		}
		if deadline, ok := ctx.Deadline(); ok {
			msg.Header.Set(deadlineHeader, strconv.FormatInt(deadline.UnixNano(), 10))
		}
		if err := p.enc(ctx, msg, req); err != nil {
			return zero, err
		}
		for _, f := range p.before {
			ctx = f(ctx, msg)
		}

		reply, err := p.nc.RequestMsgWithContext(ctx, msg)
		if err != nil {
			return zero, err
		}
		for _, f := range p.after {
			ctx = f(ctx, reply)
		}
		return p.dec(ctx, reply)
	}
}
