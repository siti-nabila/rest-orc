package test_scenarios

import (
	"context"
	"strings"
	"testing"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	applicationerrors "github.com/siti-nabila/api-contracts/pkg/dictionary/application"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	roleerrors "github.com/siti-nabila/api-contracts/pkg/dictionary/role"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror/mapping"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	clientmocks "github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/mocks"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func replacementErrors(t *testing.T) {
	encoder := grpcerror.NewEncoder(append(mapping.RoleCodeMappings(), mapping.ApplicationCodeMappings()...)...)
	for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
		for _, tc := range []struct {
			name string
			err  error
			want int
		}{
			{"not found", encoder.Encode(roleerrors.ErrRoleNotFound, lang), 404},
			{"system role", encoder.Encode(roleerrors.ErrSystemRoleProtected, lang), 409},
			{"IAM role", encoder.Encode(roleerrors.ErrSystemRoleProtected, lang), 409},
			{"legacy IAM role", encoder.Encode(roleerrors.ErrSystemRoleProtected, lang), 409},
			{"system application", encoder.Encode(applicationerrors.ErrSystemApplicationProtected, lang), 409},
			{"unregistered permission", encoder.Encode(roleerrors.ErrInvalidPermissionSet, lang), 400},
			{"cross application permission", encoder.Encode(roleerrors.ErrInvalidPermissionSet, lang), 400},
			{"stale same set", encoder.Encode(roleerrors.ErrVersionConflict, lang), 409},
			{"idempotency conflict", encoder.Encode(roleerrors.ErrIdempotencyConflict, lang), 409},
			{"busy", encoder.Encode(roleerrors.ErrResourceBusy, lang), 409},
			{"current denial", common.ErrForbidden, 403},
			{"fields", testutils.ServiceFieldError(t, 429), 429},
			{"dependency", testutils.ServiceFieldError(t, 503), 503},
			{"uncertain commit", status.Error(codes.Internal, "private-sentinel"), 500},
			{"deadline", context.DeadlineExceeded, 504},
			{"cancellation", context.Canceled, 499},
		} {
			for _, stage := range []string{"Me", "ReplaceRolePermissions"} {
				t.Run(string(lang)+"/"+tc.name+"/"+stage, func(t *testing.T) {
					calls := []string{}
					user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
						calls = append(calls, "Me")
						if stage == "Me" {
							return nil, tc.err
						}
						u := shared.MeUserData()
						u.Permissions = map[string]bool{domain.PermissionUpdatePermission: true}
						return u, nil
					}}
					sdk := &clientmocks.RolePermissionReplacementService{Replace: func(context.Context, *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
						calls = append(calls, "ReplaceRolePermissions")
						return nil, tc.err
					}}
					app := newReplacementApp(t, user, sdk)
					req := replacementRequest(shared.RolePermissionReplacementBody)
					req.Header.Set(locale.HTTPHeader, string(lang))

					res, err := app.Test(req)
					body := testutils.ResponseBody(t, res, err)
					n := 2
					if stage == "Me" {
						n = 1
					}
					if res.StatusCode != tc.want || len(calls) != n || len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" || !strings.Contains(body, `"data":[]`) || strings.Contains(body, "private-sentinel") {
						t.Fatal(res.StatusCode, tc.want, body, calls)
					}
					if tc.name == "fields" || tc.name == "dependency" {
						testutils.AssertServiceErrorResponse(t, res, body, tc.want)
					}
				})
			}
		}
	}
}
