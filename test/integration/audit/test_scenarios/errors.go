package test_scenarios

import (
	"context"
	"strings"
	"testing"

	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	applicationerrors "github.com/siti-nabila/api-contracts/pkg/dictionary/application"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror/mapping"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/audit/domain"
	clientmocks "github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/mocks"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func failures(t *testing.T) {
	encoder := grpcerror.NewEncoder(mapping.ApplicationCodeMappings()...)
	cases := []struct {
		name string
		e    error
		code string
		http int
	}{{"cursor", status.Error(codes.InvalidArgument, "private-sentinel"), "", 400}, {"401", common.ErrUnauthorized, "", 401}, {"403", status.Error(codes.PermissionDenied, "private-sentinel"), "", 403}, {"404", status.Error(codes.NotFound, "private-sentinel"), "", 404}, {"409", testutils.ServiceFieldError(t, 409), "EMAIL_USED", 409}, {"429", testutils.ServiceFieldError(t, 429), "EMAIL_USED", 429}, {"503", testutils.ServiceFieldError(t, 503), "EMAIL_USED", 503}, {"unregistered permission", encoder.Encode(applicationerrors.ErrApplicationInactive, locale.Indonesian), "", 409}, {"deadline", context.DeadlineExceeded, "", 504}, {"cancel", context.Canceled, "", 499}, {"unknown", status.Error(codes.Internal, "private-sentinel"), "", 500}}
	for _, view := range []string{"audit"} {
		for _, stage := range []string{"Me", "ListAuditLogs"} {
			for _, tc := range cases {
				t.Run(view+"/"+stage+"/"+tc.name, func(t *testing.T) {
					calls := []string{}
					user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
						calls = append(calls, "Me")
						if stage == "Me" {
							return nil, tc.e
						}
						u := shared.MeUserData()
						u.Permissions = map[string]bool{domain.ReadPermission: true}
						return u, nil
					}}
					sdk := &clientmocks.AuditLogService{List: func(context.Context, *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
						calls = append(calls, "ListAuditLogs")
						return shared.AuditLogResponse(), tc.e
					}}
					app := newApp(t, user, sdk)
					res, e := app.Test(request())
					b := testutils.ResponseBody(t, res, e)
					n := 2
					if stage == "Me" {
						n = 1
					}
					if res.StatusCode != tc.http || len(calls) != n || len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" || !strings.Contains(b, `"data":[]`) || strings.Contains(b, "private-sentinel") {
						t.Fatal(res.StatusCode, b, calls)
					}
					if tc.code != "" {
						testutils.AssertServiceErrorResponse(t, res, b, tc.http)
					}
					if tc.name == "unregistered permission" && !strings.Contains(b, common.ErrBadRequest.Message(locale.Indonesian)) {
						t.Fatal("localized fallback", b)
					}
				})
			}
		}
	}
}
