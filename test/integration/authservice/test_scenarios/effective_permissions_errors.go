package test_scenarios

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"testing/synctest"

	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	applicationerrors "github.com/siti-nabila/api-contracts/pkg/dictionary/application"
	autherrors "github.com/siti-nabila/api-contracts/pkg/dictionary/auth"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror/mapping"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
)

func effectiveWireErrors(t *testing.T) {
	for _, view := range []string{"self", "target"} {
		for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
			for _, mode := range []string{"structured", "unknown reason", "registered not found", "registered dependency", "registered denial", "registered rate"} {
				t.Run(view+"/"+string(lang)+"/"+mode, func(t *testing.T) {
					synctest.Test(t, func(t *testing.T) {
						message := map[locale.Language]string{locale.English: "Invalid keyword.", locale.Indonesian: "Kata kunci tidak valid.", locale.Chinese: "关键词无效。"}[lang]
						encoded, err := status.New(codes.ResourceExhausted, "private-sentinel").WithDetails(
							&errdetails.ErrorInfo{Reason: autherrors.ErrDataExists.Key(), Metadata: map[string]string{"http_status": "429", "code": "EMAIL_USED", "private": "private-sentinel"}},
							&errdetails.BadRequest{FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: "keyword", Description: message}}},
							&errdetails.RetryInfo{RetryDelay: &durationpb.Duration{Seconds: 1, Nanos: 200000000}},
						)
						if err != nil {
							t.Fatal(err)
						}
						failure := encoded.Err()
						want := 429
						if mode == "unknown reason" {
							failure = grpcerror.NewEncoder(mapping.ApplicationCodeMappings()...).Encode(applicationerrors.ErrApplicationInactive, lang)
							want = 409
						}
						expectedMessage, expectedCode := "", ""
						if strings.HasPrefix(mode, "registered ") {
							catalogError := autherrors.ErrNotFound
							switch mode {
							case "registered not found":
								want = 404
							case "registered dependency":
								catalogError = common.ErrDependencyUnavailable
								want = 503
							case "registered denial":
								catalogError = common.ErrForbidden
								want = 403
							case "registered rate":
								catalogError = common.ErrRateLimited
								want = 429
							}
							mappings := append(mapping.AuthCodeMappings(), mapping.CommonCodeMappings()...)
							failure = grpcerror.NewEncoder(mappings...).Encode(catalogError, lang)
							expectedMessage, expectedCode = catalogError.Message(lang), catalogError.Code()
						}
						cfg := secureConfig(t)
						h := newTransport(t, cfg, defaultServerTLS(t), func(_ context.Context, _ any, info *grpc.UnaryServerInfo, _ grpc.UnaryHandler) (any, error) {
							if info.FullMethod == userv1.UserService_Me_FullMethodName {
								u := shared.MeUserData()
								u.Permissions = map[string]bool{"iam.user.read": true}
								return u, nil
							}
							if info.FullMethod != effectiveWireMethod(view == "self") {
								t.Error(info.FullMethod)
							}
							return nil, failure
						})
						defer h.close(t)
						app := shared.NewApp(t, h.client)
						req := effectiveWireRequest(view == "self")
						req.Header.Set(locale.HTTPHeader, string(lang))
						res, err := app.Test(req)
						body := testutils.ResponseBody(t, res, err)
						calls, dials := h.snapshot()
						if res.StatusCode != want || len(calls) != 2 || dials != 1 || len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" || !strings.Contains(body, `"data":[]`) || strings.Contains(body, "private-sentinel") {
							t.Fatal(res.StatusCode, body, len(calls), dials)
						}
						if mode == "structured" {
							field, _ := json.Marshal(message)
							if !strings.Contains(body, `"keyword":[`+string(field)+`]`) || !strings.Contains(body, `"code":"EMAIL_USED"`) || res.Header.Get("Retry-After") != "2" {
								t.Fatal(body, res.Header)
							}
						} else if mode == "unknown reason" && !strings.Contains(body, common.ErrBadRequest.Message(lang)) {
							t.Fatal("localized unknown-reason fallback", body)
						}
						if strings.HasPrefix(mode, "registered ") && (!strings.Contains(body, expectedMessage) || !strings.Contains(body, `"code":"`+expectedCode+`"`)) {
							t.Fatal("registered localized error", body)
						}
						assertNoSecrets(t, body, cfg.ServiceToken)
					})
				})
			}
		}
	}
}
