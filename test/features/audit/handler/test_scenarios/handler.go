package test_scenarios

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	requestauth "github.com/siti-nabila/rest-orc/internal/auth"
	"github.com/siti-nabila/rest-orc/internal/features/audit/domain"
	"github.com/siti-nabila/rest-orc/internal/features/audit/handler"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

type usecase func(context.Context, domain.Actor, domain.Input) (domain.Page, error)

func (f usecase) Execute(c context.Context, a domain.Actor, i domain.Input) (domain.Page, error) {
	return f(c, a, i)
}
func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "verified identity query sources standalone cache and exact envelope", Run: read}}
}
func read(t *testing.T) {
	for _, mode := range []string{"success", "missing principal", "zero principal", "forbidden", "duplicate", "encoded duplicate", "empty body", "forged body", "head"} {
		t.Run(mode, func(t *testing.T) {
			app, writer := testutils.NewHTTPApp()
			parent, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls, authCalls := 0, 0
			principal := requestauth.Principal{ID: 17, Permissions: map[string]bool{domain.ReadPermission: true}}
			if mode == "zero principal" {
				principal.ID = 0
			}
			app.Use(func(c fiber.Ctx) error {
				ctx := parent
				if mode != "missing principal" {
					ctx = requestauth.WithPrincipal(ctx, principal)
				}
				c.SetContext(ctx)
				return c.Next()
			})
			values := []string{" %25+/opaque "}
			if mode == "duplicate" || mode == "encoded duplicate" {
				values = append(values, values[0])
			}
			list := usecase(func(c context.Context, a domain.Actor, input domain.Input) (domain.Page, error) {
				calls++
				if c.Done() != parent.Done() || a.UserID != 17 || !a.Permissions[domain.ReadPermission] || !reflect.DeepEqual(input, domain.Input{"last_id": values, "actor_service": {" Service "}, "user_id": {"99"}}) {
					t.Fatal(a, input)
				}
				if mode == "forbidden" {
					return domain.Page{}, common.ErrForbidden
				}
				q, e := domain.ParseQuery(input)
				if e != nil {
					return domain.Page{}, e
				}
				if q.LastID != " %25+/opaque " || q.ActorService != "Service" {
					t.Fatal(q)
				}
				var b struct{ Data domain.Page }
				if e = json.Unmarshal([]byte(fixtures.AuditLogBody), &b); e != nil {
					t.Fatal(e)
				}
				return b.Data, nil
			})
			if _, e := handler.New(nil, writer); e == nil {
				t.Fatal("nil list")
			}
			if _, e := handler.New(list, nil); e == nil {
				t.Fatal("nil writer")
			}
			h, _ := handler.New(list, writer)
			h.RegisterRoutes(app, func(c fiber.Ctx) error { authCalls++; return c.Next() })
			path := "/audit-logs?last_id=%20%2525%2B%2Fopaque%20&actor_service=%20Service%20&user_id=99"
			if mode == "duplicate" {
				path += "&last_id=%20%2525%2B%2Fopaque%20"
			}
			if mode == "encoded duplicate" {
				path += "&last%5fid=%20%2525%2B%2Fopaque%20"
			}
			body := "{"
			if mode == "empty body" {
				body = ""
			}
			if mode == "forged body" {
				body = `{"user_id":99,"actor_service":"forged","permissions":{"iam.audit.read":true}}`
			}
			method := "GET"
			if mode == "head" {
				method = "HEAD"
			}
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			req.Header["Version"] = []string{"invalid", "duplicate"}
			req.Header["Idempotency-Key"] = []string{"invalid", "duplicate"}
			res, e := app.Test(req)
			raw := testutils.ResponseBody(t, res, e)
			want, wantCalls := 200, 1
			switch mode {
			case "missing principal", "zero principal":
				want, wantCalls = 401, 0
			case "forbidden":
				want = 403
			case "duplicate", "encoded duplicate":
				want = 400
			}
			if res.StatusCode != want || calls != wantCalls || authCalls != 1 || res.Header.Get("Cache-Control") != "no-store" || len(res.Cookies()) != 0 {
				t.Fatal(res.StatusCode, raw, calls, authCalls)
			}
			if want == 200 && mode != "head" && raw != fixtures.AuditLogBody {
				t.Fatal(raw)
			}
			if mode == "head" && raw != "" {
				t.Fatal(raw)
			}
		})
	}
}
