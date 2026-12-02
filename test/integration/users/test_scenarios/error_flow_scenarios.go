package test_scenarios

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	usershandler "github.com/siti-nabila/rest-orc/internal/features/users/handler"
	"github.com/siti-nabila/rest-orc/test/integration/users/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/mocks"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func protectedErrorResponses(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		status      int
		calls       []string
	}{
		{"business error", "?page=2", 503, []string{"Me", "ListUsers"}},
		{"producer permission denial", "?page=2", 403, []string{"Me", "ListUsers"}},
		{"authentication error", "?page=2", 503, []string{"Me"}},
		{"local validation", "?page=invalid", 400, []string{"Me"}},
		{"missing grant with role 2", "?page=invalid", 403, []string{"Me"}},
		{"false grant with role 2", "?page=invalid", 403, []string{"Me"}},
		{"restricted reader", "?page=invalid", 403, []string{"Me"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := []string{}
			serviceError := testutils.ServiceFieldError(t, tc.status)
			service := &mocks.Service{
				MeFunc: func(ctx context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*userv1.UserData, error) {
					calls = append(calls, "Me")
					assertAuthorizationMetadata(t, ctx)
					testutils.AssertServiceContext(t, ctx)
					principal := fixtures.MeResponse()
					switch tc.name {
					case "authentication error":
						return nil, serviceError
					case "missing grant with role 2":
						principal.Permissions = nil
					case "false grant with role 2":
						principal.Permissions["iam.user.read"] = false
					case "restricted reader":
						principal.MustChangePassword = true
					}
					return principal, nil
				},
				ListUsersFunc: func(ctx context.Context, req *userv1.ListUsersRequest, _ ...grpc.CallOption) (*userv1.ListUsersResponse, error) {
					calls = append(calls, "ListUsers")
					assertAuthorizationMetadata(t, ctx)
					testutils.AssertServiceContext(t, ctx)
					if req.GetQuery().GetPage() != 2 {
						t.Error("ListUsers page differs from HTTP query")
					}
					if tc.name == "producer permission denial" {
						return nil, status.Error(codes.PermissionDenied, "private producer detail")
					}
					return nil, serviceError
				},
			}
			app := newUsersApp(t, service)
			request := httptest.NewRequest(http.MethodGet, apiV1Prefix+usershandler.Route+tc.query, nil)
			request.Header.Set(fiber.HeaderAuthorization, authorizationValue)
			request.Header.Set(locale.HTTPHeader, "id-ID")
			response, err := app.Test(request)
			body := testutils.ResponseBody(t, response, err)
			if tc.name == "local validation" {
				if response.StatusCode != 400 || response.Header.Get(fiber.HeaderRetryAfter) != "" {
					t.Errorf("local validation response = %d/%v, want 400 without Retry-After", response.StatusCode, response.Header)
				}
				if body != `{"code":"BR","errors":{"description":"Permintaan tidak valid."},"data":[]}` {
					t.Errorf("local validation body = %s", body)
				}
			} else if tc.status == http.StatusForbidden {
				if response.StatusCode != tc.status || strings.Contains(body, "private producer detail") || response.Header.Get(fiber.HeaderRetryAfter) != "" {
					t.Errorf("unsafe denial: %d %v %s", response.StatusCode, response.Header, body)
				}
			} else {
				testutils.AssertServiceErrorResponse(t, response, body, tc.status)
			}
			if !reflect.DeepEqual(calls, tc.calls) {
				t.Errorf("calls = %v, want %v without retry", calls, tc.calls)
			}
		})
	}
}
