package http_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

func ExampleNewServer() {
	type echoReq struct {
		Message string `json:"message"`
	}
	type echoResp struct {
		Message string `json:"message"`
	}

	srv := kithttp.NewServer(
		func(_ context.Context, req echoReq) (echoResp, error) {
			return echoResp{Message: strings.ToUpper(req.Message)}, nil
		},
		kithttp.DecodeJSON[echoReq](),
		kithttp.EncodeJSON[echoResp](),
	)

	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(`{"message":"hello"}`))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()))

	// Output:
	// 200 {"message":"HELLO"}
}
