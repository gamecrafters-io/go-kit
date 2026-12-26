package basic_test

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/gamecrafters-io/go-kit/security/basic"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

func ExampleMiddleware() {
	ep := basic.Middleware[string, string]("admin", "secret", "Ops")(
		func(_ context.Context, req string) (string, error) {
			return "granted:" + req, nil
		},
	)

	token := base64.StdEncoding.EncodeToString([]byte("admin:secret"))
	ctx := kithttp.WithAuthorization(context.Background(), "Basic "+token)
	out, err := ep(ctx, "deploy")
	fmt.Println(out, err)

	// Output:
	// granted:deploy <nil>
}
