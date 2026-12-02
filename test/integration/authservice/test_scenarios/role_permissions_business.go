package test_scenarios

import (
	"context"
	"io"
	"strings"
	"testing"
	"testing/synctest"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	applicationerrors "github.com/siti-nabila/api-contracts/pkg/dictionary/application"
	roleerrors "github.com/siti-nabila/api-contracts/pkg/dictionary/role"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror/mapping"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
)

func rolePermissionReplacementWireBusiness(t *testing.T) {
	encoder := grpcerror.NewEncoder(append(mapping.RoleCodeMappings(), mapping.ApplicationCodeMappings()...)...)
	for _, tc := range []struct {
		name   string
		err    error
		status int
	}{
		{"missing role", roleerrors.ErrRoleNotFound, 404}, {"protected system role", roleerrors.ErrSystemRoleProtected, 409}, {"protected IAM role", roleerrors.ErrSystemRoleProtected, 409}, {"legacy IAM role", roleerrors.ErrSystemRoleProtected, 409}, {"unregistered permission", roleerrors.ErrInvalidPermissionSet, 400}, {"cross application permission", roleerrors.ErrInvalidPermissionSet, 400}, {"stale same set", roleerrors.ErrVersionConflict, 409}, {"stale empty set", roleerrors.ErrVersionConflict, 409}, {"idempotency conflict", roleerrors.ErrIdempotencyConflict, 409}, {"busy", roleerrors.ErrResourceBusy, 409}, {"system application", applicationerrors.ErrSystemApplicationProtected, 409},
	} {
		for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
			t.Run(tc.name+"/"+string(lang), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					cfg := secureConfig(t)
					h := newTransport(t, cfg, defaultServerTLS(t), func(_ context.Context, _ any, info *grpc.UnaryServerInfo, _ grpc.UnaryHandler) (any, error) {
						if info.FullMethod == userv1.UserService_Me_FullMethodName {
							u := shared.MeUserData()
							u.Permissions = map[string]bool{"iam.role.permission.update": true}
							return u, nil
						}
						if info.FullMethod != rolev1.RoleService_ReplaceRolePermissions_FullMethodName {
							t.Error(info.FullMethod)
						}
						return nil, encoder.Encode(tc.err, lang)
					})
					defer h.close(t)
					app := shared.NewApp(t, h.client)
					req := rolePermissionReplacementWireRequest("create")
					if tc.name == "stale empty set" {
						body := `{"permissions":{},"reason":"调整审核权限"}`
						req.Body = io.NopCloser(strings.NewReader(body))
						req.ContentLength = int64(len(body))
					}
					req.Header.Set(locale.HTTPHeader, string(lang))
					res, err := app.Test(req)
					body := testutils.ResponseBody(t, res, err)
					calls, dials := h.snapshot()
					if res.StatusCode != tc.status || len(calls) != 2 || dials != 1 || len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" || !strings.Contains(body, `"data":[]`) {
						t.Fatal(res.StatusCode, body, len(calls), dials)
					}
					assertNoSecrets(t, body, cfg.ServiceToken)
				})
			})
		}
	}
}
