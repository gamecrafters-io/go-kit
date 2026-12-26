package amqp_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	kitamqp "github.com/gamecrafters-io/go-kit/transport/amqp"
)

type fakeAcknowledger struct {
	acked   bool
	nacked  bool
	requeue bool
}

func (a *fakeAcknowledger) Ack(uint64, bool) error {
	a.acked = true
	return nil
}

func (a *fakeAcknowledger) Nack(_ uint64, _ bool, requeue bool) error {
	a.nacked = true
	a.requeue = requeue
	return nil
}

func (a *fakeAcknowledger) Reject(uint64, bool) error { return nil }

type memoryBroker struct {
	mu     sync.Mutex
	queues map[string]chan amqp.Delivery
}

func newMemoryBroker() *memoryBroker {
	return &memoryBroker{queues: make(map[string]chan amqp.Delivery)}
}

func (b *memoryBroker) queue(name string) chan amqp.Delivery {
	b.mu.Lock()
	defer b.mu.Unlock()
	q, ok := b.queues[name]
	if !ok {
		q = make(chan amqp.Delivery, 16)
		b.queues[name] = q
	}
	return q
}

func (b *memoryBroker) PublishWithContext(_ context.Context, _, key string, _, _ bool, msg amqp.Publishing) error {
	b.queue(key) <- amqp.Delivery{
		Acknowledger:  &fakeAcknowledger{},
		Headers:       msg.Headers,
		ContentType:   msg.ContentType,
		CorrelationId: msg.CorrelationId,
		ReplyTo:       msg.ReplyTo,
		Body:          msg.Body,
	}
	return nil
}

func (b *memoryBroker) ConsumeWithContext(_ context.Context, queue, _ string, _, _, _, _ bool, _ amqp.Table) (<-chan amqp.Delivery, error) {
	return b.queue(queue), nil
}

func TestAMQPRequestReplyAndNackRequeue(t *testing.T) {
	type calcReq struct {
		X int `json:"x"`
	}
	type calcResp struct {
		Square int `json:"square"`
	}

	broker := newMemoryBroker()
	var sawDeadline bool
	sub := kitamqp.NewSubscriber(
		func(ctx context.Context, req calcReq) (calcResp, error) {
			_, sawDeadline = ctx.Deadline()
			if req.X < 0 {
				return calcResp{}, errors.New("negative input")
			}
			return calcResp{Square: req.X * req.X}, nil
		},
		kitamqp.DecodeJSON[calcReq](),
		kitamqp.EncodeJSON[calcResp](),
	)

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	reqDeliveries, _ := broker.ConsumeWithContext(ctx, "calc.requests", "", false, false, false, false, nil)
	done := make(chan error, 1)
	go func() {
		done <- sub.Run(ctx, reqDeliveries, broker)
	}()

	pubEP := kitamqp.NewPublisher(
		broker,
		"",
		"calc.requests",
		"calc.replies",
		kitamqp.EncodeJSONRequest[calcReq](),
		kitamqp.DecodeJSONResponse[calcResp](),
	).Endpoint()

	got, err := pubEP(ctx, calcReq{X: 9})
	if err != nil {
		t.Fatalf("pubEP(9) unexpected error: %v", err)
	}
	if got.Square != 81 {
		t.Errorf("pubEP(9) = %d, want 81", got.Square)
	}
	if !sawDeadline {
		t.Error("subscriber context did not receive propagated deadline header")
	}

	// Verify Nack requeue error encoder directly.
	nackSub := kitamqp.NewSubscriber(
		func(_ context.Context, _ calcReq) (calcResp, error) {
			return calcResp{}, errors.New("transient db error")
		},
		kitamqp.DecodeJSON[calcReq](),
		kitamqp.EncodeJSON[calcResp](),
		kitamqp.SubscriberErrorEncoder[calcReq, calcResp](kitamqp.SingleNackRequeueErrorEncoder),
	)
	ackSpy := &fakeAcknowledger{}
	nackSub.ServeDelivery(t.Context(), broker, &amqp.Delivery{
		Acknowledger: ackSpy,
		Body:         []byte(`{"x":2}`),
	})
	if !ackSpy.nacked || !ackSpy.requeue {
		t.Errorf("SingleNackRequeueErrorEncoder spy = (nacked=%v, requeue=%v), want (true, true)", ackSpy.nacked, ackSpy.requeue)
	}

	cancel()
	if exitErr := <-done; !errors.Is(exitErr, context.Canceled) {
		t.Errorf("Subscriber.Run() exit = %v, want %v", exitErr, context.Canceled)
	}
}
