package test_scenarios

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	applicationerrors "github.com/siti-nabila/api-contracts/pkg/dictionary/application"
	autherrors "github.com/siti-nabila/api-contracts/pkg/dictionary/auth"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror/mapping"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	clientmocks "github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/mocks"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
)

func localizedErrors(t *testing.T) {

	for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
		for _, mode := range []string{"structured", "invalid retry negative", "invalid retry nanos", "missing retry duration", "unknown reason", "registered not found", "registered dependency", "registered denial", "registered rate"} {
			t.Run(string(lang)+"/"+mode, func(t *testing.T) {
				message := map[locale.Language]string{locale.English: "Invalid keyword.", locale.Indonesian: "Kata kunci tidak valid.", locale.Chinese: "关键词无效。"}[lang]
				delay := &durationpb.Duration{Seconds: 1, Nanos: 200000000}
				switch mode {
				case "invalid retry negative":
					delay = &durationpb.Duration{Seconds: -1}
				case "invalid retry nanos":
					delay = &durationpb.Duration{Nanos: 1000000000}
				case "missing retry duration":
					delay = nil
				}
				encoded, err := status.New(codes.ResourceExhausted, "private-sentinel").WithDetails(
					&errdetails.ErrorInfo{Reason: autherrors.ErrDataExists.Key(), Metadata: map[string]string{"http_status": "429", "code": "EMAIL_USED", "private": "private-sentinel"}},
					&errdetails.BadRequest{FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: "keyword", Description: message}}},
					&errdetails.RetryInfo{RetryDelay: delay},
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
				calls := []string{}
				user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
					calls = append(calls, "Me")
					u := shared.MeUserData()
					u.Permissions = map[string]bool{"iam.audit.read": true}
					return u, nil
				}}
				sdk := &clientmocks.AccessEvaluationService{Evaluate: func(context.Context, *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
					calls = append(calls, "EvaluateAccess")
					return nil, failure
				}}
				app := newApp(t, user, sdk)
				req := request()
				req.Header.Set(locale.HTTPHeader, string(lang))
				res, err := app.Test(req)
				body := testutils.ResponseBody(t, res, err)

				if res.StatusCode != want || len(calls) != 2 || len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" || !strings.Contains(body, `"data":[]`) || strings.Contains(body, "private-sentinel") {
					t.Fatal(res.StatusCode, body, len(calls))
				}
				if mode == "structured" || strings.Contains(mode, "retry") {
					field, _ := json.Marshal(message)
					wantRetry := ""
					if mode == "structured" {
						wantRetry = "2"
					}
					if !strings.Contains(body, `"keyword":[`+string(field)+`]`) || !strings.Contains(body, `"code":"EMAIL_USED"`) || res.Header.Get("Retry-After") != wantRetry {
						t.Fatal(body, res.Header)
					}
				} else if mode == "unknown reason" && !strings.Contains(body, common.ErrBadRequest.Message(lang)) {
					t.Fatal("localized unknown-reason fallback", body)
				}
				if strings.HasPrefix(mode, "registered ") && (!strings.Contains(body, expectedMessage) || !strings.Contains(body, `"code":"`+expectedCode+`"`)) {
					t.Fatal("registered localized error", body)
				}

			})
		}
	}
}
