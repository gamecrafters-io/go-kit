package casbin_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	stdcasbin "github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"

	kitcasbin "github.com/gamecrafters-io/go-kit/security/casbin"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

const rbacModelText = `
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act
`

func TestSyncedEnforcerMiddleware(t *testing.T) {
	m, err := model.NewModelFromString(rbacModelText)
	if err != nil {
		t.Fatalf("model.NewModelFromString() unexpected error: %v", err)
	}
	enforcer, err := stdcasbin.NewSyncedEnforcer(m)
	if err != nil {
		t.Fatalf("NewSyncedEnforcer() unexpected error: %v", err)
	}
	if _, err := enforcer.AddPolicy("admin", "/orders", "delete"); err != nil {
		t.Fatalf("AddPolicy() unexpected error: %v", err)
	}
	if _, err := enforcer.AddGroupingPolicy("alice", "admin"); err != nil {
		t.Fatalf("AddGroupingPolicy() unexpected error: %v", err)
	}

	type deleteReq struct {
		User string
	}

	ep := kitcasbin.NewEnforcer[deleteReq, string](
		enforcer,
		func(_ context.Context, req deleteReq) (string, string, string, error) {
			return req.User, "/orders", "delete", nil
		},
	)(func(_ context.Context, _ deleteReq) (string, error) {
		return "deleted", nil
	})

	got, err := ep(t.Context(), deleteReq{User: "alice"})
	if err != nil || got != "deleted" {
		t.Errorf("ep(alice) = (%q, %v), want (\"deleted\", nil)", got, err)
	}

	_, err = ep(t.Context(), deleteReq{User: "bob"})
	if !errors.Is(err, kitcasbin.ErrForbidden) {
		t.Fatalf("ep(bob) err = %v, want %v", err, kitcasbin.ErrForbidden)
	}
	if se, ok := errors.AsType[kithttp.StatusError](err); !ok || se.StatusCode() != http.StatusForbidden {
		t.Errorf("ErrForbidden status = (%v, %v), want 403", se, ok)
	}
}
