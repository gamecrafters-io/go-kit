package nats_test

import (
	"context"
	"errors"
	"testing"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
	stdnats "github.com/nats-io/nats.go"

	kitnats "github.com/gamecrafters-io/go-kit/transport/nats"
)

func TestEmbeddedNATSRequestReplyHeadersAndDeadline(t *testing.T) {
	ns, err := natsserver.NewServer(&natsserver.Options{
		Host: "127.0.0.1",
		Port: -1,
	})
	if err != nil {
		t.Fatalf("natsserver.NewServer() unexpected error: %v", err)
	}
	go ns.Start()
	if !ns.ReadyForConnections(5 * time.Second) {
		t.Fatal("embedded nats-server not ready within 5s")
	}
	t.Cleanup(ns.Shutdown)

	nc, err := stdnats.Connect(ns.ClientURL())
	if err != nil {
		t.Fatalf("nats.Connect() unexpected error: %v", err)
	}
	t.Cleanup(nc.Close)

	type pingReq struct {
		Name string `json:"name"`
	}
	type pingResp struct {
		Reply string `json:"reply"`
	}

	type traceKey struct{}
	var sawDeadline bool

	sub := kitnats.NewSubscriber(
		func(ctx context.Context, req pingReq) (pingResp, error) {
			_, sawDeadline = ctx.Deadline()
			if req.Name == "boom" {
				return pingResp{}, errors.New("bad request name")
			}
			tr, _ := ctx.Value(traceKey{}).(string)
			return pingResp{Reply: tr + ":pong:" + req.Name}, nil
		},
		kitnats.DecodeJSON[pingReq](),
		kitnats.EncodeJSON[pingResp](),
		kitnats.SubscriberBefore[pingReq, pingResp](func(ctx context.Context, msg *stdnats.Msg) context.Context {
			tr := kitnats.HeaderCarrier(msg.Header).Get("traceparent")
			return context.WithValue(ctx, traceKey{}, tr)
		}),
	)

	subscription, err := nc.Subscribe("svc.ping", sub.Handler(t.Context(), nc))
	if err != nil {
		t.Fatalf("nc.Subscribe() unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = subscription.Unsubscribe() })

	pubEP := kitnats.NewPublisher(
		nc,
		"svc.ping",
		kitnats.EncodeJSONRequest[pingReq](),
		kitnats.DecodeJSONResponse[pingResp](),
		kitnats.PublisherBefore[pingReq, pingResp](func(ctx context.Context, msg *stdnats.Msg) context.Context {
			kitnats.HeaderCarrier(msg.Header).Set("traceparent", "00-trace")
			return ctx
		}),
	).Endpoint()

	callCtx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	got, err := pubEP(callCtx, pingReq{Name: "alice"})
	if err != nil {
		t.Fatalf("pubEP(alice) unexpected error: %v", err)
	}
	if got.Reply != "00-trace:pong:alice" {
		t.Errorf("pubEP(alice) = %q, want %q", got.Reply, "00-trace:pong:alice")
	}
	if !sawDeadline {
		t.Error("subscriber did not observe propagated deadline from NATS header")
	}

	if _, err := pubEP(callCtx, pingReq{Name: "boom"}); err == nil {
		t.Error("pubEP(boom) = nil error, want error reply")
	}
}
