package jwt_test

import (
	"context"
	"fmt"

	stdjwt "github.com/golang-jwt/jwt/v5"

	kitjwt "github.com/gamecrafters-io/go-kit/security/jwt"
)

func ExampleNewParser() {
	secret := []byte("0123456789abcdef0123456789abcdef")
	newClaims := func() *stdjwt.RegisteredClaims { return &stdjwt.RegisteredClaims{} }

	serverEP := kitjwt.NewParser[string, string](
		func(*stdjwt.Token) (any, error) { return secret, nil },
		[]string{stdjwt.SigningMethodHS256.Alg()},
		newClaims,
	)(func(ctx context.Context, _ string) (string, error) {
		c, _ := kitjwt.ClaimsFromContext[*stdjwt.RegisteredClaims](ctx)
		return c.Subject, nil
	})

	clientEP := kitjwt.NewSigner[string, string](
		"k1",
		secret,
		stdjwt.SigningMethodHS256,
		func(context.Context, string) stdjwt.Claims {
			return &stdjwt.RegisteredClaims{Subject: "user-1"}
		},
	)(serverEP)

	sub, err := clientEP(context.Background(), "hello")
	fmt.Println(sub, err)

	// Output:
	// user-1 <nil>
}
