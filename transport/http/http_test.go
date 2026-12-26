package http_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

type createItemReq struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type createItemResp struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

func (createItemResp) StatusCode() int { return http.StatusCreated }

func (createItemResp) Headers() http.Header {
	return http.Header{"X-Created-By": []string{"go-kit"}}
}

type validationError struct {
	msg   string
	field string
}

func (e validationError) Error() string   { return e.msg }
func (e validationError) StatusCode() int { return http.StatusBadRequest }

func (e validationError) Headers() http.Header {
	return http.Header{"X-Error-Domain": []string{"inventory"}}
}

func (e validationError) ErrorDetails() []kithttp.ErrorDetail {
	return []kithttp.ErrorDetail{{
		Domain:       "inventory",
		Reason:       "invalidParameter",
		Message:      e.msg,
		Location:     e.field,
		LocationType: "parameter",
	}}
}

func TestServerAndClientJSONRoundTrip(t *testing.T) {
	var finalInfo kithttp.FinalizerInfo
	ep := func(_ context.Context, req createItemReq) (createItemResp, error) {
		if req.Quantity <= 0 {
			return createItemResp{}, fmt.Errorf("validate item: %w", validationError{
				msg:   "quantity must be positive",
				field: "quantity",
			})
		}
		return createItemResp{ID: "item-1", Name: req.Name, Quantity: req.Quantity}, nil
	}

	srv := kithttp.NewServer(
		ep,
		kithttp.DecodeJSON[createItemReq](json.RejectUnknownMembers(true)),
		kithttp.EncodeJSON[createItemResp](),
		kithttp.ServerBefore[createItemReq, createItemResp](kithttp.PopulateRequestContext),
		kithttp.ServerFinalizer[createItemReq, createItemResp](func(_ context.Context, info kithttp.FinalizerInfo, _ *http.Request) {
			finalInfo = info
		}),
	)

	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)

	tgt, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatalf("url.Parse(%q) unexpected error: %v", ts.URL, err)
	}

	var clientInfo kithttp.ClientFinalizerInfo
	client := kithttp.NewClient(
		http.MethodPost,
		tgt,
		kithttp.EncodeJSONRequest[createItemReq](),
		kithttp.DecodeJSONResponse[createItemResp](),
		kithttp.SetClient[createItemReq, createItemResp](ts.Client()),
		kithttp.ClientFinalizer[createItemReq, createItemResp](func(_ context.Context, info kithttp.ClientFinalizerInfo) {
			clientInfo = info
		}),
	).Endpoint()

	got, err := client(t.Context(), createItemReq{Name: "sword", Quantity: 3})
	if err != nil {
		t.Fatalf("client() unexpected error: %v", err)
	}
	want := createItemResp{ID: "item-1", Name: "sword", Quantity: 3}
	if got != want {
		t.Errorf("client() = %+v, want %+v", got, want)
	}
	if finalInfo.StatusCode != http.StatusCreated {
		t.Errorf("ServerFinalizer StatusCode = %d, want %d", finalInfo.StatusCode, http.StatusCreated)
	}
	if finalInfo.BytesWritten <= 0 {
		t.Errorf("ServerFinalizer BytesWritten = %d, want > 0", finalInfo.BytesWritten)
	}
	if clientInfo.StatusCode != http.StatusCreated {
		t.Errorf("ClientFinalizer StatusCode = %d, want %d", clientInfo.StatusCode, http.StatusCreated)
	}
	if h := clientInfo.Header.Get("X-Created-By"); h != "go-kit" {
		t.Errorf("response header X-Created-By = %q, want %q", h, "go-kit")
	}
}

func TestWrappedErrorStatusAndGoogleJSONEnvelope(t *testing.T) {
	ep := func(_ context.Context, _ struct{}) (struct{}, error) {
		base := validationError{msg: "quantity must be positive", field: "quantity"}
		return struct{}{}, fmt.Errorf("create order: %w", base)
	}
	srv := kithttp.NewServer(
		ep,
		kithttp.NopRequestDecoder[struct{}],
		kithttp.EncodeJSON[struct{}](),
		kithttp.ServerBefore[struct{}, struct{}](kithttp.PopulateRequestContext),
	)

	req := httptest.NewRequest(http.MethodPost, "/v1/orders", nil)
	req.Header.Set("X-Request-Id", "req-99")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("ServeHTTP() status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if gotDomain := rec.Header().Get("X-Error-Domain"); gotDomain != "inventory" {
		t.Errorf("ServeHTTP() header X-Error-Domain = %q, want %q", gotDomain, "inventory")
	}

	var env kithttp.Envelope[struct{}]
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("json.Unmarshal(error body) unexpected error: %v", err)
	}
	if env.ID != "req-99" {
		t.Errorf("Envelope.ID = %q, want %q", env.ID, "req-99")
	}
	if env.Data != nil {
		t.Errorf("Envelope.Data = %v, want nil when Error is present", env.Data)
	}
	if env.Error == nil {
		t.Fatal("Envelope.Error = nil, want non-nil")
	}
	if env.Error.Code != http.StatusBadRequest {
		t.Errorf("Envelope.Error.Code = %d, want %d", env.Error.Code, http.StatusBadRequest)
	}
	if len(env.Error.Errors) != 1 || env.Error.Errors[0].Reason != "invalidParameter" {
		t.Errorf("Envelope.Error.Errors = %+v, want 1 invalidParameter item", env.Error.Errors)
	}
}

