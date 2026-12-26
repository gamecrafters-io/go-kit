package http

import (
	"context"
	"io"
	"net/http"
	"net/url"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

// HTTPClient models an HTTP request executor such as *http.Client.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// CreateRequestFunc constructs an outgoing *http.Request from a domain request.
type CreateRequestFunc[Req any] func(context.Context, Req) (*http.Request, error)

// EncodeRequestFunc serializes a domain request into an *http.Request.
type EncodeRequestFunc[Req any] func(context.Context, *http.Request, Req) error

// DecodeResponseFunc deserializes an *http.Response into a domain response.
type DecodeResponseFunc[Resp any] func(context.Context, *http.Response) (Resp, error)

// ClientResponseFunc inspects an incoming *http.Response and enriches ctx.
type ClientResponseFunc func(context.Context, *http.Response) context.Context

// ClientFinalizerInfo holds response metadata captured for ClientFinalizerFunc hooks.
type ClientFinalizerInfo struct {
	StatusCode    int
	ContentLength int64
	Header        http.Header
	Err           error
}

// ClientFinalizerFunc executes at the end of a client HTTP call.
type ClientFinalizerFunc func(ctx context.Context, info ClientFinalizerInfo)

// Client wraps a remote HTTP endpoint and exposes it as a typed endpoint.Endpoint.
type Client[Req, Resp any] struct {
	client         HTTPClient
	req            CreateRequestFunc[Req]
	dec            DecodeResponseFunc[Resp]
	before         []RequestFunc
	after          []ClientResponseFunc
	finalizer      []ClientFinalizerFunc
	bufferedStream bool
}

// ClientOption configures optional behavior on a Client.
type ClientOption[Req, Resp any] func(*Client[Req, Resp])

// NewClient constructs a Client targeting method and tgt URL.
func NewClient[Req, Resp any](method string, tgt *url.URL, enc EncodeRequestFunc[Req], dec DecodeResponseFunc[Resp], opts ...ClientOption[Req, Resp]) *Client[Req, Resp] {
	targetURL := tgt.String()
	create := func(ctx context.Context, request Req) (*http.Request, error) {
		r, err := http.NewRequestWithContext(ctx, method, targetURL, nil)
		if err != nil {
			return nil, err
		}
		if err := enc(ctx, r, request); err != nil {
			return nil, err
		}
		return r, nil
	}
	return NewExplicitClient(create, dec, opts...)
}

// NewExplicitClient constructs a Client using a custom CreateRequestFunc.
func NewExplicitClient[Req, Resp any](req CreateRequestFunc[Req], dec DecodeResponseFunc[Resp], opts ...ClientOption[Req, Resp]) *Client[Req, Resp] {
	c := &Client[Req, Resp]{
		client: http.DefaultClient,
		req:    req,
		dec:    dec,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// SetClient sets the underlying HTTPClient implementation.
func SetClient[Req, Resp any](client HTTPClient) ClientOption[Req, Resp] {
	return func(c *Client[Req, Resp]) { c.client = client }
}

// ClientBefore appends RequestFuncs applied before sending the HTTP request.
func ClientBefore[Req, Resp any](before ...RequestFunc) ClientOption[Req, Resp] {
	return func(c *Client[Req, Resp]) { c.before = append(c.before, before...) }
}

// ClientAfter appends ClientResponseFuncs applied before decoding the HTTP response.
func ClientAfter[Req, Resp any](after ...ClientResponseFunc) ClientOption[Req, Resp] {
	return func(c *Client[Req, Resp]) { c.after = append(c.after, after...) }
}

// ClientFinalizer appends callbacks executed when a client HTTP request finishes.
func ClientFinalizer[Req, Resp any](f ...ClientFinalizerFunc) ClientOption[Req, Resp] {
	return func(c *Client[Req, Resp]) { c.finalizer = append(c.finalizer, f...) }
}

// BufferedStream leaves the HTTP response body open when true so the caller can
// stream it and close it later.
func BufferedStream[Req, Resp any](buffered bool) ClientOption[Req, Resp] {
	return func(c *Client[Req, Resp]) { c.bufferedStream = buffered }
}

// Endpoint returns a typed endpoint.Endpoint that invokes the remote HTTP endpoint.
func (c *Client[Req, Resp]) Endpoint() endpoint.Endpoint[Req, Resp] {
	return func(ctx context.Context, request Req) (Resp, error) {
		var zero Resp
		ctx, cancel := context.WithCancel(ctx)

		var (
			resp   *http.Response
			runErr error
		)
		if len(c.finalizer) > 0 {
			defer func() {
				var info ClientFinalizerInfo
				info.Err = runErr
				if resp != nil {
					info.StatusCode = resp.StatusCode
					info.ContentLength = resp.ContentLength
					info.Header = resp.Header
				}
				for _, f := range c.finalizer {
					f(ctx, info)
				}
			}()
		}

		req, err := c.req(ctx, request)
		if err != nil {
			cancel()
			runErr = err
			return zero, err
		}

		for _, f := range c.before {
			ctx = f(ctx, req)
		}

		resp, err = c.client.Do(req.WithContext(ctx))
		if err != nil {
			cancel()
			runErr = err
			return zero, err
		}

		if c.bufferedStream {
			resp.Body = bodyWithCancel{ReadCloser: resp.Body, cancel: cancel}
		} else {
			defer resp.Body.Close()
			defer cancel()
		}

		for _, f := range c.after {
			ctx = f(ctx, resp)
		}

		out, err := c.dec(ctx, resp)
		if err != nil {
			runErr = err
			return zero, err
		}
		return out, nil
	}
}

type bodyWithCancel struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b bodyWithCancel) Close() error {
	err := b.ReadCloser.Close()
	b.cancel()
	return err
}
