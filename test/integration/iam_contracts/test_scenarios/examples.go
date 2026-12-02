package test_scenarios

import (
	"bytes"
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"

	applications "github.com/siti-nabila/rest-orc/internal/features/applications/domain"
	audit "github.com/siti-nabila/rest-orc/internal/features/audit/domain"
	auth "github.com/siti-nabila/rest-orc/internal/features/auth/domain"
	authorization "github.com/siti-nabila/rest-orc/internal/features/authorization/domain"
	permissions "github.com/siti-nabila/rest-orc/internal/features/permissions/domain"
	roles "github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	users "github.com/siti-nabila/rest-orc/internal/features/users/domain"
	"github.com/siti-nabila/rest-orc/pkg/pagination"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
)

func documentedExamples(t *testing.T) {
	shapes := map[string]any{
		"register": auth.RegisterResponse{}, "login": auth.LoginResponse{}, "me": auth.MeResponse{}, "password": auth.ChangePasswordResponse{}, "refresh": auth.LoginResponse{}, "logout": auth.LogoutResponse{}, "csrf": auth.CSRFResponse{},
		"my-sessions": auth.MySessionsPage{}, "my-session-revoke": auth.RevokeMySessionResponse{}, "my-sessions-revoke-all": auth.RevokeAllMySessionsResponse{}, "my-profile": users.UpdateProfileResponse{},
		"users": pagination.Page[users.ListItem]{}, "user": users.UserDetail{}, "user-create": users.CreateUserResponse{}, "user-profile": users.UpdateUserProfileResponse{}, "user-status": users.ChangeUserStatusResponse{},
		"user-sessions": users.AdminSessionsPage{}, "user-session-revoke": users.RevokeUserSessionResponse{}, "user-sessions-revoke-all": users.RevokeAllUserSessionsResponse{},
		"user-roles": users.ListUserRolesResponse{}, "user-roles-grant": users.UserRoleCommandResponse{}, "user-roles-revoke": users.UserRoleCommandResponse{}, "user-applications": users.ListUserApplicationAccessResponse{}, "user-application-grant": users.ApplicationAccessCommandResponse{}, "user-application-revoke": users.ApplicationAccessCommandResponse{},
		"roles": roles.Page[roles.Role]{}, "role-options": roles.Page[roles.Option]{}, "role": roles.Detail{}, "role-create": roles.Detail{}, "role-update": roles.UpdateRoleResponse{}, "role-status": roles.ChangeRoleStatusResponse{}, "role-permissions": roles.ReplaceRolePermissionsResponse{},
		"applications": applications.ApplicationPage[applications.Application]{}, "application-options": applications.ApplicationPage[applications.ApplicationOption]{}, "permissions": permissions.PermissionPage[permissions.Permission]{}, "permission-options": permissions.PermissionPage[permissions.PermissionOption]{},
		"my-effective": users.EffectivePermissions{}, "user-effective": users.EffectivePermissions{}, "access-evaluation": authorization.Decision{}, "audit": audit.Page{},
	}
	doc := read(t, "docs/iam-rest-api.md")
	httpBlock := regexp.MustCompile("(?s)```http\\n(.*?)\\n```")
	jsonBlock := regexp.MustCompile("(?s)```json\\n(.*?)\\n```")
	for _, op := range fixtures.IAMOperations() {
		t.Run(op.ID, func(t *testing.T) {
			marker := "\n### " + op.ID + "\n"
			if strings.Count(doc, marker) != 1 {
				t.Fatal("missing/duplicate operation example")
			}
			section := strings.SplitN(doc, marker, 2)[1]
			section = strings.SplitN(section, "\n### ", 2)[0]
			request := httpBlock.FindStringSubmatch(section)
			response := jsonBlock.FindStringSubmatch(section)
			if len(request) != 2 || len(response) != 2 {
				t.Fatal("missing request/response pair")
			}
			path := strings.NewReplacer(":user_id", "23", ":role_id", "10", ":application_code", "clm", ":session_id", "00000000-0000-4000-8000-000000000017").Replace(op.Path)
			line := strings.SplitN(request[1], "\n", 2)[0]
			line = strings.SplitN(line, "?", 2)[0]
			if line != op.Method+" "+path {
				t.Fatal("request method/path mismatch")
			}
			if body := strings.SplitN(request[1], "\n\n", 2); len(body) == 2 && !json.Valid([]byte(body[1])) {
				t.Fatal("invalid request JSON")
			}
			var envelope struct {
				Code    string          `json:"code"`
				Message string          `json:"message"`
				Data    json.RawMessage `json:"data"`
			}
			decoder := json.NewDecoder(strings.NewReader(response[1]))
			decoder.DisallowUnknownFields()
			if e := decoder.Decode(&envelope); e != nil || envelope.Code != "SS" || envelope.Message == "" {
				t.Fatal("invalid success envelope", e)
			}
			shape, ok := shapes[op.ID]
			if !ok {
				t.Fatal("missing example contract type")
			}
			target := reflect.New(reflect.TypeOf(shape)).Interface()
			decoder = json.NewDecoder(bytes.NewReader(envelope.Data))
			decoder.DisallowUnknownFields()
			if e := decoder.Decode(target); e != nil {
				t.Fatal("response differs from owning domain DTO", e)
			}
			encoded, e := json.Marshal(target)
			if e != nil {
				t.Fatal(e)
			}
			if !reflect.DeepEqual(exampleJSON(t, envelope.Data), exampleJSON(t, encoded)) {
				t.Fatal("response omits/adds fields or changes nullable shape")
			}
		})
	}
}
func exampleJSON(t *testing.T, raw []byte) any {
	t.Helper()
	var out any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if e := d.Decode(&out); e != nil {
		t.Fatal(e)
	}
	return out
}
