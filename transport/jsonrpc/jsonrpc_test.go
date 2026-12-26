package jsonrpc_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gamecrafters-io/go-kit/transport/jsonrpc"
)

type addReq struct {
	A int `json:"a"`
	B int `json:"b"`
}

type addResp struct {
	Sum int `json:"sum"`
}

type concatReq struct {
	Left  string `json:"left"`
	Right string `json:"right"`
}

type concatResp struct {
	Combined string `json:"combined"`
}

type customCodeErr struct {
	code int
	msg  string
}

func (e customCodeErr) Error() string  { return e.msg }
func (e customCodeErr) ErrorCode() int { return e.code }

func TestHeterogeneousRegisterAndClientRoundTrip(t *testing.T) {
	srv := jsonrpc.NewServer(jsonrpc.ServerJSONOptions(json.RejectUnknownMembers(true)))
	srv.Register("math.add", func(ctx context.Context, req addReq) (addResp, error) {
		m, ok := jsonrpc.MethodFromContext(ctx)
		if !ok || m != "math.add" {
			return addResp{}, errors.New("missing method in context")
		}
		return addResp{Sum: req.A + req.B}, nil
	})
	srv.Register("text.concat", func(_ context.Context, req concatReq) (concatResp, error) {
		if req.Left == "" {
			return concatResp{}, fmt.Errorf("check left: %w", customCodeErr{code: -32010, msg: "left empty"})
		}
		return concatResp{Combined: req.Left + req.Right}, nil
	})

	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)

	tgt, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatalf("url.Parse(%q) unexpected error: %v", ts.URL, err)
	}

	addEP := jsonrpc.NewClient[addReq, addResp](
		tgt,
		"math.add",
		jsonrpc.SetClient[addReq, addResp](ts.Client()),
	).Endpoint()
	gotAdd, err := addEP(t.Context(), addReq{A: 19, B: 23})
	if err != nil {
		t.Fatalf("addEP() unexpected error: %v", err)
	}
	if gotAdd.Sum != 42 {
		t.Errorf("addEP() = %d, want 42", gotAdd.Sum)
	}

	concatEP := jsonrpc.NewClient[concatReq, concatResp](
		tgt,
		"text.concat",
		jsonrpc.SetClient[concatReq, concatResp](ts.Client()),
	).Endpoint()
	gotConcat, err := concatEP(t.Context(), concatReq{Left: "go-", Right: "kit"})
	if err != nil {
		t.Fatalf("concatEP() unexpected error: %v", err)
	}
	if gotConcat.Combined != "go-kit" {
		t.Errorf("concatEP() = %q, want %q", gotConcat.Combined, "go-kit")
	}

	_, err = concatEP(t.Context(), concatReq{Left: "", Right: "kit"})
	rpcErr, ok := errors.AsType[*jsonrpc.Error](err)
	if !ok {
		t.Fatalf("concatEP(empty) error = %T (%v), want *jsonrpc.Error", err, err)
	}
	if rpcErr.Code != -32010 {
		t.Errorf("rpcErr.Code = %d, want -32010", rpcErr.Code)
	}
}

func TestBatchAndNotifications(t *testing.T) {
	var notified int
	srv := jsonrpc.NewServer()
	srv.Register("math.add", func(_ context.Context, req addReq) (addResp, error) {
		return addResp{Sum: req.A + req.B}, nil
	})
	srv.Register("notify.ping", func(_ context.Context, _ struct{}) (struct{}, error) {
		notified++
		return struct{}{}, nil
	})

	batchPayload := `[
		{"jsonrpc":"2.0","method":"math.add","params":{"a":1,"b":2},"id":1},
		{"jsonrpc":"2.0","method":"notify.ping"},
		{"jsonrpc":"2.0","method":"unknown.method","id":"two"}
	]`
	req := httptest.NewRequest(http.MethodPost, "/rpc", strings.NewReader(batchPayload))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ServeHTTP(batch) status = %d, want %d", rec.Code, http.StatusOK)
	}
	if notified != 1 {
		t.Errorf("notify.ping count = %d, want 1", notified)
	}

	var replies []jsonrpc.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &replies); err != nil {
		t.Fatalf("json.Unmarshal(batch replies) unexpected error: %v", err)
	}
	if len(replies) != 2 {
		t.Fatalf("len(batch replies) = %d, want 2 (notification excluded)", len(replies))
	}
	if replies[1].Error == nil || replies[1].Error.Code != jsonrpc.MethodNotFoundCode {
		t.Errorf("replies[1].Error = %+v, want code %d", replies[1].Error, jsonrpc.MethodNotFoundCode)
	}
}
