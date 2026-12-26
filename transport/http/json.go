package http

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"time"
)

// StatusCoder may be implemented by responses that specify an HTTP status code.
type StatusCoder interface {
	StatusCode() int
}

// Headerer may be implemented by requests or responses that supply HTTP headers.
type Headerer interface {
	Headers() http.Header
}

// StatusError is implemented by errors that map to a specific HTTP status code.
type StatusError interface {
	error
	StatusCode() int
}

// HeaderError is implemented by errors that attach HTTP response headers.
type HeaderError interface {
	error
	Headers() http.Header
}

// ErrorDetailer is implemented by errors that provide structured error items.
type ErrorDetailer interface {
	error
	ErrorDetails() []ErrorDetail
}

// Envelope models the top-level Google JSON Style Guide response container.
// Data and Error are mutually exclusive.
type Envelope[T any] struct {
	APIVersion string     `json:"apiVersion,omitzero"`
	Context    string     `json:"context,omitzero"`
	ID         string     `json:"id,omitzero"`
	Data       *T         `json:"data,omitzero"`
	Error      *ErrorBody `json:"error,omitzero"`
}

// PageData models a paginated collection inside Envelope.Data.
// Kind appears first and Items appears last to aid streaming JSON parsers.
type PageData[T any] struct {
	Kind               string    `json:"kind,omitzero"`
	Updated            time.Time `json:"updated,omitzero"`
	CurrentItemCount   int       `json:"currentItemCount,omitzero"`
	ItemsPerPage       int       `json:"itemsPerPage,omitzero"`
	StartIndex         int       `json:"startIndex,omitzero"`
	TotalItems         int       `json:"totalItems,omitzero"`
	PageIndex          int       `json:"pageIndex,omitzero"`
	TotalPages         int       `json:"totalPages,omitzero"`
	PagingLinkTemplate string    `json:"pagingLinkTemplate,omitzero"`
	SelfLink           string    `json:"selfLink,omitzero"`
	NextLink           string    `json:"nextLink,omitzero"`
	PreviousLink       string    `json:"previousLink,omitzero"`
	Items              []T       `json:"items,omitzero"`
}

// ErrorBody represents the structured error object in a Google JSON response.
type ErrorBody struct {
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Errors  []ErrorDetail `json:"errors,omitzero"`
}

// ErrorDetail describes an individual failure entry inside ErrorBody.Errors.
type ErrorDetail struct {
	Domain       string `json:"domain,omitzero"`
	Reason       string `json:"reason,omitzero"`
	Message      string `json:"message"`
	Location     string `json:"location,omitzero"`
	LocationType string `json:"locationType,omitzero"`
	ExtendedHelp string `json:"extendedHelp,omitzero"`
	SendReport   string `json:"sendReport,omitzero"`
}

// NopRequestDecoder returns the zero value of Req without reading the request.
func NopRequestDecoder[Req any](_ context.Context, _ *http.Request) (Req, error) {
	var zero Req
	return zero, nil
}

// DecodeJSON returns a DecodeRequestFunc that streams JSON from r.Body using
// encoding/json/v2.
func DecodeJSON[Req any](opts ...json.Options) DecodeRequestFunc[Req] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, r *http.Request) (Req, error) {
		var req Req
		if err := json.UnmarshalRead(r.Body, &req, joined); err != nil {
			return req, err
		}
		return req, nil
	}
}

// EncodeJSON returns an EncodeResponseFunc that streams JSON to w using
// encoding/json/v2. It honors Headerer and StatusCoder on Resp.
func EncodeJSON[Resp any](opts ...json.Options) EncodeResponseFunc[Resp] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, w http.ResponseWriter, resp Resp) error {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if h, ok := any(resp).(Headerer); ok {
			copyHeaders(w.Header(), h.Headers())
		}
		code := http.StatusOK
		if sc, ok := any(resp).(StatusCoder); ok {
			code = sc.StatusCode()
		}
		w.WriteHeader(code)
		if code == http.StatusNoContent {
			return nil
		}
		return json.MarshalWrite(w, resp, joined)
	}
}

// EncodeEnvelopedJSON wraps Resp in a Google JSON Envelope with apiVersion and
// any request ID present in ctx.
func EncodeEnvelopedJSON[Resp any](apiVersion string, opts ...json.Options) EncodeResponseFunc[Resp] {
	joined := json.JoinOptions(opts...)
	return func(ctx context.Context, w http.ResponseWriter, resp Resp) error {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if h, ok := any(resp).(Headerer); ok {
			copyHeaders(w.Header(), h.Headers())
		}
		code := http.StatusOK
		if sc, ok := any(resp).(StatusCoder); ok {
			code = sc.StatusCode()
		}
		w.WriteHeader(code)
		if code == http.StatusNoContent {
			return nil
		}
		reqID, _ := RequestIDFromContext(ctx)
		env := Envelope[Resp]{
			APIVersion: apiVersion,
			ID:         reqID,
			Data:       &resp,
		}
		return json.MarshalWrite(w, env, joined)
	}
}

// EncodeJSONRequest serializes Req as a JSON HTTP request body.
func EncodeJSONRequest[Req any](opts ...json.Options) EncodeRequestFunc[Req] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, r *http.Request, req Req) error {
		r.Header.Set("Content-Type", "application/json; charset=utf-8")
		if h, ok := any(req).(Headerer); ok {
			for k, vals := range h.Headers() {
				for _, v := range vals {
					r.Header.Set(k, v)
				}
			}
		}
		var buf bytes.Buffer
		if err := json.MarshalWrite(&buf, req, joined); err != nil {
			return err
		}
		r.Body = io.NopCloser(&buf)
		r.ContentLength = int64(buf.Len())
		return nil
	}
}

// DecodeJSONResponse deserializes a JSON HTTP response body into Resp.
func DecodeJSONResponse[Resp any](opts ...json.Options) DecodeResponseFunc[Resp] {
	joined := json.JoinOptions(opts...)
	return func(_ context.Context, resp *http.Response) (Resp, error) {
		var out Resp
		if err := json.UnmarshalRead(resp.Body, &out, joined); err != nil {
			return out, err
		}
		return out, nil
	}
}

// DefaultErrorEncoder writes err as a Google JSON Style Guide ErrorBody
// envelope, inspecting wrapped errors with errors.AsType for StatusError,
// HeaderError, and ErrorDetailer.
func DefaultErrorEncoder(ctx context.Context, err error, w http.ResponseWriter) {
	if he, ok := errors.AsType[HeaderError](err); ok {
		copyHeaders(w.Header(), he.Headers())
	}
	code := http.StatusInternalServerError
	if se, ok := errors.AsType[StatusError](err); ok {
		code = se.StatusCode()
	}
	var details []ErrorDetail
	if ed, ok := errors.AsType[ErrorDetailer](err); ok {
		details = ed.ErrorDetails()
	}
	reqID, _ := RequestIDFromContext(ctx)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	body := Envelope[struct{}]{
		ID: reqID,
		Error: &ErrorBody{
			Code:    code,
			Message: err.Error(),
			Errors:  details,
		},
	}
	// Headers and status are already committed; a socket write failure here cannot be reported to the client.
	_ = json.MarshalWrite(w, body)
}

func copyHeaders(dst, src http.Header) {
	for k, vals := range src {
		for _, v := range vals {
			dst.Add(k, v)
		}
	}
}
