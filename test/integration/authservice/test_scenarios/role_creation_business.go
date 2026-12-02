package test_scenarios

import (
	"context"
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

func roleCreationWireBusiness(t *testing.T) {
	encoder := grpcerror.NewEncoder(append(mapping.RoleCodeMappings(), mapping.ApplicationCodeMappings()...)...)
	for _, tc := range []struct {
		name   string
		err    error
		status int
	}{
		{"duplicate", roleerrors.ErrRoleCodeAlreadyExists, 409}, {"idempotency conflict", roleerrors.ErrIdempotencyConflict, 409}, {"busy", roleerrors.ErrResourceBusy, 409}, {"invalid permission set", roleerrors.ErrInvalidPermissionSet, 400}, {"missing application", applicationerrors.ErrApplicationNotFound, 404}, {"inactive application", applicationerrors.ErrApplicationInactive, 409}, {"system application", applicationerrors.ErrSystemApplicationProtected, 409},
	} {
		for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
			t.Run(tc.name+"/"+string(lang), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					cfg := secureConfig(t)
					h := newTransport(t, cfg, defaultServerTLS(t), func(_ context.Context, _ any, info *grpc.UnaryServerInfo, _ grpc.UnaryHandler) (any, error) {
						if info.FullMethod == userv1.UserService_Me_FullMethodName {
							u := shared.MeUserData()
							u.Permissions = map[string]bool{"iam.role.create": true}
							return u, nil
						}
						if info.FullMethod != rolev1.RoleService_CreateRole_FullMethodName {
							t.Error(info.FullMethod)
						}
						return nil, encoder.Encode(tc.err, lang)
					})
					defer h.close(t)
					app := shared.NewApp(t, h.client)
					req := roleCreationWireRequest("create")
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
