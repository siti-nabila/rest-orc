package test_scenarios

import (
	"context"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/rest-orc/internal/features/permissions/domain"
	clientmocks "github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/mocks"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

func queryBoundaries(t *testing.T) {
	for _, view := range []string{"list", "options"} {
		cases := []struct {
			query  string
			status int
		}{
			{"", 200},
			{"application_code=not_registered", 200},
			{"page=2147483647&limit=100&keyword=%20%09%0A", 200},
			{"last_id=" + url.QueryEscape(" opaque%2B+/= "), 200},
			{"application_code=CLM&keyword=%00", 400},
			{"keyword=" + url.QueryEscape(strings.Repeat("x", 201)), 400},
			{"last_id=" + strings.Repeat("x", 2049), 400},
		}
		for _, key := range []string{"page", "limit", "last_id", "keyword", "application_code"} {
			cases = append(cases, struct {
				query  string
				status int
			}{key + "=1&" + key + "=1", 400})
		}
		for _, key := range []string{"statuses", "fields", "sort", "search", "search_fields", "search_mode", "created_from", "created_to", "updated_from", "updated_to", "code"} {
			cases = append(cases, struct {
				query  string
				status int
			}{key + "=", 400})
		}
		for _, tc := range cases {
			t.Run(view+"/"+tc.query, func(t *testing.T) {
				me, reads := 0, 0
				user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
					me++
					u := shared.MeUserData()
					u.Permissions = map[string]bool{domain.ReadPermission: true}
					return u, nil
				}}
				sdk := &clientmocks.PermissionCatalogService{List: func(_ context.Context, in *permissionv1.ListPermissionsRequest) (*permissionv1.ListPermissionsResponse, error) {
					reads++
					if in.ApplicationCode != "" && in.ApplicationCode != "not_registered" {
						t.Error(in)
					}
					if in.Query.Search != nil {
						t.Error("whitespace must disable search", in)
					}
					if strings.Contains(tc.query, "last_id=") && in.Query.LastId != " opaque%2B+/= " {
						t.Error("cursor decoded more than once", in)
					}
					out := shared.PermissionList()
					if in.ApplicationCode == "not_registered" {
						out.Items = nil
						out.Meta.Total = 0
						out.Meta.TotalPages = 0
					}
					return out, nil
				}}
				app := newApp(t, user, sdk)
				path := "/api/v1/permissions"
				if view == "options" {
					path += "/options"
				}
				req := httptest.NewRequest("GET", path+"?"+tc.query, strings.NewReader("{"))
				req.Header.Set("Authorization", bearer)
				res, err := app.Test(req)
				body := testutils.ResponseBody(t, res, err)
				wantReads := 0
				if tc.status == 200 {
					wantReads = 1
				}
				if res.StatusCode != tc.status || me != 1 || reads != wantReads || len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" {
					t.Fatal(res.StatusCode, body, me, reads)
				}
				if strings.Contains(tc.query, "not_registered") && (!strings.Contains(body, `"items":[]`) || !strings.Contains(body, `"total":0`)) {
					t.Fatal(body)
				}
			})
		}
	}
}
