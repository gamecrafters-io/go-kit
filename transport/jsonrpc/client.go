package jsonrpc

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync/atomic"

	"github.com/gamecrafters-io/go-kit/endpoint"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

// Client invokes a single remote JSON-RPC 2.0 method over HTTP as a typed Endpoint.
type Client[Req, Resp any] struct {
	httpClient kithttp.HTTPClient
	targetURL  string
	method     string
	jsonOpts   json.Options
	before     []kithttp.RequestFunc
	after      []kithttp.ClientResponseFunc
	seq        atomic.Uint64
}

// ClientOption configures optional behavior on a JSON-RPC Client.
type ClientOption[Req, Resp any] func(*Client[Req, Resp])

// NewClient constructs a typed JSON-RPC 2.0 Client for method at tgt.
func NewClient[Req, Resp any](tgt *url.URL, method string, opts ...ClientOption[Req, Resp]) *Client[Req, Resp] {
	c := &Client[Req, Resp]{
		httpClient: http.DefaultClient,
		targetURL:  tgt.String(),
		method:     method,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// SetClient configures the underlying HTTPClient used for JSON-RPC calls.
func SetClient[Req, Resp any](hc kithttp.HTTPClient) ClientOption[Req, Resp] {
	return func(c *Client[Req, Resp]) { c.httpClient = hc }
}

// ClientJSONOptions configures encoding/json/v2 options for request and response payloads.
func ClientJSONOptions[Req, Resp any](opts ...json.Options) ClientOption[Req, Resp] {
	joined := json.JoinOptions(opts...)
	return func(c *Client[Req, Resp]) { c.jsonOpts = joined }
}

// ClientBefore appends HTTP RequestFuncs executed before sending the request.
func ClientBefore[Req, Resp any](before ...kithttp.RequestFunc) ClientOption[Req, Resp] {
	return func(c *Client[Req, Resp]) { c.before = append(c.before, before...) }
}

// ClientAfter appends HTTP ClientResponseFuncs executed before decoding the reply.
func ClientAfter[Req, Resp any](after ...kithttp.ClientResponseFunc) ClientOption[Req, Resp] {
	return func(c *Client[Req, Resp]) { c.after = append(c.after, after...) }
}

// Endpoint returns a typed endpoint.Endpoint executing the remote JSON-RPC method.
func (c *Client[Req, Resp]) Endpoint() endpoint.Endpoint[Req, Resp] {
	return func(ctx context.Context, req Req) (Resp, error) {
		var zero Resp
		params, err := json.Marshal(req, c.jsonOpts)
		if err != nil {
			return zero, fmt.Errorf("marshal jsonrpc params: %w", err)
		}
		id := c.seq.Add(1)
		rpcReq := Request{
			JSONRPC: Version,
			Method:  c.method,
			Params:  jsontext.Value(params),
			ID:      jsontext.Value(strconv.FormatUint(id, 10)),
		}
		var body bytes.Buffer
		if err := json.MarshalWrite(&body, rpcReq, c.jsonOpts); err != nil {
			return zero, fmt.Errorf("encode jsonrpc request: %w", err)
		}

		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.targetURL, &body)
		if err != nil {
			return zero, err
		}
		httpReq.Header.Set("Content-Type", ContentType)

		for _, f := range c.before {
			ctx = f(ctx, httpReq)
		}

		httpResp, err := c.httpClient.Do(httpReq.WithContext(ctx))
		if err != nil {
			return zero, err
		}
		defer httpResp.Body.Close()

		for _, f := range c.after {
			ctx = f(ctx, httpResp)
		}

		var rpcResp Response
		if err := json.UnmarshalRead(httpResp.Body, &rpcResp, c.jsonOpts); err != nil {
			return zero, fmt.Errorf("decode jsonrpc response: %w", err)
		}
		if rpcResp.Error != nil {
			return zero, rpcResp.Error
		}
		var out Resp
		if err := json.Unmarshal(rpcResp.Result, &out, c.jsonOpts); err != nil {
			return zero, fmt.Errorf("unmarshal jsonrpc result: %w", err)
		}
		return out, nil
	}
}
