// Package jsonrpc implements a typed JSON-RPC 2.0 server and client over HTTP.
package jsonrpc

import "encoding/json/jsontext"

const (
	// Version is the JSON-RPC protocol version string.
	Version = "2.0"

	// ContentType is the HTTP Content-Type header value for JSON-RPC 2.0 messages.
	ContentType = "application/json; charset=utf-8"
)

// Request represents a JSON-RPC 2.0 request object on the wire.
type Request struct {
	JSONRPC string         `json:"jsonrpc"`
	Method  string         `json:"method"`
	Params  jsontext.Value `json:"params,omitzero"`
	ID      jsontext.Value `json:"id,omitzero"`
}

// Response represents a JSON-RPC 2.0 response object on the wire.
type Response struct {
	JSONRPC string         `json:"jsonrpc"`
	Result  jsontext.Value `json:"result,omitzero"`
	Error   *Error         `json:"error,omitzero"`
	ID      jsontext.Value `json:"id"`
}
