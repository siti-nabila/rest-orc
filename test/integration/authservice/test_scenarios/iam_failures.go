package test_scenarios

import (
	"context"
	usererrors "github.com/siti-nabila/api-contracts/pkg/dictionary/user"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror/mapping"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"testing"
	"testing/synctest"
	"time"

	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func iamFailedIntermediateJourney(t *testing.T) {
	for _, mode := range []string{"local validation", "profile no-op", "missing exact", "missing grant half", "missing role half", "stale version", "key conflict", "current authority", "dependency", "rate", "canceled", "deadline"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				j := newIAMJourney(t)
				actor := "Bearer operator"
				j.expect(iamMe(actor, 99, false, "iam.user.read"), iamStep{method: userv1.UserService_GetUser_FullMethodName, bearer: actor, input: &userv1.GetUserRequest{Id: 23}, output: shared.UserDetailResponse(23)})
				_, data := j.send("GET", "/api/v1/users/23", "", actor, "", "", nil, "", 200)
				version, v := iamVersion(t, data)
				method, path, payload, want := "PATCH", "/api/v1/users/23/status", `{"status":"ACTIVE","reason":"Approved"}`, 200
				switch mode {
				case "local validation":
					j.expect(iamMe(actor, 99, false, "iam.user.status.update"))
					payload = `{"status":"unknown","reason":"x"}`
					want = 400
				case "profile no-op":
					j.expect(iamMe(actor, 99, false, "iam.user.update"))
					path = "/api/v1/users/23/profile"
					payload = `{}`
				case "missing exact":
					j.expect(iamMe(actor, 99, false, "iam.user.status.*"))
					want = 403
				case "missing grant half", "missing role half":
					permission := "iam.user.application.grant"
					if mode == "missing grant half" {
						permission = "iam.user.role.grant"
					}
					j.expect(iamMe(actor, 99, false, permission))
					method = "POST"
					path = "/api/v1/users/23/applications/clm/grant"
					payload = `{"role_ids":["10"],"reason":"Approved"}`
					want = 403
				case "canceled", "deadline":
					if mode == "canceled" {
						ctx, cancel := context.WithCancel(j.parent)
						cancel()
						j.parent = ctx
						want = 499
					} else {
						ctx, cancel := context.WithDeadline(j.parent, time.Now().Add(-time.Second))
						defer cancel()
						j.parent = ctx
						want = 504
					}
				default:
					var failure error
					switch mode {
					case "stale version", "key conflict":
						want = 409
						conflict := usererrors.ErrVersionConflict
						if mode == "key conflict" {
							conflict = usererrors.ErrIdempotencyConflict
						}
						failure = grpcerror.NewEncoder(mapping.UserCodeMappings()...).Encode(conflict, locale.English)
					case "current authority":
						want = 403
						failure = status.Error(codes.PermissionDenied, "private-backend-sentinel")
					case "dependency":
						want = 503
						failure = testutils.ServiceFieldError(t, 503)
					case "rate":
						want = 429
						failure = testutils.ServiceFieldError(t, 429)
					}
					j.expect(iamMe(actor, 99, false, "iam.user.status.update"), iamStep{method: userv1.UserService_ChangeUserStatus_FullMethodName, bearer: actor, key: "intermediate-command", input: &userv1.ChangeUserStatusRequest{UserId: 23, ExpectedUserVersion: &v, Status: ptr("ACTIVE"), Reason: "Approved"}, failure: failure})
				}
				res, data := j.send(method, path, payload, actor, version, "intermediate-command", nil, "", want)
				if len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" {
					t.Fatal("failed/no-op step changed browser state")
				}
				if mode == "profile no-op" && (string(data["changed"]) != "false" || len(data["user"]) != 0) {
					t.Fatal("local no-op synthesized a target snapshot")
				}
				if mode == "stale version" && j.errorCode != "VC" || mode == "key conflict" && j.errorCode != "IC" {
					t.Fatal("authoritative conflict reason changed")
				}
				if mode == "dependency" || mode == "rate" {
					if res.Header.Get("Retry-After") != "2" {
						t.Fatal("retry guidance changed")
					}
				}
				// The script ends at this boundary: cleanup checks forbid a refetch, retry,
				// audit lookup, next command or fabricated successful continuation.
			})
		})
	}
}
