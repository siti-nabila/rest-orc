package test_scenarios

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/users/domain"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func EffectivePermissionsScenarios() []testutils.Scenario {
	return []testutils.Scenario{
		{Name: "effective permission exact DTO and empty arrays", Run: effectivePermissionDTO},
		{Name: "effective permission blank trim duplicate and target semantics", Run: effectivePermissionValidation},
	}
}

func effectivePermissionDTO(t *testing.T) {
	out := domain.EffectivePermissions{UserID: 23, UserStatus: "SUSPENDED", Version: "9007199254740993", Permissions: []domain.EffectivePermission{}}
	b, err := json.Marshal(out)
	if err != nil || string(b) != `{"user_id":23,"user_status":"SUSPENDED","version":"9007199254740993","permissions":[]}` {
		t.Fatal(string(b), err)
	}
	out.Permissions = []domain.EffectivePermission{{Code: "sales.invoice.read", Roles: []domain.EffectivePermissionRole{{RoleID: 10, Code: "sales_reader"}}}}
	b, err = json.Marshal(out)
	if err != nil || !strings.Contains(string(b), `"permissions":[{"code":"sales.invoice.read","roles":[{"role_id":10,"code":"sales_reader"}]}]`) {
		t.Fatal(string(b), err)
	}
}

func effectivePermissionValidation(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{{"", ""}, {"\t\r\n\u2003\u00a0", ""}, {"\u2003sales\u00a0", "sales"}, {"a", "a"}, {strings.Repeat("a", 50), strings.Repeat("a", 50)}, {strings.Repeat(" ", 5000) + "sales", "sales"}} {
		input := domain.EffectivePermissionsInput{"application_code": {tc.raw}, "page": {"bad", "duplicate"}}
		q, err := domain.ParseEffectivePermissionsQuery(input)
		if err != nil || q.ApplicationCode != tc.want || input["application_code"][0] != tc.raw {
			t.Fatal(q, err)
		}
	}
	if q, err := domain.ParseEffectivePermissionsQuery(nil); err != nil || q.ApplicationCode != "" {
		t.Fatal(q, err)
	}
	for _, values := range [][]string{nil, {}, {"sales", "sales"}, {"sales", "iam"}, {"Sales"}, {"sales.read"}, {"*"}, {"s ales"}, {"sales%20"}, {"%73ales"}, {"1sales"}, {"s-ales"}, {string([]byte{255})}, {strings.Repeat("a", 51)}} {
		_, err := domain.ParseEffectivePermissionsQuery(domain.EffectivePermissionsInput{"application_code": values})
		assertEffectiveFields(t, err, "application_code")
	}
	for _, raw := range []string{"1", "00023", "2147483647"} {
		id, q, err := (domain.UserEffectivePermissionsRequest{UserID: raw}).NormalizeAndValidate()
		if err != nil || id == 0 || q.ApplicationCode != "" {
			t.Fatal(id, q, err)
		}
	}
	for _, raw := range []string{"", "0", "me", "-1", "+1", " 1", "1 ", "1.0", "0x1", "１", "2147483648", "18446744073709551616"} {
		_, _, err := (domain.UserEffectivePermissionsRequest{UserID: raw, Input: domain.EffectivePermissionsInput{"application_code": {"Sales"}}}).NormalizeAndValidate()
		assertEffectiveFields(t, err, "user_id", "application_code")
	}
	if (domain.EffectivePermissionsQuery{ApplicationCode: " sales "}).Validate() == nil {
		t.Fatal("direct query accepted unnormalized code")
	}
}

func assertEffectiveFields(t *testing.T, err error, keys ...string) {
	t.Helper()
	var fields cd.FieldErrors
	if !errors.As(err, &fields) || len(fields) != len(keys) {
		t.Fatal(err, keys)
	}
	for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
		messages := fields.Messages(lang)
		for _, key := range keys {
			if len(messages[key]) != 1 || reflect.DeepEqual(messages[key], []string{""}) {
				t.Fatal(lang, key, messages)
			}
		}
	}
}
