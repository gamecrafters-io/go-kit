package jsonrpc

import (
	"encoding/json/jsontext"
	"fmt"
)

// Standard JSON-RPC 2.0 error codes.
const (
	ParseErrorCode     = -32700
	InvalidRequestCode = -32600
	MethodNotFoundCode = -32601
	InvalidParamsCode  = -32602
	InternalErrorCode  = -32603
)

// ErrorCoder is implemented by errors that map to a specific JSON-RPC error code.
type ErrorCoder interface {
	error
	ErrorCode() int
}

// Error represents a JSON-RPC 2.0 error object.
type Error struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    jsontext.Value `json:"data,omitzero"`
}

// NewError constructs a JSON-RPC Error with code and message.
func NewError(code int, message string) *Error {
	return &Error{Code: code, Message: message}
}

// Error implements the error interface.
func (e *Error) Error() string {
	return fmt.Sprintf("jsonrpc error %d: %s", e.Code, e.Message)
}

// ErrorCode returns e.Code, satisfying ErrorCoder.
func (e *Error) ErrorCode() int {
	return e.Code
}
