package jsonrpc_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gamecrafters-io/go-kit/transport/jsonrpc"
)

func ExampleServer_Register() {
	type doubleReq struct {
		Value int `json:"value"`
	}
	type doubleResp struct {
		Result int `json:"result"`
	}

	srv := jsonrpc.NewServer()
	srv.Register("math.double", func(_ context.Context, req doubleReq) (doubleResp, error) {
		return doubleResp{Result: req.Value * 2}, nil
	})

	req := httptest.NewRequest(http.MethodPost, "/rpc", strings.NewReader(
		`{"jsonrpc":"2.0","method":"math.double","params":{"value":21},"id":1}`,
	))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	fmt.Println(strings.TrimSpace(rec.Body.String()))

	// Output:
	// {"jsonrpc":"2.0","result":{"result":42},"id":1}
}
