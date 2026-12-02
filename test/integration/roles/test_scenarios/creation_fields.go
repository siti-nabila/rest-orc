package test_scenarios

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	clientmocks "github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/mocks"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

func creationLocalFields(t *testing.T) {
	for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
		t.Run(string(lang), func(t *testing.T) {
			calls := 0
			user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
				calls++
				u := shared.MeUserData()
				u.Permissions = map[string]bool{domain.CreatePermission: true}
				return u, nil
			}}
			app := newCreationApp(t, user, &clientmocks.RoleCreationService{})
			payload, _ := json.Marshal(map[string]any{"application_code": "PRIVATE-SENTINEL", "code": "private-sentinel", "name": strings.Repeat("审", 51), "description": strings.Repeat("审", 101), "permission_codes": []string{"private-sentinel"}})
			req := creationRequest(string(payload))
			req.Header.Set(locale.HTTPHeader, string(lang))
			res, err := app.Test(req)
			body := testutils.ResponseBody(t, res, err)
			var env struct{ Errors map[string][]string }
			_ = json.Unmarshal([]byte(body), &env)
			if res.StatusCode != 400 || calls != 1 || len(env.Errors) != 5 || strings.Contains(strings.ToLower(body), "private-sentinel") || len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(res.StatusCode, calls, body)
			}
			for _, key := range []string{"application_code", "code", "name", "description", "permission_codes"} {
				if len(env.Errors[key]) != 1 || env.Errors[key][0] == "" {
					t.Fatal(key, body)
				}
			}
		})
	}
}