func TestRejectUnknownMembersAndPagePropertyOrder(t *testing.T) {
	srv := kithttp.NewServer(
		func(_ context.Context, _ createItemReq) (kithttp.PageData[string], error) {
			return kithttp.PageData[string]{
				Kind:       "itemList",
				TotalItems: 2,
				Items:      []string{"shield", "potion"},
			}, nil
		},
		kithttp.DecodeJSON[createItemReq](json.RejectUnknownMembers(true)),
		kithttp.EncodeEnvelopedJSON[kithttp.PageData[string]]("1.0"),
	)

	badReq := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{"name":"a","unknownField":1}`))
	badRec := httptest.NewRecorder()
	srv.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusInternalServerError {
		t.Errorf("ServeHTTP(unknown field) status = %d, want %d", badRec.Code, http.StatusInternalServerError)
	}

	goodReq := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{"name":"a","quantity":1}`))
	goodRec := httptest.NewRecorder()
	srv.ServeHTTP(goodRec, goodReq)
	if goodRec.Code != http.StatusOK {
		t.Fatalf("ServeHTTP(valid) status = %d, want %d", goodRec.Code, http.StatusOK)
	}

	raw := goodRec.Body.String()
	kindIdx := strings.Index(raw, `"kind"`)
	totalIdx := strings.Index(raw, `"totalItems"`)
	itemsIdx := strings.Index(raw, `"items"`)
	if kindIdx < 0 || totalIdx < 0 || itemsIdx < 0 || !(kindIdx < totalIdx && totalIdx < itemsIdx) {
		t.Errorf("PageData JSON property order invalid in %s: want kind < totalItems < items", raw)
	}
}

func TestResponseControllerFlushAndBufferedStream(t *testing.T) {
	srv := kithttp.NewServer(
		func(_ context.Context, _ struct{}) (string, error) {
			return "chunk-1\nchunk-2\n", nil
		},
		kithttp.NopRequestDecoder[struct{}],
		func(_ context.Context, w http.ResponseWriter, resp string) error {
			rc := http.NewResponseController(w)
			for line := range strings.SplitSeq(strings.TrimSpace(resp), "\n") {
				if _, err := io.WriteString(w, line+"\n"); err != nil {
					return err
				}
				if err := rc.Flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
					return err
				}
			}
			return nil
		},
		kithttp.ServerFinalizer[struct{}, string](func(_ context.Context, _ kithttp.FinalizerInfo, _ *http.Request) {}),
	)

	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)

	tgt, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatalf("url.Parse(%q) unexpected error: %v", ts.URL, err)
	}

	clientEP := kithttp.NewClient(
		http.MethodGet,
		tgt,
		func(_ context.Context, _ *http.Request, _ struct{}) error { return nil },
		func(_ context.Context, resp *http.Response) (io.ReadCloser, error) {
			return resp.Body, nil
		},
		kithttp.SetClient[struct{}, io.ReadCloser](ts.Client()),
		kithttp.BufferedStream[struct{}, io.ReadCloser](true),
	).Endpoint()

	stream, err := clientEP(t.Context(), struct{}{})
	if err != nil {
		t.Fatalf("clientEP() unexpected error: %v", err)
	}
	data, err := io.ReadAll(stream)
	if closeErr := stream.Close(); closeErr != nil {
		t.Errorf("stream.Close() unexpected error: %v", closeErr)
	}
	if err != nil {
		t.Fatalf("io.ReadAll(stream) unexpected error: %v", err)
	}
	if got, want := string(data), "chunk-1\nchunk-2\n"; got != want {
		t.Errorf("stream body = %q, want %q", got, want)
	}
}
