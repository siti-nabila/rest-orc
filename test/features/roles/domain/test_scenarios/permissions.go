package test_scenarios

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func PermissionReplacementScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "permission set presence canonicalization Unicode and ownership", Run: permissionSetDomain}, {Name: "replacement semantic fields and required headers", Run: permissionReplacementValidation}}
}

func permissionSetDomain(t *testing.T) {
	for _, raw := range []string{`{}`, `{"permissions":null}`, `{"permission_codes":[]}`, `{"permissions":{}}`, `{"permissions":{"codes":null}}`, `{"permissions":{"codes":[]}}`, shared.RolePermissionReplacementBody} {
		var body domain.ReplaceRolePermissionsBody
		if err := json.Unmarshal([]byte(raw), &body); err != nil {
			t.Fatal(err)
		}
		r := shared.RolePermissionReplacementRequest()
		r.Permissions = body.Permissions
		out, err := r.NormalizeAndValidate()
		if body.Permissions == nil {
			if err == nil {
				t.Fatal("absent intent cleared mappings", raw)
			}
			continue
		}
		if err != nil || out.Permissions == nil || out.Permissions == body.Permissions {
			t.Fatal(out, err)
		}
		if len(body.Permissions.Codes) == 0 && len(out.Permissions.Codes) != 0 {
			t.Fatal(out)
		}
	}
	for _, raw := range []string{`{"permissions":[]}`, `{"permissions":false}`, `{"permissions":{"codes":"x"}}`, `{"permissions":{"codes":[1]}}`, `{"reason":[]}`} {
		var body domain.ReplaceRolePermissionsBody
		if json.Unmarshal([]byte(raw), &body) == nil {
			t.Fatal(raw)
		}
	}
	var body domain.ReplaceRolePermissionsBody
	if err := json.Unmarshal([]byte(`{"permissions":{"codes":[null]}}`), &body); err != nil {
		t.Fatal(err)
	}
	r := shared.RolePermissionReplacementRequest()
	r.Permissions = body.Permissions
	if _, err := r.NormalizeAndValidate(); err == nil {
		t.Fatal("null element accepted")
	}
	r = shared.RolePermissionReplacementRequest()
	for i := 24; i >= 0; i-- {
		r.Permissions.Codes = append(r.Permissions.Codes, fmt.Sprintf(" clm.resource_%02d.read ", i))
	}
	out, err := r.NormalizeAndValidate()
	if err != nil || len(out.Permissions.Codes) != 26 || *out.Reason != "调整审核权限" {
		t.Fatal(out, err)
	}
	if len(r.Permissions.Codes) != 27 || r.Permissions.Codes[0] != " clm.contract.read " {
		t.Fatal("input changed")
	}
	out.Permissions.Codes[0] = "mutated"
	*out.Reason = "mutated"
	if r.Permissions.Codes[0] != " clm.contract.read " || *r.Reason != " 调整审核权限 \t " {
		t.Fatal("alias")
	}
	for _, reason := range []string{"\u2003审\t核\n员\u2003", strings.Repeat("审", 500), "abc\x01"} {
		r := shared.RolePermissionReplacementRequest()
		r.Reason = &reason
		if _, err := r.NormalizeAndValidate(); err != nil {
			t.Fatal(reason, err)
		}
	}
	r = shared.RolePermissionReplacementRequest()
	r.Permissions.Codes = []string{"clm." + strings.Repeat("r", 144) + ".x", "other.resource.read"}
	if _, err := r.NormalizeAndValidate(); err != nil {
		t.Fatal("syntax-only validation must defer target namespace", err)
	}
	encoded, _ := json.Marshal(domain.ReplaceRolePermissionsResponse{Permissions: []domain.Permission{}})
	var result map[string]json.RawMessage
	_ = json.Unmarshal(encoded, &result)
	if len(result) != 3 || string(result["changed"]) != "false" || string(result["permissions"]) != "[]" {
		t.Fatal(string(encoded))
	}
}

func permissionReplacementValidation(t *testing.T) {
	for _, code := range []string{"", " ", "CLM.contract.read", "clm.contract", "clm..read", "clm.contract.re ad", "clm.contract.审", "clm.contract.read\x00", string([]byte{255}), "clm." + strings.Repeat("r", 145) + ".x"} {
		r := shared.RolePermissionReplacementRequest()
		r.Permissions.Codes = []string{code}
		reason := "秘密"
		r.Reason = &reason
		_, err := r.NormalizeAndValidate()
		var fields cd.FieldErrors
		if !errors.As(err, &fields) || len(fields) != 2 || len(fields["permissions.codes"]) != 1 || len(fields["reason"]) != 1 {
			t.Fatal(code, fields, err)
		}
		for _, language := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
			messages := fields.Messages(language)
			if messages["permissions.codes"][0] == "" || strings.Contains(messages["reason"][0], reason) || language != locale.English && reflect.DeepEqual(messages, fields.Messages(locale.English)) {
				t.Fatal(messages)
			}
		}
	}
	for _, reason := range []string{"", " \t", "ab", strings.Repeat("审", 501), "secret\x00", string([]byte{255})} {
		r := shared.RolePermissionReplacementRequest()
		r.Reason = &reason
		if _, err := r.NormalizeAndValidate(); err == nil {
			t.Fatal(reason)
		}
	}
	r := shared.RolePermissionReplacementRequest()
	r.Permissions = nil
	r.Reason = nil
	_, err := r.NormalizeAndValidate()
	var fields cd.FieldErrors
	if !errors.As(err, &fields) || len(fields) != 2 || fields["permissions"] == nil || fields["reason"] == nil {
		t.Fatal(fields, err)
	}
	for _, version := range []string{"1", "0001", "9007199254740993", "9223372036854775807"} {
		key, n, err := domain.ParseRolePermissionReplacementHeaders([]string{" key,  1 "}, []string{version})
		if err != nil || key != " key,  1 " || n == 0 {
			t.Fatal(key, n, err)
		}
	}
	for _, versions := range [][]string{nil, {""}, {"0"}, {"-1"}, {"+1"}, {" 1"}, {"1 "}, {"1,2"}, {"1.0"}, {"１"}, {"9223372036854775808"}, {"1", "1"}} {
		if _, _, err := domain.ParseRolePermissionReplacementHeaders([]string{"k"}, versions); err == nil {
			t.Fatal(versions)
		}
	}
	for _, keys := range [][]string{nil, {""}, {" "}, {"k", "k"}, {"é"}, {"k\t"}, {"k\x7f"}, {strings.Repeat("k", 201)}} {
		if _, _, err := domain.ParseRolePermissionReplacementHeaders(keys, []string{"1"}); err == nil {
			t.Fatal(keys)
		}
	}
	for _, edit := range []func(*domain.ReplaceRolePermissionsRequest){func(r *domain.ReplaceRolePermissionsRequest) { r.RoleID = 0 }, func(r *domain.ReplaceRolePermissionsRequest) { r.RoleID = 2147483648 }, func(r *domain.ReplaceRolePermissionsRequest) { r.Version = 0 }, func(r *domain.ReplaceRolePermissionsRequest) { r.Version = 1 << 63 }, func(r *domain.ReplaceRolePermissionsRequest) { r.IdempotencyKey = "" }} {
		r := shared.RolePermissionReplacementRequest()
		edit(&r)
		if r.Validate() == nil {
			t.Fatal(r)
		}
	}
}
